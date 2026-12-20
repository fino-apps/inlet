package service

import (
	"context"
	"errors"
	"path"

	"github.com/fino-apps/inlet/backend/internal/inlet/infra/webdav"
	pb "github.com/fino-apps/inlet/go/inlet/v1"
	"github.com/google/uuid"
	bolt "go.etcd.io/bbolt"
	"google.golang.org/protobuf/proto"
)

func (w *Workspace) Enqueue(taskID string, sources []*pb.Location, to *pb.Location) error {
	err := w.db.Update(func(tx *bolt.Tx) error {
		if taskID != "" {
			var task pb.TaskView
			if err := read(tx, "tasks", taskID, &task); err != nil {
				return err
			}

			if err := taskIdle(tx, taskID); err != nil {
				return err
			}
			return enqueue(tx, taskID, task.Source, task.Target, "", "preserve")
		}

		if len(sources) == 0 || !webdav.ValidPath(to.GetPath()) {
			return invalid
		}
		for _, from := range sources {
			if from == nil || from.Path == "." {
				return invalid
			}
			target := &pb.Location{
				SourceId: to.SourceId,
				Path:     path.Join(to.Path, path.Base(from.Path)),
			}
			if err := enqueue(tx, "", from, target, "", "preserve"); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		w.notify()
	}
	return err
}

func enqueue(tx *bolt.Tx, taskID string, from, to *pb.Location, retryOf, policy string) error {
	a, b, err := pair(tx, from, to)
	if err != nil {
		return err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}

	return saveJob(tx, &pb.TransferView{
		Id:         id.String(),
		TaskId:     taskID,
		Source:     from,
		Target:     to,
		SourceName: a.Name,
		TargetName: b.Name,
		Status:     "queued",
		Policy:     policy,
		RetryOf:    retryOf,
	})
}

func (w *Workspace) notify() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *Workspace) Cancel(id string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.current != nil && w.current.Id == id {
		w.cancel()
		return nil
	}
	return w.db.Update(func(tx *bolt.Tx) error {
		var j pb.TransferView
		if err := read(tx, "jobs", id, &j); err != nil {
			return err
		}
		if j.Status != "queued" {
			return invalid
		}
		j.Status = "canceled"
		return saveJob(tx, &j)
	})
}

func (w *Workspace) Retry(id string) error {
	err := w.db.Update(func(tx *bolt.Tx) error {
		var j pb.TransferView
		if err := read(tx, "jobs", id, &j); err != nil {
			return err
		}

		if active(&j) || j.Status == "done" {
			return invalid
		}
		if j.TaskId != "" {
			if err := taskIdle(tx, j.TaskId); err != nil {
				return err
			}
			var t pb.TaskView
			if err := read(tx, "tasks", j.TaskId, &t); err != nil {
				return err
			}

			if !proto.Equal(j.Source, t.Source) || !proto.Equal(j.Target, t.Target) {
				return errors.New("任务目录已变更，请从任务列表重新运行")
			}
		}

		policy := j.Policy
		if j.Status != "conflict" && j.TaskId == "" {
			policy = "resume"
		}

		return enqueue(tx, j.TaskId, j.Source, j.Target, j.Id, policy)
	})
	if err == nil {
		w.notify()
	}
	return err
}

func (w *Workspace) next(ctx context.Context) (*pb.TransferView, context.Context, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	var job *pb.TransferView
	err := w.db.Update(func(tx *bolt.Tx) error {
		c := tx.Bucket([]byte("active")).Cursor()
		for k, v := c.First(); k != nil; k, v = c.Next() {
			var j pb.TransferView
			if err := proto.Unmarshal(v, &j); err != nil {
				return err
			}
			if j.Status == "queued" {
				j.Status = "running"
				j.Phase = "scan"
				job = &j
				return saveJob(tx, job)
			}
		}
		return nil
	})
	if err == nil && job != nil {
		ctx, w.cancel = context.WithCancel(ctx)
		w.current = proto.CloneOf(job)
	}
	return job, ctx, err
}

func (w *Workspace) Failure() <-chan error {
	return w.failure
}

func (w *Workspace) worker(ctx context.Context) {
	defer close(w.done)
	for ctx.Err() == nil {
		job, run, err := w.next(ctx)
		if err != nil {
			w.failure <- err
			return
		}

		if job == nil {
			select {
			case <-ctx.Done():
				return
			case <-w.wake:
			}
			continue
		}

		r := transfer{
			job:       job,
			workspace: w,
		}
		r.execute(run)

		w.mu.Lock()
		switch {
		case ctx.Err() != nil:
			job.Status = "interrupted"
		case run.Err() != nil:
			job.Status = "canceled"
		case job.Failed > 0:
			job.Status = "failed"
		case job.Conflicts > 0:
			job.Status = "conflict"
		default:
			job.Status = "done"
		}
		w.cancel()
		w.current = nil
		w.bytes = nil
		err = w.db.Update(func(tx *bolt.Tx) error { return saveJob(tx, job) })
		w.mu.Unlock()
		if err != nil {
			w.failure <- err
			return
		}
	}
}
