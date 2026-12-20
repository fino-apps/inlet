package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/fino-apps/inlet/backend/internal/inlet/infra/nas"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/webdav"
	pb "github.com/fino-apps/inlet/go/inlet/v1"
	"github.com/google/uuid"
	bolt "go.etcd.io/bbolt"
	"google.golang.org/protobuf/proto"
)

var volume = regexp.MustCompile("^/volume[0-9]+$")

func shares() []string {
	if root := os.Getenv("INLET_LOCAL_ROOT"); root != "" {
		resolved, err := filepath.EvalSymlinks(root)
		if err != nil || !filepath.IsAbs(resolved) {
			return nil
		}
		return []string{resolved}
	}
	volumes, _ := filepath.Glob("/volume[0-9]*")
	var paths []string
	for _, dir := range volumes {
		if !volume.MatchString(dir) {
			continue
		}
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries {
			if entry.IsDir() && !strings.HasPrefix(entry.Name(), "@") && !strings.HasPrefix(entry.Name(), ".") {
				paths = append(paths, filepath.Join(dir, entry.Name()))
			}
		}
	}
	return paths
}

func (w *Workspace) Overview() (*pb.WorkspaceView, error) {
	view := &pb.WorkspaceView{Shares: shares()}
	err := w.db.View(func(tx *bolt.Tx) error {
		var err error
		view.Sources, err = records[pb.SourceView](tx, "sources")
		if err != nil {
			return err
		}
		view.Tasks, err = records[pb.TaskView](tx, "tasks")
		return err
	})
	for _, src := range view.Sources {
		if src.Path != "" {
			src.Access = nas.Access(src.Path)
		}
	}
	return view, err
}

func (w *Workspace) AddRoot(dir string) error {
	if !slices.Contains(shares(), dir) || nas.Access(dir) == "denied" {
		return denied
	}

	root, err := openRoot(dir)
	if err != nil {
		return denied
	}
	defer root.Close()

	return w.db.Update(func(tx *bolt.Tx) error {
		src := &pb.SourceView{
			Id:   "nas:" + dir,
			Name: dir,
			Path: dir,
		}
		if err := uniqueName[pb.SourceView](tx, "sources", src.Id, src.Name); err != nil {
			return err
		}
		return put(tx, "sources", src.Id, src)
	})
}

func (w *Workspace) password(tx *bolt.Tx, id string) (string, error) {
	data := tx.Bucket([]byte("secrets")).Get([]byte(id))
	plain, err := w.vault.Open(nil, nil, data, []byte(id))
	if err != nil {
		return "", errors.New("连接密钥无效，请恢复原密钥")
	}
	return string(plain), nil
}

func (w *Workspace) Connect(ctx context.Context, src *pb.SourceView, password string) error {
	src.Name = strings.TrimSpace(src.Name)
	if src.Name == "" || src.Username == "" || src.Url == "" {
		return invalid
	}

	var previous pb.SourceView
	if src.Id == "" {
		src.Id = uuid.NewString()
	} else {
		err := w.db.View(func(tx *bolt.Tx) error {
			if err := read(tx, "sources", src.Id, &previous); err != nil {
				return err
			}

			if previous.Path != "" {
				return invalid
			}

			if password != "" {
				return nil
			}

			if previous.Url != src.Url || previous.Username != src.Username {
				return errors.New("更改地址或账号时请重新输入密码")
			}
			var err error
			password, err = w.password(tx, src.Id)
			return err
		})
		if err != nil {
			return err
		}
	}
	if password == "" {
		return invalid
	}

	client, err := dav(src, password)
	if err != nil {
		return err
	}

	if _, err = client.List(ctx, "."); err != nil {
		return err
	}

	return w.db.Update(func(tx *bolt.Tx) error {
		if previous.Id != "" {
			var latest pb.SourceView
			if err := read(tx, "sources", src.Id, &latest); err != nil {
				return err
			}

			if !proto.Equal(&latest, &previous) {
				return busy
			}

			changed := previous.Url != src.Url || previous.Username != src.Username
			if err := checkSource(tx, src.Id, changed); err != nil {
				return err
			}

			if changed {
				// Old transfer snapshots must never be retried against a different account.
				if err := tx.Bucket([]byte("sources")).Delete([]byte(src.Id)); err != nil {
					return err
				}
				if err := tx.Bucket([]byte("secrets")).Delete([]byte(src.Id)); err != nil {
					return err
				}
				src.Id = uuid.NewString()
			}
		}
		if err := uniqueName[pb.SourceView](tx, "sources", src.Id, src.Name); err != nil {
			return err
		}
		if err := put(tx, "sources", src.Id, src); err != nil {
			return err
		}
		sealed := w.vault.Seal(nil, nil, []byte(password), []byte(src.Id))
		return tx.Bucket([]byte("secrets")).Put([]byte(src.Id), sealed)
	})
}

func dav(src *pb.SourceView, password string) (*webdav.Client, error) {
	return webdav.NewClient(webdav.Credentials{
		URL:      src.Url,
		Username: src.Username,
		Password: password,
	})
}

func checkSource(tx *bolt.Tx, id string, checkTasks bool) error {
	if checkTasks {
		tasks, err := records[pb.TaskView](tx, "tasks")
		if err != nil {
			return err
		}
		for _, t := range tasks {
			if t.Source.SourceId == id || t.Target.SourceId == id {
				return busy
			}
		}
	}
	jobs, err := records[pb.TransferView](tx, "active")
	if err != nil {
		return err
	}
	for _, j := range jobs {
		if active(j) && (j.Source.SourceId == id || j.Target.SourceId == id) {
			return busy
		}
	}
	return nil
}

func (w *Workspace) Remove(id string) error {
	return w.db.Update(func(tx *bolt.Tx) error {
		if err := checkSource(tx, id, true); err != nil {
			return err
		}
		if err := tx.Bucket([]byte("secrets")).Delete([]byte(id)); err != nil {
			return err
		}
		return tx.Bucket([]byte("sources")).Delete([]byte(id))
	})
}

func uniqueName[T any, P interface {
	*T
	proto.Message
	GetId() string
	GetName() string
}](tx *bolt.Tx, bucket, id, name string) error {
	return tx.Bucket([]byte(bucket)).ForEach(func(_, data []byte) error {
		item := P(new(T))
		if err := proto.Unmarshal(data, item); err != nil {
			return err
		}
		if item.GetId() != id && strings.EqualFold(name, item.GetName()) {
			return errors.New("名称已被使用，请更换名称")
		}
		return nil
	})
}
