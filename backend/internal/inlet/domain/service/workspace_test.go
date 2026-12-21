package service

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	inforepo "github.com/fino-apps/inlet/backend/internal/inlet/infra/repo"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/vault"
	clientdav "github.com/fino-apps/inlet/backend/internal/inlet/infra/webdav"
	"github.com/fino-io/core/go/fino/core"
	"github.com/fino-io/finokit/pagination"
	"golang.org/x/net/webdav"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newTestDeps(t *testing.T, localRoot string) WorkspaceDeps {
	t.Helper()
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	codec, err := pagination.NewCursorCodecFromBase64(key)
	check(t, err)
	v, err := vault.NewAESGCMVault(key)
	check(t, err)
	return WorkspaceDeps{
		Sources:      inforepo.NewMemorySourceRepo(codec),
		Tasks:        inforepo.NewMemoryTaskRepo(codec),
		Transfers:    inforepo.NewMemoryTransferRepo(codec),
		Fingerprints: inforepo.NewMemoryFingerprintRepo(codec),
		Vault:        v,
		LocalRoot:    localRoot,
	}
}

func waitJob(t *testing.T, ctx context.Context, w *Workspace, status string) *model.Transfer {
	t.Helper()
	for range 500 {
		view, err := w.Transfers(ctx, "", "", 0)
		check(t, err)
		if len(view.Transfers) > 0 {
			j := view.Transfers[0]
			if j.Status() == status {
				return j
			}
			if !j.IsActive() {
				t.Fatalf("expected %s, got %s", status, j.Status())
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out waiting for " + status)
	return nil
}

func findSourceID(t *testing.T, ctx context.Context, w *Workspace, name string) string {
	t.Helper()
	overview, err := w.Overview(ctx)
	check(t, err)
	for _, item := range overview.Sources {
		if item.Source.Name() == name {
			return string(item.Source.ID())
		}
	}
	t.Fatalf("source %q not found", name)
	return ""
}

func findTaskID(t *testing.T, ctx context.Context, w *Workspace, name string) string {
	t.Helper()
	overview, err := w.Overview(ctx)
	check(t, err)
	for _, task := range overview.Tasks {
		if task.Name() == name {
			return string(task.ID())
		}
	}
	t.Fatalf("task %q not found", name)
	return ""
}

func TestWorkspace(t *testing.T) {
	local, remote := t.TempDir(), t.TempDir()
	local, resolveErr := filepath.EvalSymlinks(local)
	check(t, resolveErr)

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

	deps := newTestDeps(t, local)
	w, err := NewWorkspace(ctx, deps)
	check(t, err)
	defer func() { _ = w.Close() }()

	check(t, w.AddRoot(ctx, local))
	if w.AddRoot(ctx, remote) == nil {
		t.Fatal("accepted unlisted path")
	}

	check(t, w.Connect(ctx, model.ConnectInput{
		Name:     "cloud",
		Username: "user",
		URL:      server.URL,
		Password: "password",
	}))
	cloudID := findSourceID(t, ctx, w, "cloud")
	check(t, w.Connect(ctx, model.ConnectInput{
		ID:       cloudID,
		Name:     "cloud",
		Username: "user",
		URL:      server.URL,
	}))

	nasLoc := model.Location{
		SourceID: "nas:" + local,
		Path:     ".",
	}
	cloudLoc := model.Location{
		SourceID: cloudID,
		Path:     ".",
	}
	fileLoc := model.Location{
		SourceID: nasLoc.SourceID,
		Path:     "照片.txt",
	}
	if w.Delete(ctx, nasLoc) == nil || w.Rename(ctx, fileLoc, "../escape") == nil {
		t.Fatal("unsafe mutation accepted")
	}

	check(t, os.WriteFile(filepath.Join(local, fileLoc.Path), []byte("hello"), 0600))
	check(t, w.Enqueue(ctx, "", []model.Location{fileLoc}, cloudLoc))
	if j := waitJob(t, ctx, w, "done"); j.Bytes() != 5 || j.Copied() != 1 {
		t.Fatalf("unexpected job result: bytes=%d copied=%d", j.Bytes(), j.Copied())
	}

	check(t, w.Enqueue(ctx, "", []model.Location{fileLoc}, cloudLoc))
	waitJob(t, ctx, w, "conflict")

	check(t, os.WriteFile(filepath.Join(remote, "more"), []byte("remote"), 0600))
	check(t, w.SaveTask(ctx, model.TaskInput{
		Name:   "pull",
		Source: cloudLoc,
		Target: nasLoc,
	}))
	taskID := findTaskID(t, ctx, w, "pull")

	check(t, w.Enqueue(ctx, taskID, nil, model.Location{}))
	if j := waitJob(t, ctx, w, "done"); j.Skipped() != 1 || j.Copied() != 1 {
		t.Fatalf("unexpected task result: skipped=%d copied=%d", j.Skipped(), j.Copied())
	}

	if err := w.SaveTask(ctx, model.TaskInput{
		Name:   "PULL",
		Source: cloudLoc,
		Target: nasLoc,
	}); err == nil {
		t.Fatal("duplicate task accepted")
	}

	check(t, w.Enqueue(ctx, taskID, nil, model.Location{}))
	waitJob(t, ctx, w, "done")
	before := gets.Load()
	check(t, w.Enqueue(ctx, taskID, nil, model.Location{}))
	waitJob(t, ctx, w, "done")
	if gets.Load() != before {
		t.Fatal("unchanged ETag triggered another download")
	}

	view, err := w.Transfers(ctx, "", taskID, 2)
	check(t, err)
	if len(view.Transfers) != 2 || view.NextBefore == "" {
		t.Fatal(view)
	}

	got, err := os.ReadFile(filepath.Join(local, "more"))
	check(t, err)
	if string(got) != "remote" {
		t.Fatal("download mismatch")
	}

	check(t, os.WriteFile(filepath.Join(remote, fileLoc.Path), []byte("world"), 0600))
	check(t, w.Enqueue(ctx, taskID, nil, model.Location{}))
	waitJob(t, ctx, w, "conflict")
	if !errors.Is(w.Remove(ctx, cloudID), model.ErrBusy) {
		t.Fatal("removed source in use")
	}

	check(t, os.WriteFile(filepath.Join(remote, "blocked"), []byte("wait"), 0600))
	blockLoc := model.Location{
		SourceID: cloudID,
		Path:     "blocked",
	}
	check(t, w.Enqueue(ctx, "", []model.Location{blockLoc}, nasLoc))
	j := waitJob(t, ctx, w, "running")
	check(t, w.Cancel(ctx, string(j.ID())))
	waitJob(t, ctx, w, "canceled")

	check(t, w.Retry(ctx, string(j.ID())))
	waitJob(t, ctx, w, "running")
	check(t, w.Close())

	w, err = NewWorkspace(ctx, deps)
	check(t, err)
	waitJob(t, ctx, w, "interrupted")

	_, err = w.Files(ctx, cloudLoc)
	check(t, err)
	check(t, w.Clear(ctx, string(j.ID()), false))
}

func TestCrashRecovery(t *testing.T) {
	ctx := t.Context()
	deps := newTestDeps(t, "")
	w, err := NewWorkspace(ctx, deps)
	check(t, err)

	now := core.Now()
	_, err = deps.Transfers.CreateTransfer(ctx, model.RebuildTransfer(model.TransferSnapshot{
		ID:          "unfinished",
		Status:      "running",
		UpdatedMs:   time.Now().UnixMilli(),
		DetailsJson: "[]",
		CreateTime:  now,
		UpdateTime:  now,
	}))
	check(t, err)
	check(t, w.Close())

	w, err = NewWorkspace(ctx, deps)
	check(t, err)
	defer func() { _ = w.Close() }()
	waitJob(t, ctx, w, "interrupted")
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
