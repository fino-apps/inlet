package service

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/nas"
	"github.com/fino-io/core/go/fino/core"
)

func TestBatchAndHistory(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	check(t, err)

	ctx, stop := context.WithCancel(t.Context())
	stop()

	deps := newTestDeps(t, dir)
	w, err := NewWorkspace(ctx, deps)
	check(t, err)
	defer func() { _ = w.Close() }()
	<-w.done

	liveCtx := t.Context()
	check(t, w.AddRoot(liveCtx, dir))

	now := core.Now()
	_, err = deps.Sources.CreateSource(liveCtx, model.RebuildSource(model.SourceSnapshot{
		ID:         "remote",
		Name:       "cloud",
		CreateTime: now,
		UpdateTime: now,
	}))
	check(t, err)

	local := model.Location{
		SourceID: "nas:" + dir,
		Path:     "a",
	}
	remote := model.Location{
		SourceID: "remote",
		Path:     ".",
	}
	invalidItem := model.Location{
		SourceID: local.SourceID,
		Path:     "#recycle/a",
	}
	if w.Enqueue(liveCtx, "", []model.Location{local, invalidItem}, remote) == nil {
		t.Fatal("accepted protected item")
	}

	view, err := w.Transfers(liveCtx, "", "", 1)
	check(t, err)
	if len(view.Transfers) != 0 {
		t.Fatal("partial batch committed")
	}

	second := model.Location{
		SourceID: local.SourceID,
		Path:     "b",
	}
	check(t, w.Enqueue(liveCtx, "", []model.Location{local, second}, remote))

	view, err = w.Transfers(liveCtx, "", "", 1)
	check(t, err)
	if view.ActiveCount != 2 || view.NextBefore == "" || len(view.Transfers) != 1 {
		t.Fatal(view)
	}

	next, err := w.Transfers(liveCtx, view.NextBefore, "", 1)
	check(t, err)
	if len(next.Transfers) != 1 || next.NextBefore != "" || next.Transfers[0].ID() == view.Transfers[0].ID() {
		t.Fatal(next)
	}

	old := string(next.Transfers[0].ID())
	check(t, w.Cancel(liveCtx, old))
	check(t, w.Retry(liveCtx, old))

	view, err = w.Transfers(liveCtx, "", "", 10)
	check(t, err)
	if len(view.Transfers) != 3 || view.Transfers[0].RetryOf() != old || view.Transfers[2].Status() != "canceled" {
		t.Fatal(view)
	}

	check(t, w.Clear(liveCtx, "", true))
	view, err = w.Transfers(liveCtx, "", "", 10)
	check(t, err)
	if len(view.Transfers) != 2 || view.ActiveCount != 2 {
		t.Fatal("cleared active jobs")
	}

	_, err = deps.Transfers.CreateTransfer(liveCtx, model.RebuildTransfer(model.TransferSnapshot{
		ID:          "expired",
		Status:      "done",
		UpdatedMs:   time.Now().AddDate(0, 0, -(historyRetentionDays + 1)).UnixMilli(),
		TaskId:      "task",
		DetailsJson: "[]",
		CreateTime:  now,
		UpdateTime:  now,
	}))
	check(t, err)
	check(t, w.pruneFinished(liveCtx, false))

	view, err = w.Transfers(liveCtx, "", "task", 10)
	check(t, err)
	if len(view.Transfers) != 0 {
		t.Fatal("expired task still present")
	}
}

func TestNASProtection(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	check(t, err)
	defer func() { _ = root.Close() }()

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
