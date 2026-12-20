package service

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fino-apps/inlet/backend/internal/inlet/infra/nas"
	pb "github.com/fino-apps/inlet/go/inlet/v1"
	bolt "go.etcd.io/bbolt"
)

func TestBatchAndHistory(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	check(t, err)
	t.Setenv("INLET_LOCAL_ROOT", dir)
	ctx, stop := context.WithCancel(t.Context())
	stop()
	w, err := Open(ctx, filepath.Join(t.TempDir(), "history.db"), base64.StdEncoding.EncodeToString(make([]byte, 32)))
	check(t, err)
	defer w.Close()
	<-w.done
	check(t, w.AddRoot(dir))
	check(t, w.db.Update(func(tx *bolt.Tx) error {
		return put(tx, "sources", "remote", &pb.SourceView{
			Id:   "remote",
			Name: "cloud",
		})
	}))

	local := &pb.Location{
		SourceId: "nas:" + dir,
		Path:     "a",
	}
	remote := &pb.Location{
		SourceId: "remote",
		Path:     ".",
	}
	invalidItem := &pb.Location{
		SourceId: local.SourceId,
		Path:     "#recycle/a",
	}
	if w.Enqueue("", []*pb.Location{local, invalidItem}, remote) == nil {
		t.Fatal("accepted protected item")
	}
	view, err := w.Transfers("", "", 1)
	check(t, err)
	if len(view.Transfers) != 0 {
		t.Fatal("partial batch committed")
	}

	second := &pb.Location{
		SourceId: local.SourceId,
		Path:     "b",
	}
	check(t, w.Enqueue("", []*pb.Location{local, second}, remote))
	view, err = w.Transfers("", "", 1)
	check(t, err)
	if view.ActiveCount != 2 || view.NextBefore == "" || len(view.Transfers) != 1 {
		t.Fatal(view)
	}
	next, err := w.Transfers(view.NextBefore, "", 1)
	check(t, err)
	if len(next.Transfers) != 1 || next.NextBefore != "" || next.Transfers[0].Id == view.Transfers[0].Id {
		t.Fatal(next)
	}

	old := next.Transfers[0].Id
	check(t, w.Cancel(old))
	check(t, w.Retry(old))
	view, err = w.Transfers("", "", 10)
	check(t, err)
	if len(view.Transfers) != 3 || view.Transfers[0].RetryOf != old || view.Transfers[2].Status != "canceled" {
		t.Fatal(view)
	}
	check(t, w.Clear("", true))
	view, err = w.Transfers("", "", 10)
	check(t, err)
	if len(view.Transfers) != 2 || view.ActiveCount != 2 {
		t.Fatal("cleared active jobs")
	}

	t.Setenv("INLET_HISTORY_DAYS", "7")
	check(t, w.db.Update(func(tx *bolt.Tx) error {
		expired := &pb.TransferView{
			Id:      "expired",
			Status:  "done",
			Updated: time.Now().AddDate(0, 0, -8).UnixMilli(),
			TaskId:  "task",
		}
		if err := put(tx, "jobs", expired.Id, expired); err != nil {
			return err
		}
		if err := indexJob(tx, expired); err != nil {
			return err
		}
		return prune(tx, false)
	}))
	view, err = w.Transfers("", "task", 10)
	check(t, err)
	if len(view.Transfers) != 0 {
		t.Fatal("expired task still indexed")
	}
}

func TestNASProtection(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	check(t, err)
	defer root.Close()
	for _, name := range []string{"@eaDir", "#snapshot", "#recycle", ".inlet-part-test"} {
		check(t, root.Mkdir(name, 0700))
		if nas.Visible("nested/" + name + "/item") {
			t.Fatal(name)
		}
	}

	check(t, root.WriteFile("a", []byte("original"), 0600))
	check(t, root.WriteFile("b", []byte("target"), 0600))
	if err := nas.Rename(root, "a", "b"); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("expected conflict: %v", err)
	}
	data, err := root.ReadFile("b")
	check(t, err)
	if string(data) != "target" {
		t.Fatal("destination overwritten")
	}
	check(t, nas.Rename(root, "a", "c"))
	entries, err := (drive{local: root}).list(t.Context(), ".")
	check(t, err)
	if len(entries) != 2 {
		t.Fatal(entries)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = io.Copy(io.Discard, contextReader{
		ctx:    ctx,
		reader: strings.NewReader("content"),
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
