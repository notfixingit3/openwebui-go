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

func TestGetStatus(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if r.URL.Path != "/ollama/" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/ollama/")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":true,"version":"0.5.0"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetStatus(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["status"] != true {
		t.Errorf("status = %v, want true", result["status"])
	}
	if result["version"] != "0.5.0" {
		t.Errorf("version = %v, want 0.5.0", result["version"])
	}
}

func TestGenerateCompletion(t *testing.T) {
	t.Parallel()
	var gotMethod string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"response":"Hello from Ollama","done":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	model := "llama3"
	prompt := "hello"
	form := gen.GenerateCompletionForm{Model: model, Prompt: &prompt}
	result, err := c.GenerateCompletion(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if !strings.Contains(string(gotBody), `"model":"llama3"`) {
		t.Errorf("body = %q, want model field", string(gotBody))
	}
	if !strings.Contains(string(gotBody), `"prompt":"hello"`) {
		t.Errorf("body = %q, want prompt field", string(gotBody))
	}
	if result["response"] != "Hello from Ollama" {
		t.Errorf("response = %v, want Hello from Ollama", result["response"])
	}
}

func TestGetOllamaTags(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if r.URL.Path != "/ollama/api/tags" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/ollama/api/tags")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"models":[{"name":"llama3:latest","size":4700000000}]}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetOllamaTags(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	models, ok := result["models"].([]interface{})
	if !ok {
		t.Fatalf("models is not a slice: %T", result["models"])
	}
	if len(models) != 1 {
		t.Fatalf("len(models) = %d, want 1", len(models))
	}
}

func TestPullModel(t *testing.T) {
	t.Parallel()
	var gotMethod string
	var gotBody map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		if r.Body != nil {
			json.NewDecoder(r.Body).Decode(&gotBody)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"pulling model"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	model := "llama3:8b"
	form := gen.ModelNameForm{Model: &model}
	result, err := c.PullModel(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if gotBody["model"] != "llama3:8b" {
		t.Errorf("body model = %v, want llama3:8b", gotBody["model"])
	}
	if result["status"] != "pulling model" {
		t.Errorf("status = %v, want pulling model", result["status"])
	}
}

func TestGetOllamaTagsWithURL(t *testing.T) {
	t.Parallel()
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"models":[{"name":"mistral:latest"}]}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetOllamaTagsWithURL(context.Background(), "1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "/ollama/api/tags/1") {
		t.Errorf("path = %q, want to contain /ollama/api/tags/1", gotPath)
	}
	_ = result
}

func TestGetStatusHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetStatus(context.Background())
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
