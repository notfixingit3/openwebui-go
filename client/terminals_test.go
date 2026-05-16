package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListTerminalServers(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if r.URL.Path != "/api/v1/terminals/" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/api/v1/terminals/")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"servers":[{"id":"term-1","name":"Main Terminal"}]}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListTerminalServers(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	servers, ok := result["servers"].([]any)
	if !ok {
		t.Fatalf("servers not a []any, got %T", result["servers"])
	}
	if len(servers) != 1 {
		t.Errorf("len(servers) = %d, want 1", len(servers))
	}
}

func TestProxyTerminal(t *testing.T) {
	t.Parallel()
	var gotMethod, gotPath string
	var gotBody map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		if r.Body != nil {
			json.NewDecoder(r.Body).Decode(&gotBody)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	body := map[string]string{"cmd": "ls"}
	result, err := c.ProxyTerminal(context.Background(), http.MethodPost, "srv-1", "exec", body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if !strings.Contains(gotPath, "/api/v1/terminals/srv-1/exec") {
		t.Errorf("path = %q, want to contain %q", gotPath, "/api/v1/terminals/srv-1/exec")
	}
	if gotBody["cmd"] != "ls" {
		t.Errorf("body cmd = %v, want %q", gotBody["cmd"], "ls")
	}
	if result["ok"] != true {
		t.Errorf("result ok = %v, want true", result["ok"])
	}
}

func TestListTerminalServersHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.ListTerminalServers(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	he, ok := err.(*HTTPError)
	if !ok {
		t.Fatalf("expected *HTTPError, got %T", err)
	}
	if he.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, want %d", he.StatusCode, http.StatusNotFound)
	}
}
