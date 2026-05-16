package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetOpenAIConfig(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if r.URL.Path != "/openai/config" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/openai/config")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ENABLE_OPENAI_API":true,"OPENAI_API_BASE_URLS":["https://api.openai.com/v1"]}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetOpenAIConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["ENABLE_OPENAI_API"] != true {
		t.Errorf("ENABLE_OPENAI_API = %v, want true", result["ENABLE_OPENAI_API"])
	}
}

func TestListOpenAIModels(t *testing.T) {
	t.Parallel()
	var gotURL string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURL = r.URL.String()
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"object":"list","data":[{"id":"gpt-4o","object":"model"}]}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListOpenAIModels(context.Background(), "https://custom.openai.com/v1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotURL, "url_idx=") {
		t.Errorf("URL missing url_idx query param: %q", gotURL)
	}
	data, ok := result["data"].([]interface{})
	if !ok || len(data) != 1 {
		t.Fatalf("data = %v, want 1-item slice", result["data"])
	}
}

func TestCreateChatCompletion(t *testing.T) {
	t.Parallel()
	var gotMethod string
	var gotBody []byte
	var gotURL string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		gotURL = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"Hello!"}}]}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	body := json.RawMessage(`{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}]}`)
	result, err := c.CreateChatCompletion(context.Background(), body, "true")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if !strings.Contains(gotURL, "bypass_system_prompt=true") {
		t.Errorf("URL missing bypass_system_prompt query param: %q", gotURL)
	}
	if !strings.Contains(string(gotBody), `"model":"gpt-4o"`) {
		t.Errorf("body = %q, want model field", string(gotBody))
	}
	choices, ok := result["choices"].([]interface{})
	if !ok || len(choices) != 1 {
		t.Fatalf("choices = %v, want 1-item slice", result["choices"])
	}
}

func TestOpenAIHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"openai proxy error"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetOpenAIConfig(context.Background())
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
	if !strings.Contains(string(he.Body), "openai proxy error") {
		t.Errorf("Body = %q, want error body", string(he.Body))
	}
}
