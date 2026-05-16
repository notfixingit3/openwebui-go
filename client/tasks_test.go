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

func TestSendActiveChats(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "processing"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.ActiveChatsForm{ChatIds: []string{"c1", "c2"}}
	result, err := c.SendActiveChats(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(gotBody), `"chat_ids"`) {
		t.Errorf("body = %q, want chat_ids field", string(gotBody))
	}
	if result["status"] != "processing" {
		t.Errorf("result[status] = %v, want processing", result["status"])
	}
}

func TestGetTaskConfig(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/tasks/config" {
			t.Errorf("path = %s, want /api/v1/tasks/config", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"ENABLE_TITLE_GENERATION": true})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetTaskConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["ENABLE_TITLE_GENERATION"] != true {
		t.Errorf("result[ENABLE_TITLE_GENERATION] = %v, want true", result["ENABLE_TITLE_GENERATION"])
	}
}

func TestUpdateTaskConfig(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "updated"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.TaskConfigForm{
		ENABLETITLEGENERATION:         true,
		TITLEGENERATIONPROMPTTEMPLATE: "Generate a title",
	}
	result, err := c.UpdateTaskConfig(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(gotBody), `"ENABLE_TITLE_GENERATION":true`) {
		t.Errorf("body = %q, want ENABLE_TITLE_GENERATION field", string(gotBody))
	}
	if result["status"] != "updated" {
		t.Errorf("result[status] = %v, want updated", result["status"])
	}
}

func TestGenerateTitle(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"title": "Generated Title"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	body := map[string]any{"chat_id": "c1"}
	result, err := c.GenerateTitle(context.Background(), body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(gotBody), `"chat_id":"c1"`) {
		t.Errorf("body = %q, want chat_id field", string(gotBody))
	}
	if result["title"] != "Generated Title" {
		t.Errorf("result[title] = %v, want Generated Title", result["title"])
	}
}

func TestGenerateFollowUp(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"questions": []string{"q1"}})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	body := map[string]any{"chat_id": "c1"}
	result, err := c.GenerateFollowUp(context.Background(), body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(gotBody), `"chat_id":"c1"`) {
		t.Errorf("body = %q, want chat_id", string(gotBody))
	}
	_ = result
}

func TestGenerateTags(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"tags": []string{"go", "test"}})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GenerateTags(context.Background(), map[string]any{"chat_id": "c1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["tags"] == nil {
		t.Errorf("result missing tags field")
	}
}

func TestGenerateImagePrompt(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"image_prompt": "a cat"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GenerateImagePrompt(context.Background(), map[string]any{"chat_id": "c1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["image_prompt"] != "a cat" {
		t.Errorf("result[image_prompt] = %v, want a cat", result["image_prompt"])
	}
}

func TestGenerateQuery(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"query": "search term"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GenerateQuery(context.Background(), map[string]any{"chat_id": "c1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["query"] != "search term" {
		t.Errorf("result[query] = %v, want search term", result["query"])
	}
}

func TestGenerateAutoCompletion(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"completion": "hello world"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GenerateAutoCompletion(context.Background(), map[string]any{"chat_id": "c1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["completion"] != "hello world" {
		t.Errorf("result[completion] = %v, want hello world", result["completion"])
	}
}

func TestGenerateEmoji(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"emoji": "🚀"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GenerateEmoji(context.Background(), map[string]any{"chat_id": "c1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["emoji"] != "🚀" {
		t.Errorf("result[emoji] = %v, want 🚀", result["emoji"])
	}
}

func TestGenerateMOA(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"output": "moa result"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GenerateMOA(context.Background(), map[string]any{"chat_id": "c1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["output"] != "moa result" {
		t.Errorf("result[output] = %v, want moa result", result["output"])
	}
}

func TestTasksHTTPError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"tasks error"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetTaskConfig(context.Background())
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
	if !strings.Contains(string(he.Body), "tasks error") {
		t.Errorf("Body = %q, want error body", string(he.Body))
	}
}
