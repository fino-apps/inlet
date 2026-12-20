package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
	"sync/atomic"

	"github.com/fino-apps/inlet/backend/internal/inlet/infra/nas"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/webdav"
	pb "github.com/fino-apps/inlet/go/inlet/v1"
	bolt "go.etcd.io/bbolt"
	"google.golang.org/protobuf/proto"
)

type transfer struct {
	workspace *Workspace
	job       *pb.TransferView
	from      drive
	to        drive
}

// A request transport may still be reading a PUT body after returning an error.
// Give each file its own counter and never mutate a published protobuf.
func (r *transfer) phase(phase, name string, size int64) *atomic.Int64 {
	count := new(atomic.Int64)
	r.job.Phase = phase
	r.job.Current = name
	r.job.FileSize = size
	r.workspace.mu.Lock()
	r.workspace.current = proto.CloneOf(r.job)
	r.workspace.bytes = count
	r.workspace.mu.Unlock()
	return count
}

func (r *transfer) record(name string, err error) {
	if err == nil || errors.Is(err, context.Canceled) {
		return
	}
	message := err.Error()
	if errors.Is(err, fs.ErrExist) {
		r.job.Conflicts++
		message = "目标已存在，已保留原文件"
	} else {
		r.job.Failed++
	}
	if len(r.job.Details) < 100 {
		r.job.Details = append(r.job.Details, name+" · "+message)
	}
}

func (r *transfer) execute(ctx context.Context) {
	j := r.job
	var err error
	r.from, err = r.workspace.drive(j.Source)
	if err != nil {
		r.record(j.Source.Path, err)
		return
	}
	defer r.from.close()
	r.to, err = r.workspace.drive(j.Target)
	if err != nil {
		r.record(j.Target.Path, err)
		return
	}
	defer r.to.close()

	if j.TaskId != "" {
		r.record(j.Source.Path, r.folder(ctx, j.Source.Path, j.Target.Path))
		return
	}

	entries, err := r.from.list(ctx, path.Dir(j.Source.Path))
	if err != nil {
		r.record(j.Source.Path, err)
		return
	}
	for _, entry := range entries {
		if entry.ID != j.Source.Path {
			continue
		}

		dest, err := r.to.list(ctx, path.Dir(j.Target.Path))
		if err != nil {
			r.record(j.Target.Path, err)
			return
		}
		for _, e := range dest {
			if e.ID != j.Target.Path {
				continue
			}
			if entry.Dir && e.Dir && j.Policy == "resume" {
				r.record(entry.ID, r.folder(ctx, entry.ID, e.ID))
			} else {
				r.record(e.ID, fs.ErrExist)
			}
			return
		}
		r.record(entry.ID, r.copy(ctx, entry, j.Target.Path))
		return
	}
	r.record(j.Source.Path, fs.ErrNotExist)
}

func (r *transfer) folder(ctx context.Context, from, to string) error {
	r.phase("scan", from, 0)
	files, err := r.from.list(ctx, from)
	if err != nil {
		return err
	}

	dest, err := r.to.list(ctx, to)
	if err != nil {
		return err
	}
	existing := make(map[string]webdav.Entry, len(dest))
	for _, e := range dest {
		existing[e.Name] = e
	}

	for _, e := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !nas.Visible(e.Name) {
			r.job.Skipped++
			continue
		}
		target := path.Join(to, e.Name)
		if other, ok := existing[e.Name]; ok {
			switch {
			case e.Dir && other.Dir:
				r.record(e.ID, r.folder(ctx, e.ID, target))
			case !e.Dir && !other.Dir && e.Size == other.Size:
				r.record(e.ID, r.compare(ctx, e, other))
			default:
				r.record(e.ID, fs.ErrExist)
			}
			continue
		}
		r.record(e.ID, r.copy(ctx, e, target))
	}
	return nil
}

func (r *transfer) compare(ctx context.Context, a, b webdav.Entry) error {
	local, remote := r.from, r.to
	cloudID := r.job.Target.SourceId
	if local.local == nil {
		local, remote = remote, local
		a, b = b, a
		cloudID = r.job.Source.SourceId
	}
	f, err := local.local.Open(a.ID)
	if err != nil {
		return err
	}
	defer f.Close()

	count := r.phase("verify_local", a.ID, a.Size)
	h := sha256.New()
	writer := io.MultiWriter(h, counter(func(n int64) { count.Add(n) }))
	if _, err = io.Copy(writer, contextReader{
		ctx:    ctx,
		reader: f,
	}); err != nil {
		return err
	}

	digest, err := r.remoteDigest(ctx, remote, cloudID, b)
	if err != nil {
		return err
	}
	if !bytes.Equal(h.Sum(nil), digest) {
		return fs.ErrExist
	}
	r.job.Skipped++
	return nil
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (c contextReader) Read(b []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.reader.Read(b)
}

// Only reuse a digest for the same remote resource and strong validator.
// Without a trustworthy ETag, equal size and mtime do not prove equality.
func (r *transfer) remoteDigest(ctx context.Context, d drive, id string, e webdav.Entry) ([]byte, error) {
	key := sha256.Sum256([]byte(id + "\x00" + e.ID))
	version := sha256.Sum256([]byte(fmt.Sprintf("%s:%d:%d", e.ETag, e.Size, e.ModifiedTime.Unix())))
	strong := len(e.ETag) > 2 && strings.HasPrefix(e.ETag, `"`) && strings.HasSuffix(e.ETag, `"`)
	if strong {
		var cached []byte
		err := r.workspace.db.View(func(tx *bolt.Tx) error {
			v := tx.Bucket([]byte("fingerprints")).Get(key[:])
			if len(v) == 2*sha256.Size && bytes.Equal(v[:sha256.Size], version[:]) {
				cached = bytes.Clone(v[sha256.Size:])
			}
			return nil
		})
		if err != nil || cached != nil {
			return cached, err
		}
	}

	h := sha256.New()
	r.job.Total += e.Size
	count := r.phase("verify_remote", e.ID, e.Size)
	n, err := d.remote.Download(ctx, e, io.MultiWriter(h, counter(func(n int64) { count.Add(n) })))
	r.job.Bytes += n
	if err != nil {
		return nil, err
	}
	digest := h.Sum(nil)
	if strong {
		err = r.workspace.db.Update(func(tx *bolt.Tx) error {
			return tx.Bucket([]byte("fingerprints")).Put(key[:], append(version[:], digest...))
		})
	}
	return digest, err
}

func (r *transfer) copy(ctx context.Context, e webdav.Entry, target string) error {
	if e.Dir {
		if err := r.to.mkdir(ctx, target); err != nil {
			return err
		}
		return r.folder(ctx, e.ID, target)
	}

	r.job.Total += e.Size
	count := r.phase("transfer", e.ID, e.Size)
	err := r.from.copyTo(ctx, r.to, e, target, func(n int64) { count.Add(n) })
	r.job.Bytes += count.Load()
	if err == nil {
		r.job.Copied++
	}
	return err
}
