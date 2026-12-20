package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/user"
	"slices"
	"strings"
	"time"

	"github.com/fino-io/finokit/logs"
)

const dsmAuthenticate = "/usr/syno/synoman/webman/modules/authenticate.cgi"

func workbench(authorize func(*http.Request, *url.URL) int, apiHandler, files http.Handler) http.Handler {
	routes := http.NewServeMux()
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin, err := url.Parse(r.Header.Get("X-Inlet-Origin"))
		if err != nil || origin.Scheme != "https" || origin.Hostname() == "" {
			http.Error(w, "Open Inlet through DSM over HTTPS.", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead &&
			(r.Header.Get("X-Inlet-Request") != "1" || r.Header.Get("Origin") != r.Header.Get("X-Inlet-Origin")) {
			http.Error(w, "Inlet only accepts same-origin writes.", http.StatusForbidden)
			return
		}
		if status := authorize(r, origin); status != http.StatusNoContent {
			http.Error(w, http.StatusText(status), status)
			return
		}
		for _, key := range []string{"Cookie", "X-Syno-Token", "X-Inlet-Origin", "X-Inlet-Client-IP", "X-Inlet-Server-IP"} {
			r.Header.Del(key)
		}
		apiHandler.ServeHTTP(w, r)
	})
	routes.Handle("/inlet/v1", api)
	routes.Handle("/inlet/v1/", api)
	static := http.StripPrefix("/inlet", files)
	routes.HandleFunc("/inlet/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed.", http.StatusMethodNotAllowed)
			return
		}
		static.ServeHTTP(w, r)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'self'; object-src 'none'; base-uri 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")

		routes.ServeHTTP(w, r)
	})
}

func authorize(r *http.Request, origin *url.URL) int {
	cookie, err := r.Cookie("id")
	tokens := r.Header.Values("X-Syno-Token")
	if err != nil || cookie.Value == "" || len(tokens) != 1 || strings.TrimSpace(tokens[0]) == "" {
		return http.StatusUnauthorized
	}
	token := tokens[0]
	query := url.Values{"SynoToken": {token}}.Encode()
	clientIP, serverIP := r.Header.Get("X-Inlet-Client-IP"), r.Header.Get("X-Inlet-Server-IP")
	if net.ParseIP(clientIP) == nil || net.ParseIP(serverIP) == nil {
		return http.StatusForbidden
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, dsmAuthenticate)
	port := origin.Port()
	if port == "" {
		port = "443"
	}
	command.Env = []string{
		"PATH=/usr/syno/bin:/usr/bin:/bin",
		"GATEWAY_INTERFACE=CGI/1.1",
		"REQUEST_METHOD=GET",
		"REQUEST_URI=/webman/modules/authenticate.cgi?" + query,
		"SCRIPT_NAME=/webman/modules/authenticate.cgi",
		"QUERY_STRING=" + query,
		"SERVER_PROTOCOL=HTTP/1.1",
		"HTTPS=on",
		"HTTP_HOST=" + origin.Host,
		"HTTP_COOKIE=" + cookie.String(),
		"HTTP_X_SYNO_TOKEN=" + token,
		"REMOTE_ADDR=" + clientIP,
		"SERVER_ADDR=" + serverIP,
		"SERVER_NAME=" + origin.Hostname(),
		"SERVER_PORT=" + port,
	}
	output, err := command.Output()
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrPermission) {
		logs.Errorw("DSM authenticator unavailable", "error", err)
		return http.StatusServiceUnavailable
	}
	name := strings.TrimSpace(string(output))
	if err != nil || name == "" {
		return http.StatusUnauthorized
	}

	account, err := user.Lookup(name)
	if err != nil {
		return http.StatusForbidden
	}
	admins, err := user.LookupGroup("administrators")
	if err != nil {
		return http.StatusForbidden
	}
	groups, err := account.GroupIds()
	if err != nil || !slices.Contains(groups, admins.Gid) {
		return http.StatusForbidden
	}
	return http.StatusNoContent
}
