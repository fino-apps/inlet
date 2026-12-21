package service

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	"golang.org/x/net/webdav"
)

func TestTargetPathsOverlap(t *testing.T) {
	cases := []struct {
		name      string
		srcID     string
		srcPath   string
		dstID     string
		dstPath   string
		wantMatch bool
	}{
		{
			name:      "different sources",
			srcID:     "a",
			srcPath:   "dir/file.bin",
			dstID:     "b",
			dstPath:   "dir/file.bin",
			wantMatch: false,
		},
		{
			name:      "same file",
			srcID:     "a",
			srcPath:   "dir/file.bin",
			dstID:     "a",
			dstPath:   "/dir/file.bin",
			wantMatch: true,
		},
		{
			name:      "parent and child",
			srcID:     "a",
			srcPath:   "dir",
			dstID:     "a",
			dstPath:   "dir/sub/file.bin",
			wantMatch: true,
		},
		{
			name:      "shared prefix not parent",
			srcID:     "a",
			srcPath:   "dir",
			dstID:     "a",
			dstPath:   "dir2/file.bin",
			wantMatch: false,
		},
		{
			name:      "root overlaps all",
			srcID:     "a",
			srcPath:   ".",
			dstID:     "a",
			dstPath:   "dir/file.bin",
			wantMatch: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := targetPathsOverlap(tc.srcID, tc.srcPath, tc.dstID, tc.dstPath); got != tc.wantMatch {
				t.Fatalf("got %v, want %v", got, tc.wantMatch)
			}
		})
	}
}

func TestDirectionalParallelScheduling(t *testing.T) {
	ctx := t.Context()
	remote := t.TempDir()
	local := t.TempDir()
	local, resolveErr := filepath.EvalSymlinks(local)
	check(t, resolveErr)
	deps := newTestDeps(t, local)

	var (
		mu       sync.Mutex
		gate     = make(chan struct{})
		inFlight atomic.Int32
		maxDown  atomic.Int32
		started  = map[string]struct{}{}
	)

	base := &webdav.Handler{
		FileSystem: webdav.Dir(remote),
		LockSystem: webdav.NewMemLS(),
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isHoldGet := r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/hold-")
		isHoldPut := r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/.inlet-part-")
		if isHoldGet || isHoldPut {
			mu.Lock()
			started[r.URL.Path] = struct{}{}
			mu.Unlock()
			if isHoldGet {
				cur := inFlight.Add(1)
				for {
					prev := maxDown.Load()
					if cur <= prev || maxDown.CompareAndSwap(prev, cur) {
						break
					}
				}
				defer inFlight.Add(-1)
			}
			select {
			case <-gate:
			case <-r.Context().Done():
				return
			}
		}
		base.ServeHTTP(w, r)
	}))
	defer server.Close()

	w, err := NewWorkspace(ctx, deps)
	check(t, err)
	defer func() { _ = w.Close() }()

	check(t, w.AddRoot(ctx, local))
	check(t, w.Connect(ctx, model.ConnectInput{
		Name:     "cloud",
		Username: "user",
		URL:      server.URL,
		Password: "password",
	}))
	nasID := "nas:" + local
	cloudID := findSourceID(t, ctx, w, "cloud")

	nasRoot := model.Location{
		SourceID: nasID,
		Path:     ".",
	}
	cloudRoot := model.Location{
		SourceID: cloudID,
		Path:     ".",
	}

	for _, name := range []string{"hold-d1", "hold-d2", "hold-d3", "hold-d4"} {
		check(t, os.WriteFile(filepath.Join(remote, name), []byte("data"), 0600))
		check(t, w.Enqueue(ctx, "", []model.Location{{SourceID: cloudID, Path: name}}, nasRoot))
	}
	check(t, os.WriteFile(filepath.Join(local, "hold-u1"), []byte("upload"), 0600))
	check(t, w.Enqueue(ctx, "", []model.Location{{SourceID: nasID, Path: "hold-u1"}}, cloudRoot))

	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		list, err := w.Transfers(ctx, "", "", 20)
		check(t, err)
		var runningDown, queuedDown, runningUp int
		for _, j := range list.Transfers {
			if j.TargetSourceId() == nasID {
				switch j.Status() {
				case "running":
					runningDown++
				case "queued":
					queuedDown++
				}
			} else if j.TargetSourceId() == cloudID && j.Status() == "running" {
				runningUp++
			}
		}
		if runningDown == maxDownloadConcurrency && queuedDown == 1 && runningUp == 1 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	list, err := w.Transfers(ctx, "", "", 20)
	check(t, err)
	var runningDown, queuedDown, runningUp int
	for _, j := range list.Transfers {
		if j.TargetSourceId() == nasID {
			switch j.Status() {
			case "running":
				runningDown++
			case "queued":
				queuedDown++
			}
		} else if j.TargetSourceId() == cloudID && j.Status() == "running" {
			runningUp++
		}
	}
	if runningDown != maxDownloadConcurrency || queuedDown != 1 || runningUp != 1 {
		t.Fatalf("unexpected counts: runningDown=%d queuedDown=%d runningUp=%d", runningDown, queuedDown, runningUp)
	}
	if maxDown.Load() > maxDownloadConcurrency {
		t.Fatalf("download concurrency exceeded limit: got %d", maxDown.Load())
	}

	close(gate)
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		list, err := w.Transfers(ctx, "", "", 20)
		check(t, err)
		if list.ActiveCount == 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timed out waiting for parallel transfers to finish")
}
