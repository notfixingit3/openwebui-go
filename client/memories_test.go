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

func TestGetMemories(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]gen.MemoryModel{
			{Content: "remember this", Id: "m1", UserId: "u1", CreatedAt: 100, UpdatedAt: 100},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetMemories(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if gotPath != "/api/v1/memories/" {
		t.Errorf("path = %s, want /api/v1/memories/", gotPath)
	}
	if len(result) != 1 {
		t.Fatalf("len(result) = %d, want 1", len(result))
	}
	if result[0].Content != "remember this" {
		t.Errorf("result[0].Content = %q, want %q", result[0].Content, "remember this")
	}
	if result[0].Id != "m1" {
		t.Errorf("result[0].Id = %q, want %q", result[0].Id, "m1")
	}
}

func TestAddMemory(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.AddMemoryForm{Content: "remember this"}
	result, err := c.AddMemory(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if gotPath != "/api/v1/memories/add" {
		t.Errorf("path = %s, want /api/v1/memories/add", gotPath)
	}
	if !strings.Contains(string(gotBody), `"content":"remember this"`) {
		t.Errorf("body = %q, want content field", string(gotBody))
	}
	if result["status"] != "ok" {
		t.Errorf("result[status] = %v, want ok", result["status"])
	}
}

func TestQueryMemory(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"results": []string{"mem1", "mem2"}})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.QueryMemoryForm{Content: "search text"}
	result, err := c.QueryMemory(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if gotPath != "/api/v1/memories/query" {
		t.Errorf("path = %s, want /api/v1/memories/query", gotPath)
	}
	if !strings.Contains(string(gotBody), `"content":"search text"`) {
		t.Errorf("body = %q, want content field", string(gotBody))
	}
	if result["results"] == nil {
		t.Errorf("result[\"results\"] is nil, want results array")
	}
}

func TestResetMemories(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "reset"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ResetMemories(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if gotPath != "/api/v1/memories/reset" {
		t.Errorf("path = %s, want /api/v1/memories/reset", gotPath)
	}
	if result["status"] != "reset" {
		t.Errorf("result[status] = %v, want reset", result["status"])
	}
}

func TestDeleteUserMemories(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "deleted"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.DeleteUserMemories(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %s, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/memories/delete/user" {
		t.Errorf("path = %s, want /api/v1/memories/delete/user", gotPath)
	}
	if result["status"] != "deleted" {
		t.Errorf("result[status] = %v, want deleted", result["status"])
	}
}

func TestUpdateMemory(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "updated"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	content := "updated content"
	form := &gen.MemoryUpdateModel{Content: &content}
	result, err := c.UpdateMemory(context.Background(), "mem-42", form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if !strings.Contains(gotPath, "/api/v1/memories/mem-42/update") {
		t.Errorf("path = %s, want /api/v1/memories/mem-42/update", gotPath)
	}
	if !strings.Contains(string(gotBody), `"content":"updated content"`) {
		t.Errorf("body = %q, want content field", string(gotBody))
	}
	if result["status"] != "updated" {
		t.Errorf("result[status] = %v, want updated", result["status"])
	}
}

func TestDeleteMemory(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "deleted"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.DeleteMemory(context.Background(), "mem-99")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %s, want DELETE", gotMethod)
	}
	if !strings.Contains(gotPath, "/api/v1/memories/mem-99") {
		t.Errorf("path = %s, want /api/v1/memories/mem-99", gotPath)
	}
	if result["status"] != "deleted" {
		t.Errorf("result[status] = %v, want deleted", result["status"])
	}
}

func TestGetMemoriesHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetMemories(context.Background())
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
