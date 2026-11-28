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

// TestPublicUtils tests all public (doPublic) utility methods.
func TestPublicUtils(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		payload := map[string]any{"status": "ok", "path": r.URL.Path}
		json.NewEncoder(w).Encode(payload)
	}))
	defer ts.Close()

	c := setupClient(t, ts)

	tests := []struct {
		name string
		fn   func(context.Context) (map[string]any, error)
	}{
		{"Health", c.Health},
		{"GetAppVersion", c.GetAppVersion},
		{"GetAppConfig", c.GetAppConfig},
		{"Readiness", c.Readiness},
		{"HealthDB", c.HealthDB},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.fn(context.Background())
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result["status"] != "ok" {
				t.Errorf("result[status] = %v, want ok", result["status"])
			}
		})
	}
}

// TestGetGravatar tests GetGravatar which uses doQuery with query params.
func TestGetGravatar(t *testing.T) {
	t.Parallel()

	var gotQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"url": "https://gravatar.com/avatar/abc"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetGravatar(context.Background(), "test@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotQuery, "email=test%40example.com") {
		t.Errorf("query = %q, want email param", gotQuery)
	}
	if result["url"] != "https://gravatar.com/avatar/abc" {
		t.Errorf("result[url] = %v, want https://gravatar.com/avatar/abc", result["url"])
	}
}

// TestFormatCode tests FormatCode which does a POST with a CodeForm body.
func TestFormatCode(t *testing.T) {
	t.Parallel()

	var gotMethod string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"formatted": "formatted code"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.CodeForm{Code: "x=1"}
	result, err := c.FormatCode(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if !strings.Contains(string(gotBody), `"code":"x=1"`) {
		t.Errorf("body = %q, want code field", string(gotBody))
	}
	if result["formatted"] != "formatted code" {
		t.Errorf("result[formatted] = %v, want formatted code", result["formatted"])
	}
}

// TestExecuteCode tests ExecuteCode which does a POST with a CodeForm body.
func TestExecuteCode(t *testing.T) {
	t.Parallel()

	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"output": "hello", "error": ""})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.CodeForm{Code: `print("hello")`}
	result, err := c.ExecuteCode(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if result["output"] != "hello" {
		t.Errorf("result[output] = %v, want hello", result["output"])
	}
}

// TestMarkdownToHTML tests MarkdownToHTML which does a POST with a MarkdownForm body.
func TestMarkdownToHTML(t *testing.T) {
	t.Parallel()

	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"html": "<p>hello</p>"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.MarkdownForm{Md: "# hello"}
	result, err := c.MarkdownToHTML(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if result["html"] != "<p>hello</p>" {
		t.Errorf("result[html] = %v, want <p>hello</p>", result["html"])
	}
}

// TestDownloadChatPDF tests DownloadChatPDF path, method, and JSON payload transmission.
func TestDownloadChatPDF(t *testing.T) {
	t.Parallel()

	var gotPath, gotMethod string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/pdf")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("%PDF-1.4 test"))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.ChatTitleMessagesForm{
		Title: "Test Chat",
		Messages: []json.RawMessage{
			json.RawMessage(`{"content":"hi"}`),
		},
	}
	data, err := c.DownloadChatPDF(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/utils/pdf" {
		t.Errorf("path = %q, want /api/v1/utils/pdf", gotPath)
	}
	if !strings.Contains(string(gotBody), `"title":"Test Chat"`) {
		t.Errorf("body = %q, missing title field", string(gotBody))
	}
	if string(data) != "%PDF-1.4 test" {
		t.Errorf("data = %q, want PDF content", string(data))
	}
}

// TestDownloadDB tests DownloadDB and DownloadDBStream.
func TestDownloadDB(t *testing.T) {
	t.Parallel()

	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("SQLite content"))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	data, err := c.DownloadDB(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/utils/db/download" {
		t.Errorf("path = %q, want /api/v1/utils/db/download", gotPath)
	}
	if string(data) != "SQLite content" {
		t.Errorf("data = %q, want SQLite content", string(data))
	}

	rc, err := c.DownloadDBStream(context.Background())
	if err != nil {
		t.Fatalf("DownloadDBStream error: %v", err)
	}
	defer rc.Close()
	streamData, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("read stream: %v", err)
	}
	if string(streamData) != "SQLite content" {
		t.Errorf("streamData = %q, want SQLite content", string(streamData))
	}
}

// TestHealthHTTPError verifies that a non-2xx response from Health returns *HTTPError.
func TestHealthHTTPError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"internal"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.Health(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	he, ok := err.(*HTTPError)
	if !ok {
		t.Fatalf("expected *HTTPError, got %T", err)
	}
	if he.StatusCode != http.StatusInternalServerError {
		t.Errorf("StatusCode = %d, want %d", he.StatusCode, http.StatusInternalServerError)
	}
	if !strings.Contains(string(he.Body), "internal") {
		t.Errorf("Body = %q, want error body", string(he.Body))
	}
}
