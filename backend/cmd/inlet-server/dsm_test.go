package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestDSMAccess(t *testing.T) {
	const origin = "https://nas.test:5001"
	allowed := false
	handler := workbench(func(r *http.Request, u *url.URL) int {
		if !allowed {
			return http.StatusForbidden
		}
		return http.StatusNoContent
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Syno-Token") != "" || r.Header.Get("Cookie") != "" {
			t.Error("DSM credentials passed to API")
		}
		w.WriteHeader(http.StatusNoContent)
	}), http.NotFoundHandler())

	req := httptest.NewRequest(http.MethodPost, "/inlet/v1/tasks/run", nil)
	req.Header.Set("X-Inlet-Origin", origin)
	req.Header.Set("Cookie", "id=test")
	req.Header.Set("X-Syno-Token", "test")
	expect := func(code int) {
		t.Helper()
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != code {
			t.Fatalf("status %d, want %d", res.Code, code)
		}
	}
	expect(http.StatusForbidden)
	req.Header.Set("X-Inlet-Request", "1")
	req.Header.Set("Origin", origin)
	expect(http.StatusForbidden)
	allowed = true
	req.Header.Set("Origin", "https://other.test")
	expect(http.StatusForbidden)
	req.Header.Set("Origin", origin)
	expect(http.StatusNoContent)
}
