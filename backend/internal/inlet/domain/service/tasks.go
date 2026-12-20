package service

import (
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/nas"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/webdav"
	pb "github.com/fino-apps/inlet/go/inlet/v1"
	"github.com/google/uuid"
	bolt "go.etcd.io/bbolt"
)

func active(j *pb.TransferView) bool {
	return j.Status == "running" || j.Status == "queued"
}

func pair(tx *bolt.Tx, from, to *pb.Location) (*pb.SourceView, *pb.SourceView, error) {
	if !webdav.ValidPath(from.GetPath()) || !webdav.ValidPath(to.GetPath()) || !nas.Visible(from.Path) || !nas.Visible(to.Path) {
		return nil, nil, invalid
	}

	var a, b pb.SourceView
	if err := read(tx, "sources", from.SourceId, &a); err != nil {
		return nil, nil, err
	}

	if err := read(tx, "sources", to.SourceId, &b); err != nil {
		return nil, nil, err
	}

	if (a.Path == "") == (b.Path == "") {
		return nil, nil, invalid
	}

	if b.Path != "" && nas.Access(b.Path) != "read-write" {
		return nil, nil, denied
	}
	return &a, &b, nil
}

func taskIdle(tx *bolt.Tx, id string) error {
	jobs, err := records[pb.TransferView](tx, "active")
	if err != nil {
		return err
	}
	for _, j := range jobs {
		if j.TaskId == id && active(j) {
			return busy
		}
	}
	return nil
}

func (w *Workspace) SaveTask(t *pb.TaskView) error {
	if t.Name == "" {
		return invalid
	}
	return w.db.Update(func(tx *bolt.Tx) error {
		if _, _, err := pair(tx, t.Source, t.Target); err != nil {
			return err
		}
		if t.Id == "" {
			t.Id = uuid.NewString()
		} else {
			if err := read(tx, "tasks", t.Id, &pb.TaskView{}); err != nil {
				return err
			}

			if err := taskIdle(tx, t.Id); err != nil {
				return err
			}
		}
		if err := uniqueName[pb.TaskView](tx, "tasks", t.Id, t.Name); err != nil {
			return err
		}
		return put(tx, "tasks", t.Id, t)
	})
}

func (w *Workspace) DeleteTask(id string) error {
	return w.db.Update(func(tx *bolt.Tx) error {
		if err := taskIdle(tx, id); err != nil {
			return err
		}
		return tx.Bucket([]byte("tasks")).Delete([]byte(id))
	})
}
