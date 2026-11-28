package client

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestStreamResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		fmt.Fprintln(w, `{"delta":"hello","type":"token"}`)
		fmt.Fprintln(w, `{"delta":" world","type":"token"}`)
		fmt.Fprintln(w, `{"done":true,"type":"done"}`)
	}))
	defer ts.Close()

	c, err := New(Config{BaseURL: ts.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req, _ := http.NewRequest("GET", ts.URL+"/stream", nil)
	ch, errCh := c.StreamResponse(context.Background(), req)

	events := collectEvents(ch, errCh, 3)

	if len(events) != 3 {
		t.Fatalf("got %d events, want 3", len(events))
	}

	if string(events[0].Data) != `{"delta":"hello","type":"token"}` {
		t.Errorf("event[0].Data = %q", events[0].Data)
	}
	if events[0].Type != "token" {
		t.Errorf("event[0].Type = %q, want token", events[0].Type)
	}

	if string(events[1].Data) != `{"delta":" world","type":"token"}` {
		t.Errorf("event[1].Data = %q", events[1].Data)
	}
	if events[1].Type != "token" {
		t.Errorf("event[1].Type = %q, want token", events[1].Type)
	}

	if string(events[2].Data) != `{"done":true,"type":"done"}` {
		t.Errorf("event[2].Data = %q", events[2].Data)
	}
	if events[2].Type != "done" {
		t.Errorf("event[2].Type = %q, want done", events[2].Type)
	}

	if err := drainErrors(errCh); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestStreamResponseEmptyLines(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		fmt.Fprintln(w, "")
		fmt.Fprintln(w, `{"a":1}`)
		fmt.Fprintln(w, "")
		fmt.Fprintln(w, "")
		fmt.Fprintln(w, `{"a":2}`)
	}))
	defer ts.Close()

	c, err := New(Config{BaseURL: ts.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req, _ := http.NewRequest("GET", ts.URL+"/stream", nil)
	ch, errCh := c.StreamResponse(context.Background(), req)

	events := collectEvents(ch, errCh, 2)
	if len(events) != 2 {
		t.Fatalf("got %d events, want 2", len(events))
	}
	if err := drainErrors(errCh); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestStreamResponseHTTPError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized"}`))
	}))
	defer ts.Close()

	c, err := New(Config{BaseURL: ts.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req, _ := http.NewRequest("GET", ts.URL+"/stream", nil)
	ch, errCh := c.StreamResponse(context.Background(), req)

	events := collectEvents(ch, errCh, 0)
	if len(events) != 0 {
		t.Fatalf("expected no events, got %d", len(events))
	}

	select {
	case e := <-errCh:
		if e == nil {
			t.Fatal("expected error, got nil")
		}
		he, ok := e.(*HTTPError)
		if !ok {
			t.Fatalf("expected *HTTPError, got %T", e)
		}
		if he.StatusCode != http.StatusUnauthorized {
			t.Errorf("StatusCode = %d, want %d", he.StatusCode, http.StatusUnauthorized)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for error")
	}
}

func TestStreamResponseContextCancel(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Fatal("expected http.Flusher")
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		fmt.Fprintln(w, `{"delta":"first"}`)
		flusher.Flush()

		select {
		case <-r.Context().Done():
			return
		case <-time.After(5 * time.Second):
			t.Log("test timeout while waiting for context cancel")
			return
		}
	}))
	defer ts.Close()

	c, err := New(Config{BaseURL: ts.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, "GET", ts.URL+"/stream", nil)
	ch, errCh := c.StreamResponse(ctx, req)

	evt := <-ch
	if string(evt.Data) != `{"delta":"first"}` {
		t.Errorf("got %q", evt.Data)
	}

	cancel()

	select {
	case _, ok := <-ch:
		if ok {
			t.Error("ch not closed after cancel")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for ch to close after cancel")
	}

	select {
	case _, ok := <-errCh:
		if ok {
			t.Error("errCh not closed after cancel")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for errCh to close after cancel")
	}
}

func TestStreamOllamaGenerate(t *testing.T) {
	var gotPath string
	var gotAuth string
	var gotBody []byte

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		buf := make([]byte, 4096)
		n, _ := r.Body.Read(buf)
		gotBody = buf[:n]

		w.Header().Set("Content-Type", "application/x-ndjson")
		fmt.Fprintln(w, `{"response":"hello","done":false}`)
		fmt.Fprintln(w, `{"response":" world","done":true}`)
	}))
	defer ts.Close()

	c, err := New(Config{BaseURL: ts.URL, APIKey: "secret"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ch, errCh := c.StreamOllamaGenerate(context.Background(), map[string]any{"model": "llama3", "prompt": "hi"})

	events := collectEvents(ch, errCh, 2)
	if len(events) != 2 {
		t.Fatalf("got %d events, want 2", len(events))
	}

	if gotPath != "/ollama/api/generate" {
		t.Errorf("path = %q, want /ollama/api/generate", gotPath)
	}
	if gotAuth != "Bearer secret" {
		t.Errorf("auth = %q, want Bearer secret", gotAuth)
	}
	if !strings.Contains(string(gotBody), `"model":"llama3"`) {
		t.Errorf("body = %q, missing model", gotBody)
	}
	if err := drainErrors(errCh); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestStreamOllamaChat(t *testing.T) {
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/x-ndjson")
		fmt.Fprintln(w, `{"message":{"content":"hi"},"done":true}`)
	}))
	defer ts.Close()

	c, err := New(Config{BaseURL: ts.URL, APIKey: "secret"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ch, errCh := c.StreamOllamaChat(context.Background(), map[string]any{"model": "llama3", "messages": []any{}})

	events := collectEvents(ch, errCh, 1)
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1", len(events))
	}
	if gotPath != "/ollama/api/chat" {
		t.Errorf("path = %q, want /ollama/api/chat", gotPath)
	}
	if err := drainErrors(errCh); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestStreamChatCompletion(t *testing.T) {
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/x-ndjson")
		fmt.Fprintln(w, `{"object":"chat.completion.chunk","choices":[{"delta":{"content":"hi"}}]}`)
	}))
	defer ts.Close()

	c, err := New(Config{BaseURL: ts.URL, APIKey: "secret"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ch, errCh := c.StreamChatCompletion(context.Background(), map[string]any{
		"model":    "gpt-4",
		"messages": []any{},
		"stream":   true,
	})

	events := collectEvents(ch, errCh, 1)
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1", len(events))
	}
	if gotPath != "/api/v1/chat/completions" {
		t.Errorf("path = %q, want /api/v1/chat/completions", gotPath)
	}
	if events[0].Type != "chat.completion.chunk" {
		t.Errorf("Type = %q, want chat.completion.chunk", events[0].Type)
	}
	if err := drainErrors(errCh); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestExtractType(t *testing.T) {
	tests := []struct {
		json string
		want string
	}{
		{`{"type":"token"}`, "token"},
		{`{"object":"chat.completion.chunk"}`, "chat.completion.chunk"},
		{`{"delta":"hello"}`, ""},
		{`{}`, ""},
		{`invalid`, ""},
		{`{"type":"done","object":"ignored"}`, "done"},
	}
	for _, tt := range tests {
		got := extractType([]byte(tt.json))
		if got != tt.want {
			t.Errorf("extractType(%q) = %q, want %q", tt.json, got, tt.want)
		}
	}
}

func TestStreamNilContext(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		fmt.Fprintln(w, `{"ok":true}`)
	}))
	defer ts.Close()

	c, err := New(Config{BaseURL: ts.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req, _ := http.NewRequest("GET", ts.URL+"/stream", nil)
	ch, errCh := c.StreamResponse(nil, req) //nolint:staticcheck // intentionally testing defensive nil context fallback

	events := collectEvents(ch, errCh, 1)
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1", len(events))
	}
	if err := drainErrors(errCh); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func collectEvents(ch <-chan StreamEvent, errCh <-chan error, want int) []StreamEvent {
	var events []StreamEvent
	done := false
	for !done {
		select {
		case evt, ok := <-ch:
			if !ok {
				done = true
			} else {
				events = append(events, evt)
				if want > 0 && len(events) >= want {
					return events
				}
			}
		case <-time.After(2 * time.Second):
			done = true
		}
	}
	return events
}

func drainErrors(errCh <-chan error) error {
	select {
	case e := <-errCh:
		return e
	case <-time.After(time.Second):
		return nil
	}
}
