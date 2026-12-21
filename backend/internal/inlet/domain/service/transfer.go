package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
	"sync/atomic"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/nas"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/webdav"
	"github.com/fino-io/core/go/fino/core"
)

type transfer struct {
	workspace *Workspace
	job       *model.TransferSnapshot
	details   []string
	from      drive
	to        drive
}

// A request transport may still be reading a PUT body after returning an error.
// Give each file its own counter and never mutate a published snapshot.
func (r *transfer) phase(phase, name string, size int64) *atomic.Int64 {
	count := new(atomic.Int64)
	r.job.Phase = phase
	r.job.Current = name
	r.job.FileSize = size
	r.job.DetailsJson = model.EncodeDetails(r.details)
	id := string(r.job.ID)
	r.workspace.mu.Lock()
	if active := r.workspace.running[id]; active != nil {
		active.snap = cloneTransferSnapshot(r.job)
		active.bytes = count
	}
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
	if len(r.details) < 100 {
		r.details = append(r.details, name+" · "+message)
	}
}

func (r *transfer) execute(ctx context.Context) {
	j := r.job
	sourceLoc := model.Location{
		SourceID: j.SourceId,
		Path:     j.SourcePath,
	}
	targetLoc := model.Location{
		SourceID: j.TargetSourceId,
		Path:     j.TargetPath,
	}

	var err error
	r.from, err = r.workspace.drive(ctx, sourceLoc)
	if err != nil {
		r.record(j.SourcePath, err)
		return
	}
	defer r.from.close()

	r.to, err = r.workspace.drive(ctx, targetLoc)
	if err != nil {
		r.record(j.TargetPath, err)
		return
	}
	defer r.to.close()

	if j.TaskId != "" {
		r.record(j.SourcePath, r.folder(ctx, j.SourcePath, j.TargetPath))
		return
	}

	entries, err := r.from.list(ctx, path.Dir(j.SourcePath))
	if err != nil {
		r.record(j.SourcePath, err)
		return
	}
	for _, entry := range entries {
		if entry.ID != j.SourcePath {
			continue
		}

		dest, err := r.to.list(ctx, path.Dir(j.TargetPath))
		if err != nil {
			r.record(j.TargetPath, err)
			return
		}
		for _, e := range dest {
			if e.ID != j.TargetPath {
				continue
			}
			if entry.Dir && e.Dir && j.Policy == "resume" {
				r.record(entry.ID, r.folder(ctx, entry.ID, e.ID))
			} else {
				r.record(e.ID, fs.ErrExist)
			}
			return
		}
		r.record(entry.ID, r.copy(ctx, entry, j.TargetPath))
		return
	}
	r.record(j.SourcePath, fs.ErrNotExist)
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
	cloudID := r.job.TargetSourceId
	if local.local == nil {
		local, remote = remote, local
		a, b = b, a
		cloudID = r.job.SourceId
	}

	f, err := local.local.Open(a.ID)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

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
	keySum := sha256.Sum256([]byte(id + "\x00" + e.ID))
	key := model.FingerprintID(hex.EncodeToString(keySum[:]))
	versionSum := sha256.Sum256([]byte(fmt.Sprintf("%s:%d:%d", e.ETag, e.Size, e.ModifiedTime.Unix())))
	versionHex := hex.EncodeToString(versionSum[:])
	strong := len(e.ETag) > 2 && strings.HasPrefix(e.ETag, `"`) && strings.HasSuffix(e.ETag, `"`)

	var existing *model.Fingerprint
	if strong {
		fp, err := r.workspace.fingerprints.GetFingerprint(ctx, key)
		if err == nil {
			existing = fp
			if fp.VersionHash() == versionHex {
				if digest, decodeErr := hex.DecodeString(fp.DigestHash()); decodeErr == nil {
					return digest, nil
				}
			}
		} else if !core.IsNotFoundError(err) {
			return nil, err
		}
	}

	h := sha256.New()
	r.job.Total += e.Size
	count := r.phase("verify_remote", e.ID, e.Size)
	result, err := d.remote.Download(ctx, e, io.MultiWriter(h, counter(func(n int64) { count.Add(n) })))
	r.job.Bytes += result.Bytes
	if err != nil {
		return nil, err
	}

	digest := h.Sum(nil)
	if strong && result.ETag == e.ETag {
		now := core.Now()
		fp := model.RebuildFingerprint(model.FingerprintSnapshot{
			ID:          key,
			VersionHash: versionHex,
			DigestHash:  hex.EncodeToString(digest),
			CreateTime:  now,
			UpdateTime:  now,
		})
		if existing != nil {
			err = r.workspace.fingerprints.UpdateFingerprint(ctx, fp, []string{"versionHash", "digestHash", "updateTime"})
		} else {
			_, err = r.workspace.fingerprints.CreateFingerprint(ctx, fp)
		}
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
