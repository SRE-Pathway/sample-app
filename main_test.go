package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(t *testing.T, path string) (int, string) {
	t.Helper()
	srv := httptest.NewServer(newMux())
	defer srv.Close()
	resp, err := http.Get(srv.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestIndexShowsClientAndEnvironment(t *testing.T) {
	t.Setenv("CLIENT", "homedepot")
	t.Setenv("ENVIRONMENT", "dev")
	code, body := get(t, "/")
	if code != 200 || !strings.Contains(body, "client=homedepot env=dev") {
		t.Fatalf("got %d %q", code, body)
	}
}

func TestIndexShowsBuildVersion(t *testing.T) {
	old := version
	version = "1.4.0"
	defer func() { version = old }()
	_, body := get(t, "/")
	if !strings.Contains(body, "version=1.4.0") {
		t.Fatalf("version missing: %q", body)
	}
}

func TestHealthz(t *testing.T) {
	code, body := get(t, "/healthz")
	if code != 200 || body != "ok" {
		t.Fatalf("got %d %q", code, body)
	}
}
