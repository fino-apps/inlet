package service

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/fino-apps/inlet/backend/internal/inlet/infra/nas"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/webdav"
	pb "github.com/fino-apps/inlet/go/inlet/v1"
	"github.com/google/uuid"
	bolt "go.etcd.io/bbolt"
)

type drive struct {
	local  *os.Root
	remote *webdav.Client
}

func openRoot(dir string) (*os.Root, error) {
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil || resolved != dir {
		return nil, denied
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, denied
	}
	f, err := root.Open(".")
	if err == nil {
		_, err = f.ReadDir(1)
		f.Close()
	}
	if err != nil && !errors.Is(err, io.EOF) {
		root.Close()
		return nil, denied
	}
	return root, nil
}

func (w *Workspace) drive(loc *pb.Location) (drive, error) {
	var d drive
	if !webdav.ValidPath(loc.GetPath()) || !nas.Visible(loc.Path) {
		return d, invalid
	}
	var src pb.SourceView
	var password string
	err := w.db.View(func(tx *bolt.Tx) error {
		if err := read(tx, "sources", loc.SourceId, &src); err != nil {
			return err
		}
		if src.Path == "" {
			var err error
			password, err = w.password(tx, src.Id)
			return err
		}
		return nil
	})
	if err != nil {
		return d, err
	}

	if src.Path != "" {
		d.local, err = openRoot(src.Path)
	} else {
		d.remote, err = dav(&src, password)
	}
	return d, err
}

func (d drive) close() {
	if d.local != nil {
		d.local.Close()
	}
}

func (d drive) list(ctx context.Context, dir string) ([]webdav.Entry, error) {
	if d.remote != nil {
		return d.remote.List(ctx, dir)
	}
	entries, err := fs.ReadDir(d.local.FS(), dir)
	if err != nil {
		return nil, err
	}
	var files []webdav.Entry
	for _, e := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if (!e.IsDir() && !e.Type().IsRegular()) || !nas.Visible(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		files = append(files, webdav.Entry{
			ID:           path.Join(dir, e.Name()),
			Name:         e.Name(),
			Dir:          e.IsDir(),
			Size:         info.Size(),
			ModifiedTime: info.ModTime(),
		})
	}
	return files, nil
}

func (w *Workspace) Files(ctx context.Context, loc *pb.Location) (*pb.ListFilesResponse, error) {
	d, err := w.drive(loc)
	if err != nil {
		return nil, err
	}
	defer d.close()
	files, err := d.list(ctx, loc.Path)
	if err != nil {
		return nil, err
	}
	result := &pb.ListFilesResponse{}
	for _, f := range files {
		result.Files = append(result.Files, &pb.FileView{
			Name:      f.Name,
			Directory: f.Dir,
			Size:      f.Size,
			Modified:  f.ModifiedTime.Unix(),
		})
	}
	return result, nil
}

func (d drive) mkdir(ctx context.Context, id string) error {
	if d.remote != nil {
		_, err := d.remote.Mkdir(ctx, path.Dir(id), path.Base(id))
		return err
	}
	return d.local.Mkdir(id, 0755)
}

func (w *Workspace) Create(ctx context.Context, loc *pb.Location) error {
	if loc.GetPath() == "." {
		return invalid
	}

	d, err := w.drive(loc)
	if err != nil {
		return err
	}
	defer d.close()
	return d.mkdir(ctx, loc.Path)
}

func (w *Workspace) Rename(ctx context.Context, loc *pb.Location, name string) error {
	if !nas.Visible(name) || !webdav.ValidPath(name) || name == "." || strings.Contains(name, "/") {
		return invalid
	}
	return w.change(ctx, loc, name)
}

func (w *Workspace) Delete(ctx context.Context, loc *pb.Location) error {
	return w.change(ctx, loc, "")
}

func (w *Workspace) change(ctx context.Context, loc *pb.Location, name string) error {
	if loc.GetPath() == "." {
		return invalid
	}

	d, err := w.drive(loc)
	if err != nil {
		return err
	}
	defer d.close()

	parent := path.Dir(loc.Path)
	if d.remote != nil {
		return d.remote.ChangeFile(ctx, parent, path.Base(loc.Path), name)
	}
	if name == "" {
		return d.local.RemoveAll(loc.Path)
	}

	return nas.Rename(d.local, loc.Path, name)
}

func (d drive) copyTo(ctx context.Context, to drive, file webdav.Entry, target string, progress func(int64)) error {
	if d.local != nil {
		f, err := d.local.Open(file.ID)
		if err != nil {
			return err
		}
		defer f.Close()
		return to.remote.Upload(ctx, path.Dir(target), path.Base(target), io.TeeReader(f, counter(progress)), file.Size)
	}

	tmp := path.Join(path.Dir(target), nas.TempPrefix+uuid.NewString())
	f, err := to.local.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer to.local.Remove(tmp)
	_, err = d.remote.Download(ctx, file, io.MultiWriter(f, counter(progress)))
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}

	if closeErr != nil {
		return closeErr
	}

	if err = ctx.Err(); err != nil {
		return err
	}
	return nas.Rename(to.local, tmp, path.Base(target))
}

type counter func(int64)

func (c counter) Write(b []byte) (int, error) {
	c(int64(len(b)))
	return len(b), nil
}
