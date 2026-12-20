package webdav

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestUploadTimesOutWaitingForResponse(t *testing.T) {
	const contents = "upload body"
	received := make(chan string, 1)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "DELETE" {
			w.WriteHeader(204)
			return
		}
		body, _ := io.ReadAll(r.Body)
		received <- string(body)
		<-release
	}))
	defer server.Close()
	defer close(release)

	original := uploadHTTPClient
	transport := original.Transport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 100 * time.Millisecond
	defer transport.CloseIdleConnections()
	uploadHTTPClient = &http.Client{
		Transport:     transport,
		CheckRedirect: original.CheckRedirect,
	}
	defer func() { uploadHTTPClient = original }()

	client, err := NewClient(Credentials{URL: server.URL + "/dav/"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = client.Upload(ctx, Root, "file.txt", strings.NewReader(contents), int64(len(contents)))
	if !errors.Is(err, ErrUploadTimeout) {
		t.Fatalf("Upload returned %v, want %v", err, ErrUploadTimeout)
	}
	select {
	case body := <-received:
		if body != contents {
			t.Fatalf("server received %q, want %q", body, contents)
		}
	case <-ctx.Done():
		t.Fatal("server did not receive the upload body")
	}
}

func TestChangeFile(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dav/folder/old name.txt" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if r.Method == "MOVE" {
			if got := r.Header.Get("Destination"); got != server.URL+"/dav/folder/new%20name.txt" {
				t.Errorf("destination = %q", got)
			}
			if r.Header.Get("Overwrite") != "F" {
				t.Error("overwrite was not disabled")
			}
			w.WriteHeader(http.StatusPreconditionFailed)
		} else if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
		} else {
			t.Errorf("unexpected method %s", r.Method)
		}
	}))
	defer server.Close()
	client, err := NewClient(Credentials{URL: server.URL + "/dav/"})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.ChangeFile(context.Background(), "folder", "old name.txt", "new name.txt"); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("rename error = %v", err)
	}
	if err := client.ChangeFile(context.Background(), "folder", "old name.txt", ""); err != nil {
		t.Fatal(err)
	}
}

func TestPublishFailureCleansTemporaryFile(t *testing.T) {
	for _, code := range []int{405, 412} {
		var temporary string
		var cleaned bool
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case "PUT":
				temporary = r.URL.Path
				if !strings.HasPrefix(temporary, "/dav/.inlet-part-") || r.Header.Get("If-None-Match") != "*" {
					t.Error("unsafe upload")
				}
				io.Copy(io.Discard, r.Body)
				w.WriteHeader(201)
			case "MOVE":
				if r.URL.Path != temporary || r.Header.Get("Overwrite") != "F" || !strings.HasSuffix(r.Header.Get("Destination"), "/dav/file") {
					t.Error("unsafe move")
				}
				w.WriteHeader(code)
			case "DELETE":
				cleaned = r.URL.Path == temporary
				w.WriteHeader(204)
			}
		}))

		c, err := NewClient(Credentials{URL: server.URL + "/dav/"})
		if err != nil {
			t.Fatal(err)
		}
		err = c.Upload(t.Context(), Root, "file", strings.NewReader("data"), 4)
		server.Close()
		if err == nil || !cleaned || errors.Is(err, fs.ErrExist) != (code == 412) {
			t.Fatalf("code %d: %v, cleanup %v", code, err, cleaned)
		}
	}
}

func TestDownloadStall(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("x"))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()

	c, err := NewClient(Credentials{URL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	c.idle = 100 * time.Millisecond
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	_, err = c.Download(ctx, Entry{ID: "file"}, io.Discard)
	if !errors.Is(err, errStalled) {
		t.Fatal(err)
	}
}
