package client

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

func TestListChannels(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/channels/" {
			t.Errorf("path = %s, want /api/v1/channels/", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id":"ch1","name":"general","user_id":"u1","created_at":1,"updated_at":1},{"id":"ch2","name":"random","user_id":"u1","created_at":2,"updated_at":2}]`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	channels, err := c.ListChannels(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(channels) != 2 {
		t.Fatalf("len = %d, want 2", len(channels))
	}
	if channels[0].Id != "ch1" || channels[0].Name != "general" {
		t.Errorf("first channel = %+v", channels[0])
	}
	if channels[1].Id != "ch2" || channels[1].Name != "random" {
		t.Errorf("second channel = %+v", channels[1])
	}
}

func TestCreateChannel(t *testing.T) {
	t.Parallel()
	var gotBody string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api/v1/channels/create" {
			t.Errorf("path = %s, want /api/v1/channels/create", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"ch-new","name":"test-channel","user_id":"u1","created_at":1,"updated_at":1}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	name := "test-channel"
	form := &gen.CreateChannelForm{Name: &name}
	result, err := c.CreateChannel(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["id"] != "ch-new" {
		t.Errorf("id = %v, want ch-new", result["id"])
	}
	if !strings.Contains(gotBody, `"name":"test-channel"`) {
		t.Errorf("body missing name: %s", gotBody)
	}
}

func TestSendChannelMessage(t *testing.T) {
	t.Parallel()
	var gotPath string
	var gotBody string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"msg1","content":"hello","user_id":"u1","created_at":1,"updated_at":1}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.OpenWebuiModelsMessagesMessageForm{Content: "hello"}
	result, err := c.SendChannelMessage(context.Background(), "ch1", form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["id"] != "msg1" {
		t.Errorf("id = %v, want msg1", result["id"])
	}
	if !strings.Contains(gotPath, "/api/v1/channels/ch1/messages/post") {
		t.Errorf("path = %s, want /api/v1/channels/ch1/messages/post", gotPath)
	}
	if !strings.Contains(gotBody, `"hello"`) {
		t.Errorf("body missing content: %s", gotBody)
	}
}

func TestAddMessageReaction(t *testing.T) {
	t.Parallel()
	var gotPath string
	var gotBody string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`true`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.ReactionForm{Name: "thumbsup"}
	result, err := c.AddMessageReaction(context.Background(), "ch1", "msg1", form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result {
		t.Error("expected true result")
	}
	if !strings.Contains(gotPath, "/api/v1/channels/ch1/messages/msg1/reactions/add") {
		t.Errorf("path = %s, want /api/v1/channels/ch1/messages/msg1/reactions/add", gotPath)
	}
	if !strings.Contains(gotBody, `"thumbsup"`) {
		t.Errorf("body missing name: %s", gotBody)
	}
}

func TestRemoveMessageReaction(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/channels/ch1/messages/msg1/reactions/remove" {
			t.Errorf("path = %s, want .../reactions/remove", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`true`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.ReactionForm{Name: "thumbsup"}
	result, err := c.RemoveMessageReaction(context.Background(), "ch1", "msg1", form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result {
		t.Error("expected true result")
	}
}

func TestListChannelMessages(t *testing.T) {
	t.Parallel()
	var gotURL string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURL = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id":"msg1","content":"hello","user_id":"u1","created_at":1,"updated_at":1,"reply_count":0}]`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	opts := ListChannelMessagesOptions{Skip: 10, Limit: 5}
	msgs, err := c.ListChannelMessages(context.Background(), "ch1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(msgs) != 1 {
		t.Fatalf("len = %d, want 1", len(msgs))
	}
	if msgs[0].Content != "hello" {
		t.Errorf("content = %s, want hello", msgs[0].Content)
	}
	if !strings.Contains(gotURL, "/api/v1/channels/ch1/messages") {
		t.Errorf("URL missing path: %s", gotURL)
	}
	if !strings.Contains(gotURL, "skip=10") {
		t.Errorf("URL missing skip: %s", gotURL)
	}
	if !strings.Contains(gotURL, "limit=5") {
		t.Errorf("URL missing limit: %s", gotURL)
	}
}

func TestChannelHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"forbidden"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.ListChannels(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	he, ok := err.(*HTTPError)
	if !ok {
		t.Fatalf("expected *HTTPError, got %T", err)
	}
	if he.StatusCode != http.StatusForbidden {
		t.Errorf("StatusCode = %d, want %d", he.StatusCode, http.StatusForbidden)
	}
	if string(he.Body) != `{"error":"forbidden"}` {
		t.Errorf("Body = %s, want %s", he.Body, `{"error":"forbidden"}`)
	}
}
