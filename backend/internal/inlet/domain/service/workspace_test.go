package service

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	clientdav "github.com/fino-apps/inlet/backend/internal/inlet/infra/webdav"
	pb "github.com/fino-apps/inlet/go/inlet/v1"
	bolt "go.etcd.io/bbolt"
	"golang.org/x/net/webdav"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func waitJob(t *testing.T, w *Workspace, status string) *pb.TransferView {
	t.Helper()
	for range 500 {
		view, err := w.Transfers("", "", 0)
		check(t, err)
		if len(view.Transfers) > 0 {
			j := view.Transfers[0]
			if j.Status == status {
				return j
			}
			if !active(j) {
				t.Fatalf("expected %s, got %v", status, j)
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out waiting for " + status)
	return nil
}

func TestWorkspace(t *testing.T) {
	local, remote := t.TempDir(), t.TempDir()
	local, resolveErr := filepath.EvalSymlinks(local)
	check(t, resolveErr)
	t.Setenv("INLET_LOCAL_ROOT", local)
	db := filepath.Join(t.TempDir(), "state.db")
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	ctx := t.Context()
	var gets atomic.Int32
	handler := &webdav.Handler{
		FileSystem: webdav.Dir(remote),
		LockSystem: webdav.NewMemLS(),
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" && r.URL.Path == "/blocked" {
			<-r.Context().Done()
			return
		}
		if r.Method == "GET" {
			gets.Add(1)
		}
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()

	w, err := Open(ctx, db, key)
	check(t, err)
	defer func() { w.Close() }()
	check(t, w.AddRoot(local))
	if w.AddRoot(remote) == nil {
		t.Fatal("accepted unlisted path")
	}
	src := &pb.SourceView{
		Name:     "cloud",
		Username: "user",
		Url:      server.URL,
	}
	check(t, w.Connect(ctx, src, "password"))
	check(t, w.Connect(ctx, src, ""))
	nas := &pb.Location{
		SourceId: "nas:" + local,
		Path:     ".",
	}
	cloud := &pb.Location{
		SourceId: src.Id,
		Path:     ".",
	}
	file := &pb.Location{
		SourceId: nas.SourceId,
		Path:     "照片.txt",
	}
	if w.Delete(ctx, nas) == nil || w.Rename(ctx, file, "../escape") == nil {
		t.Fatal("unsafe mutation accepted")
	}
	check(t, os.WriteFile(filepath.Join(local, file.Path), []byte("hello"), 0600))
	check(t, w.Enqueue("", []*pb.Location{file}, cloud))
	if j := waitJob(t, w, "done"); j.Bytes != 5 || j.Copied != 1 {
		t.Fatal(j)
	}
	check(t, w.Enqueue("", []*pb.Location{file}, cloud))
	waitJob(t, w, "conflict")
	check(t, os.WriteFile(filepath.Join(remote, "more"), []byte("remote"), 0600))
	task := &pb.TaskView{
		Name:   "pull",
		Source: cloud,
		Target: nas,
	}
	check(t, w.SaveTask(task))
	check(t, w.Enqueue(task.Id, nil, nil))
	if j := waitJob(t, w, "done"); j.Skipped != 1 || j.Copied != 1 {
		t.Fatal(j)
	}
	if err := w.SaveTask(&pb.TaskView{
		Name:   "PULL",
		Source: cloud,
		Target: nas,
	}); err == nil {
		t.Fatal("duplicate task accepted")
	}

	check(t, w.Enqueue(task.Id, nil, nil))
	waitJob(t, w, "done")
	before := gets.Load()
	check(t, w.Enqueue(task.Id, nil, nil))
	waitJob(t, w, "done")
	if gets.Load() != before {
		t.Fatal("unchanged ETag triggered another download")
	}
	view, err := w.Transfers("", task.Id, 2)
	check(t, err)
	if len(view.Transfers) != 2 || view.NextBefore == "" {
		t.Fatal(view)
	}

	got, err := os.ReadFile(filepath.Join(local, "more"))
	check(t, err)
	if string(got) != "remote" {
		t.Fatal("download mismatch")
	}
	check(t, os.WriteFile(filepath.Join(remote, file.Path), []byte("world"), 0600))
	check(t, w.Enqueue(task.Id, nil, nil))
	waitJob(t, w, "conflict")
	if !errors.Is(w.Remove(src.Id), busy) {
		t.Fatal("removed source in use")
	}

	check(t, os.WriteFile(filepath.Join(remote, "blocked"), []byte("wait"), 0600))
	block := &pb.Location{
		SourceId: src.Id,
		Path:     "blocked",
	}
	check(t, w.Enqueue("", []*pb.Location{block}, nas))
	j := waitJob(t, w, "running")
	check(t, w.Cancel(j.Id))
	waitJob(t, w, "canceled")
	check(t, w.Retry(j.Id))
	waitJob(t, w, "running")
	check(t, w.Close())
	w, err = Open(ctx, db, key)
	check(t, err)
	waitJob(t, w, "interrupted")
	_, err = w.Files(ctx, cloud)
	check(t, err)
	check(t, w.Clear(j.Id, false))
}

func TestCrashRecovery(t *testing.T) {
	db := filepath.Join(t.TempDir(), "queue.db")
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	w, err := Open(t.Context(), db, key)
	check(t, err)
	check(t, w.db.Update(func(tx *bolt.Tx) error {
		return saveJob(tx, &pb.TransferView{
			Id:     "unfinished",
			Status: "running",
		})
	}))
	check(t, w.Close())
	w, err = Open(t.Context(), db, key)
	check(t, err)
	defer w.Close()
	waitJob(t, w, "interrupted")
}

func TestRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/other", http.StatusFound)
	}))
	defer server.Close()
	client, err := clientdav.NewClient(clientdav.Credentials{URL: server.URL})
	check(t, err)
	if _, err = client.List(t.Context(), "."); !errors.Is(err, clientdav.ErrRedirect) {
		t.Fatalf("expected redirect, got %v", err)
	}
}
