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

func TestListPipelineItems(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/pipelines/list" {
			t.Errorf("path = %s, want /api/v1/pipelines/list", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{
			"items": []string{"https://example.com/pipe1", "https://example.com/pipe2"},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListPipelineItems(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	items, ok := result["items"].([]any)
	if !ok {
		t.Fatalf("result[items] type = %T, want []any", result["items"])
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}
}

func TestUploadPipeline(t *testing.T) {
	t.Parallel()

	var gotContentType string
	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotContentType = r.Header.Get("Content-Type")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"uploaded": true, "id": "pipe-up"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	content := strings.NewReader("pipe file content")
	result, err := c.UploadPipeline(context.Background(), 0, "mypipe.py", content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if !strings.HasPrefix(gotContentType, "multipart/form-data") {
		t.Errorf("Content-Type = %q, want multipart/form-data", gotContentType)
	}
	if result["uploaded"] != true {
		t.Errorf("result[uploaded] = %v, want true", result["uploaded"])
	}
}

func TestAddPipeline(t *testing.T) {
	t.Parallel()

	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"url": "https://example.com/pipe", "status": "added"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.AddPipelineForm{Url: "https://example.com/pipe", UrlIdx: 1}
	result, err := c.AddPipeline(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if result["status"] != "added" {
		t.Errorf("result[status] = %v, want added", result["status"])
	}
}

func TestDeletePipeline(t *testing.T) {
	t.Parallel()

	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"id": "pipe-1", "deleted": true})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.DeletePipelineForm{Id: "pipe-1", UrlIdx: 0}
	result, err := c.DeletePipeline(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %s, want DELETE", gotMethod)
	}
	if result["deleted"] != true {
		t.Errorf("result[deleted] = %v, want true", result["deleted"])
	}
}

func TestGetPipelines(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if !strings.HasSuffix(r.URL.Path, "/pipelines/") {
			t.Errorf("path = %s, want suffix /pipelines/", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{
			"pipelines": []map[string]any{
				{"id": "p1", "name": "Pipe One"},
				{"id": "p2", "name": "Pipe Two"},
			},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetPipelines(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	pipelines, ok := result["pipelines"].([]any)
	if !ok {
		t.Fatalf("result[pipelines] type = %T, want []any", result["pipelines"])
	}
	if len(pipelines) != 2 {
		t.Errorf("got %d pipelines, want 2", len(pipelines))
	}
}

func TestGetPipelineValves(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if !strings.Contains(r.URL.Path, "/my-pipe/valves") {
			t.Errorf("path = %s, want /my-pipe/valves", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"temperature": 0.7, "max_tokens": 100})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetPipelineValves(context.Background(), "my-pipe")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["temperature"] != 0.7 {
		t.Errorf("result[temperature] = %v, want 0.7", result["temperature"])
	}
}

func TestGetPipelineValvesSpec(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if !strings.Contains(r.URL.Path, "/my-pipe/valves/spec") {
			t.Errorf("path = %s, want /my-pipe/valves/spec", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"temperature": "number", "max_tokens": "integer"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetPipelineValvesSpec(context.Background(), "my-pipe")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["temperature"] != "number" {
		t.Errorf("result[temperature] = %v, want number", result["temperature"])
	}
}

func TestUpdatePipelineValves(t *testing.T) {
	t.Parallel()

	var gotMethod string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		if !strings.Contains(r.URL.Path, "/my-pipe/valves/update") {
			t.Errorf("path = %s, want /my-pipe/valves/update", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "updated"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	valves := map[string]any{"temperature": 0.5, "max_tokens": 200}
	result, err := c.UpdatePipelineValves(context.Background(), "my-pipe", valves)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if !strings.Contains(string(gotBody), `"temperature":0.5`) {
		t.Errorf("body = %q, want temperature field", string(gotBody))
	}
	if result["status"] != "updated" {
		t.Errorf("result[status] = %v, want updated", result["status"])
	}
}

func TestUploadPipelineHTTPError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.UploadPipeline(context.Background(), 0, "bad.py", strings.NewReader("data"))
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
