package service

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	pb "github.com/fino-apps/inlet/go/inlet/v1"
	bolt "go.etcd.io/bbolt"
	"google.golang.org/protobuf/proto"
)

// Indexes share the job transaction. Only active records are copied into the worker queue.
func initHistory(tx *bolt.Tx) error {
	rebuild := tx.Bucket([]byte("active")) == nil
	for _, name := range []string{"sources", "secrets", "tasks", "jobs", "active", "finished", "runs", "fingerprints"} {
		if _, err := tx.CreateBucketIfNotExists([]byte(name)); err != nil {
			return err
		}
	}
	if rebuild {
		if err := tx.Bucket([]byte("jobs")).ForEach(func(_, data []byte) error {
			var j pb.TransferView
			if err := proto.Unmarshal(data, &j); err != nil {
				return err
			}
			return indexJob(tx, &j)
		}); err != nil {
			return err
		}
	}
	return prune(tx, false)
}

func finishedKey(j *pb.TransferView) []byte {
	return []byte(fmt.Sprintf("%020d:%s", j.Updated, j.Id))
}

func indexJob(tx *bolt.Tx, j *pb.TransferView) error {
	if j.TaskId != "" {
		if err := tx.Bucket([]byte("runs")).Put([]byte(j.TaskId+":"+j.Id), []byte(j.Id)); err != nil {
			return err
		}
	}
	if active(j) {
		return put(tx, "active", j.Id, j)
	}
	if err := tx.Bucket([]byte("active")).Delete([]byte(j.Id)); err != nil {
		return err
	}
	return tx.Bucket([]byte("finished")).Put(finishedKey(j), []byte(j.Id))
}

func saveJob(tx *bolt.Tx, j *pb.TransferView) error {
	j.Updated = time.Now().UnixMilli()
	if err := put(tx, "jobs", j.Id, j); err != nil {
		return err
	}
	if err := indexJob(tx, j); err != nil {
		return err
	}
	if !active(j) {
		return prune(tx, false)
	}
	return nil
}

func prune(tx *bolt.Tx, all bool) error {
	days := 30
	if raw := os.Getenv("INLET_HISTORY_DAYS"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 36500 {
			return errors.New("INLET_HISTORY_DAYS 应为 1 至 36500 的整数")
		}
		days = n
	}
	cutoff := []byte(fmt.Sprintf("%020d:", time.Now().AddDate(0, 0, -days).UnixMilli()))
	bucket := tx.Bucket([]byte("finished"))
	for {
		k, id := bucket.Cursor().First()
		if k == nil || (!all && bytes.Compare(k, cutoff) >= 0) {
			return nil
		}
		if err := removeJob(tx, string(id)); err != nil {
			return err
		}
	}
}

func removeJob(tx *bolt.Tx, id string) error {
	var j pb.TransferView
	if err := read(tx, "jobs", id, &j); err != nil {
		return err
	}

	if active(&j) {
		return busy
	}

	if j.TaskId != "" {
		if err := tx.Bucket([]byte("runs")).Delete([]byte(j.TaskId + ":" + id)); err != nil {
			return err
		}
	}
	if err := tx.Bucket([]byte("finished")).Delete(finishedKey(&j)); err != nil {
		return err
	}
	return tx.Bucket([]byte("jobs")).Delete([]byte(id))
}

func (w *Workspace) Clear(id string, finished bool) error {
	return w.db.Update(func(tx *bolt.Tx) error {
		if finished && id == "" {
			return prune(tx, true)
		}
		if finished || id == "" {
			return invalid
		}
		return removeJob(tx, id)
	})
}

// A cursor is exclusive and remains usable when its record is removed.
func page(tx *bolt.Tx, before, task string, limit int) ([]*pb.TransferView, string, error) {
	c := tx.Bucket([]byte("jobs")).Cursor()
	prefix := ""
	if task != "" {
		c = tx.Bucket([]byte("runs")).Cursor()
		prefix = task + ":"
	}
	if before == "" {
		before = "~"
	}
	k, _ := c.Seek([]byte(prefix + before))
	var v []byte
	if k == nil {
		k, v = c.Last()
	} else {
		k, v = c.Prev()
	}
	var result []*pb.TransferView
	for ; k != nil && bytes.HasPrefix(k, []byte(prefix)); k, v = c.Prev() {
		if len(result) == limit {
			return result, result[limit-1].Id, nil
		}
		if task != "" {
			v = tx.Bucket([]byte("jobs")).Get(v)
		}
		var j pb.TransferView
		if err := proto.Unmarshal(v, &j); err != nil {
			return nil, "", err
		}
		result = append(result, &j)
	}
	return result, "", nil
}

func (w *Workspace) Transfers(before, task string, limit int) (*pb.ListTransfersResponse, error) {
	if limit == 0 {
		limit = 50
	}

	if limit < 1 || limit > 200 {
		return nil, invalid
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	out := &pb.ListTransfersResponse{}
	if w.current != nil {
		out.Running = proto.CloneOf(w.current)
		if w.bytes != nil {
			out.Running.FileBytes = w.bytes.Load()
			if out.Running.Phase != "verify_local" {
				out.Running.Bytes += out.Running.FileBytes
			}
		}
	}
	err := w.db.View(func(tx *bolt.Tx) error {
		var err error
		out.Transfers, out.NextBefore, err = page(tx, before, task, limit)
		if err != nil {
			return err
		}
		for i, j := range out.Transfers {
			if j.Id == w.current.GetId() {
				out.Transfers[i] = out.Running
			}
		}
		if task != "" || before != "" {
			return nil
		}
		out.ActiveCount = int32(tx.Bucket([]byte("active")).Stats().KeyN)
		if _, id := tx.Bucket([]byte("finished")).Cursor().Last(); id != nil {
			var last pb.TransferView
			if err := read(tx, "jobs", string(id), &last); err != nil {
				return err
			}
			out.CompletionId = last.Id
			out.CompletionStatus = last.Status
		}
		return tx.Bucket([]byte("tasks")).ForEach(func(id, _ []byte) error {
			latest, _, err := page(tx, "", string(id), 1)
			out.LatestTasks = append(out.LatestTasks, latest...)
			return err
		})
	})
	return out, err
}
