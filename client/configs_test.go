package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

func TestGetBanners(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if r.URL.Path != "/api/v1/configs/banners" {
			t.Errorf("path = %q, want /api/v1/configs/banners", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id":"b1","content":"hello","type":"info","dismissible":true,"timestamp":123}]`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetBanners(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("len(result) = %d, want 1", len(result))
	}
	if result[0].Id != "b1" || result[0].Content != "hello" {
		t.Errorf("result[0] = %+v", result[0])
	}
}

func TestSetBanners(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id":"b2","content":"updated","type":"warn","dismissible":false,"timestamp":456}]`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := gen.SetBannersForm{
		Banners: []gen.BannerModel{
			{Content: "updated", Type: "warn", Dismissible: false, Timestamp: 456},
		},
	}
	result, err := c.SetBanners(context.Background(), &form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/configs/banners" {
		t.Errorf("path = %q, want /api/v1/configs/banners", gotPath)
	}
	var bodyMap map[string]any
	if err := json.Unmarshal(gotBody, &bodyMap); err != nil {
		t.Fatalf("invalid JSON body: %v", err)
	}
	if !strings.Contains(string(gotBody), `"content":"updated"`) {
		t.Errorf("body = %q, want content field", string(gotBody))
	}
	if len(result) != 1 || result[0].Content != "updated" {
		t.Errorf("result = %+v", result)
	}
}

func TestVerifyTerminalServerConnection(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := gen.TerminalServerConnection{Url: "http://term.example.com"}
	result, err := c.VerifyTerminalServerConnection(context.Background(), &form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/configs/terminal_servers/verify" {
		t.Errorf("path = %q, want /api/v1/configs/terminal_servers/verify", gotPath)
	}
	if !strings.Contains(string(gotBody), `"url":"http://term.example.com"`) {
		t.Errorf("body = %q, want url field", string(gotBody))
	}
	if result["status"] != "ok" {
		t.Errorf("result[status] = %v, want ok", result["status"])
	}
}

func TestGetBannersError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"boom"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetBanners(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	he, ok := err.(*HTTPError)
	if !ok {
		t.Fatalf("expected *HTTPError, got %T", err)
	}
	if he.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", he.StatusCode, http.StatusInternalServerError)
	}
}
