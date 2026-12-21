package webdav

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/studio-b12/gowebdav"
)

const Root = "."

const uploadResponseTimeout = 3 * time.Minute

var (
	ErrCredentials   = errors.New("WebDAV 拒绝访问，请检查用户名、密码和目录权限")
	ErrRedirect      = errors.New("WebDAV 返回重定向，请检查完整地址及 AList / OpenList 的「本地代理」策略")
	ErrUploadTimeout = errors.New("webdav upload response timed out")
	ErrFileChanged   = errors.New("云盘文件已更新，请重试")
)

type Credentials struct {
	URL      string
	Username string
	Password string
}

type Entry struct {
	ID           string
	Name         string
	Dir          bool
	Size         int64
	ModifiedTime time.Time
	ETag         string
}

type Client struct {
	base        *url.URL
	credentials Credentials
	idle        time.Duration
}

var httpClient = &http.Client{
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   15 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       90 * time.Second,
	},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

var uploadHTTPClient = func() *http.Client {
	transport := httpClient.Transport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = uploadResponseTimeout
	return &http.Client{
		Transport:     transport,
		CheckRedirect: httpClient.CheckRedirect,
	}
}()

func NewClient(credentials Credentials) (*Client, error) {
	u, err := url.Parse(credentials.URL)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" ||
		strings.Contains(u.Path, "\\") ||
		u.Path != "" && strings.TrimSuffix(u.Path, "/") != strings.TrimSuffix(path.Clean(u.Path), "/") {
		return nil, errors.New("请填写完整的 HTTP(S) WebDAV 目录地址，不含账号、查询参数或片段")
	}
	u.RawPath = ""
	u.Path = strings.TrimSuffix(u.Path, "/") + "/"
	return &Client{
		base:        u,
		credentials: credentials,
		idle:        2 * time.Minute,
	}, nil
}

func ValidPath(name string) bool {
	return fs.ValidPath(name) && !strings.ContainsAny(name, "\\\x00")
}

func (c *Client) List(ctx context.Context, folder string) ([]Entry, error) {
	if !ValidPath(folder) {
		return nil, fs.ErrInvalid
	}
	if folder == Root {
		folder = "/"
	}

	files, err := c.davClient(ctx).ReadDir(folder)
	if err != nil {
		if ctx.Err() != nil {
			return nil, context.Cause(ctx)
		}
		var status gowebdav.StatusError
		if errors.As(err, &status) {
			return nil, statusError("list directory", status.Status)
		}
		return nil, errors.New("无法读取 WebDAV 目录，请检查地址、网络及证书")
	}

	entries := make([]Entry, 0, len(files))
	for _, file := range files {
		name := file.Name()
		if strings.HasPrefix(name, ".inlet-part-") {
			continue
		}
		var tag string
		if tagged, ok := file.(interface{ ETag() string }); ok {
			tag = tagged.ETag()
		}
		if name == Root || !ValidPath(name) || strings.Contains(name, "/") {
			return nil, errors.New("webdav directory returned an invalid name")
		}
		entries = append(entries, Entry{
			ID:           strings.TrimPrefix(path.Join(folder, name), "/"),
			Name:         name,
			Dir:          file.IsDir(),
			Size:         file.Size(),
			ModifiedTime: file.ModTime(),
			ETag:         tag,
		})
	}
	return entries, nil
}

func (c *Client) davClient(ctx context.Context) *gowebdav.Client {
	client := gowebdav.NewAuthClient(c.base.Scheme+"://"+c.base.Host+c.base.Path, gowebdav.NewEmptyAuth())
	client.SetTimeout(20 * time.Second)
	client.SetInterceptor(func(_ string, req *http.Request) {
		*req = *req.WithContext(ctx)
		req.SetBasicAuth(c.credentials.Username, c.credentials.Password)
		req.Header.Set(gowebdav.XInhibitRedirect, "1")
		if req.Header.Get("Depth") == "0" {
			req.Header.Set("Cache-Control", "no-cache")
		}
	})
	return client
}

func (c *Client) Mkdir(ctx context.Context, parent, name string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	id := path.Join(parent, name)
	res, err := c.request(ctx, "MKCOL", id, nil, 0)
	if err != nil {
		return "", err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusCreated {
		return "", statusError("create directory", res.StatusCode)
	}
	return id, nil
}

func (c *Client) Upload(ctx context.Context, parent, name string, file io.Reader, size int64) error {
	tmp := ".inlet-part-" + uuid.NewString()
	id := path.Join(parent, tmp)

	transfer, touch, stop := watch(ctx, c.idle)
	defer stop()
	res, err := c.request(transfer, http.MethodPut, id, io.TeeReader(file, &touch), size)
	if err == nil {
		_ = res.Body.Close()
		if res.StatusCode == http.StatusPreconditionFailed {
			return fs.ErrExist
		}
		if res.StatusCode < 200 || res.StatusCode >= 300 || res.StatusCode == 207 {
			err = statusError("upload file", res.StatusCode)
		} else if touch.bytes.Load() != size {
			err = errors.New("上传字节数与原文件不一致，已停止发布")
		}
	}

	if err == nil {
		err = c.ChangeFile(ctx, parent, tmp, name)
		if err != nil && !errors.Is(err, fs.ErrExist) {
			err = fmt.Errorf("无法发布文件，请检查 WebDAV 是否支持 MOVE 及目录写权限: %w", err)
		}
	}
	if err == nil {
		return nil
	}
	if errors.Is(context.Cause(transfer), errStalled) {
		err = errStalled
	}

	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if removeErr := c.ChangeFile(cleanup, parent, tmp, ""); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
		return fmt.Errorf("%v；请在云盘清理临时文件 %s: %v", err, id, removeErr)
	}
	return err
}

var errStalled = errors.New("WebDAV 传输长时间没有进展，请检查网络后重试")

type heartbeat struct {
	bytes atomic.Int64
	timer *time.Timer
	idle  time.Duration
}

func (h *heartbeat) Write(p []byte) (int, error) {
	if len(p) > 0 {
		h.bytes.Add(int64(len(p)))
		h.timer.Reset(h.idle)
	}
	return len(p), nil
}

func watch(ctx context.Context, idle time.Duration) (context.Context, heartbeat, func()) {
	ctx, cancel := context.WithCancelCause(ctx)
	timer := time.AfterFunc(idle, func() { cancel(errStalled) })
	return ctx, heartbeat{
		timer: timer,
		idle:  idle,
	}, func() { timer.Stop(); cancel(nil) }
}

type DownloadResult struct {
	Bytes int64
	ETag  string
}

func (c *Client) Download(ctx context.Context, entry Entry, file io.Writer) (DownloadResult, error) {
	ctx, touch, stop := watch(ctx, c.idle)
	defer stop()

	res, err := c.request(ctx, http.MethodGet, entry.ID, nil, 0)
	if err != nil {
		return DownloadResult{}, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return DownloadResult{}, statusError("download file", res.StatusCode)
	}

	tag := res.Header.Get("ETag")
	if tag != "" && entry.ETag != "" && tag != entry.ETag {
		// A gateway may forward the storage provider's GET tag while generating its own DAV tag.
		if err := c.verifyDAVVersion(ctx, entry); err != nil {
			return DownloadResult{}, err
		}
	}

	n, err := io.Copy(io.MultiWriter(file, &touch), res.Body)
	if ctx.Err() != nil {
		return DownloadResult{}, context.Cause(ctx)
	}
	if err != nil {
		return DownloadResult{}, err
	}

	// gowebdav reports zero for both an empty file and a missing size.
	if entry.Size > 0 && n != entry.Size {
		return DownloadResult{}, errors.New("webdav download size mismatch")
	}
	return DownloadResult{
		Bytes: n,
		ETag:  tag,
	}, nil
}

func (c *Client) verifyDAVVersion(ctx context.Context, entry Entry) error {
	info, err := c.davClient(ctx).Stat(entry.ID)
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	if err != nil {
		var status gowebdav.StatusError
		if errors.As(err, &status) {
			return statusError("verify download metadata", status.Status)
		}
		return errors.New("无法复查 WebDAV 文件信息，请重试")
	}

	current, ok := info.(*gowebdav.File)
	if !ok || current == nil || current.IsDir() || current.ETag() != entry.ETag ||
		current.Size() != entry.Size || !current.ModTime().Equal(entry.ModifiedTime) {
		return ErrFileChanged
	}
	return nil
}

func (c *Client) ChangeFile(ctx context.Context, parent, name, newName string) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	method := http.MethodDelete
	if newName != "" {
		method = "MOVE"
	}
	res, err := c.request(ctx, method, path.Join(parent, name), nil, 0, path.Join(parent, newName))
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusPreconditionFailed {
		return fs.ErrExist
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 || res.StatusCode == 207 {
		return statusError("change file", res.StatusCode)
	}
	return nil
}

func (c *Client) request(ctx context.Context, method, name string, body io.Reader, size int64, destination ...string) (*http.Response, error) {
	if !ValidPath(name) || name == Root {
		return nil, fs.ErrInvalid
	}
	u := *c.base
	u.Path += name
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, errors.New("webdav request could not be created")
	}
	req.SetBasicAuth(c.credentials.Username, c.credentials.Password)
	if method == "MOVE" {
		target := *c.base
		target.Path += destination[0]
		req.Header.Set("Destination", target.String())
		req.Header.Set("Overwrite", "F")
	}
	client := httpClient
	if method == http.MethodPut {
		client = uploadHTTPClient
		req.Header.Set("If-None-Match", "*")
		req.ContentLength = size
		if size == 0 {
			req.Body = http.NoBody
		}
	}
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, context.Cause(ctx)
		}
		var timeout net.Error
		if method == http.MethodPut && errors.As(err, &timeout) && timeout.Timeout() {
			return nil, ErrUploadTimeout
		}
		return nil, errors.New("WebDAV 传输失败，请检查网络及证书")
	}
	return res, nil
}

func statusError(operation string, status int) error {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrCredentials
	case http.StatusNotFound:
		return fs.ErrNotExist
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return ErrRedirect
	default:
		return fmt.Errorf("webdav %s failed with HTTP %d", operation, status)
	}
}
