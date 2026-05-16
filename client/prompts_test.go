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

func TestListPrompts(t *testing.T) {
	t.Parallel()

	var gotPath, gotMethod string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]gen.PromptModel{
			{
				Name:    "My Prompt",
				Command: "my-prompt",
				Content: "Hello!",
				UserId:  "user-1",
			},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListPrompts(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/prompts/" {
		t.Errorf("path = %q, want /api/v1/prompts/", gotPath)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if len(result) != 1 {
		t.Fatalf("len(result) = %d, want 1", len(result))
	}
	if result[0].Name != "My Prompt" {
		t.Errorf("Name = %q, want My Prompt", result[0].Name)
	}
	if result[0].Command != "my-prompt" {
		t.Errorf("Command = %q, want my-prompt", result[0].Command)
	}
	if result[0].Content != "Hello!" {
		t.Errorf("Content = %q, want Hello!", result[0].Content)
	}
}

func TestCreatePrompt(t *testing.T) {
	t.Parallel()

	var gotPath, gotMethod string
	var gotBody []byte

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"id": "prompt-1", "command": "test-cmd"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.PromptForm{
		Name:    "Test Prompt",
		Command: "test-cmd",
		Content: "testing content",
	}
	result, err := c.CreatePrompt(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/prompts/create" {
		t.Errorf("path = %q, want /api/v1/prompts/create", gotPath)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if !strings.Contains(string(gotBody), `"command":"test-cmd"`) {
		t.Errorf("body = %q, missing command field", string(gotBody))
	}
	if !strings.Contains(string(gotBody), `"name":"Test Prompt"`) {
		t.Errorf("body = %q, missing name field", string(gotBody))
	}
	if !strings.Contains(string(gotBody), `"content":"testing content"`) {
		t.Errorf("body = %q, missing content field", string(gotBody))
	}
	if result["id"] != "prompt-1" {
		t.Errorf("result[id] = %v, want prompt-1", result["id"])
	}
	if result["command"] != "test-cmd" {
		t.Errorf("result[command] = %v, want test-cmd", result["command"])
	}
}

func TestGetPromptByCommand(t *testing.T) {
	t.Parallel()

	var gotPath, gotMethod string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"command": "hello-prompt"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetPromptByCommand(context.Background(), "hello-prompt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/prompts/command/hello-prompt" {
		t.Errorf("path = %q, want /api/v1/prompts/command/hello-prompt", gotPath)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if result["command"] != "hello-prompt" {
		t.Errorf("result[command] = %v, want hello-prompt", result["command"])
	}
}

func TestGetPromptHistory(t *testing.T) {
	t.Parallel()

	var gotPath, gotMethod string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]gen.PromptHistoryResponse{
			{
				Id:       "hist-1",
				PromptId: "prompt-1",
				UserId:   "user-1",
			},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetPromptHistory(context.Background(), "prompt-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/prompts/id/prompt-1/history" {
		t.Errorf("path = %q, want /api/v1/prompts/id/prompt-1/history", gotPath)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if len(result) != 1 {
		t.Fatalf("len(result) = %d, want 1", len(result))
	}
	if result[0].Id != "hist-1" {
		t.Errorf("Id = %q, want hist-1", result[0].Id)
	}
	if result[0].PromptId != "prompt-1" {
		t.Errorf("PromptId = %q, want prompt-1", result[0].PromptId)
	}
}

func TestListPromptsHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.ListPrompts(context.Background())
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
