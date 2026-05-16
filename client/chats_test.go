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

func TestGetUserChats(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/chats/all" {
			t.Errorf("path = %s, want /api/v1/chats/all", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"chat1":{"id":"c1","title":"Test Chat","created_at":1,"updated_at":1}}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetUserChats(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	chat1, ok := result["chat1"].(map[string]any)
	if !ok {
		t.Fatalf("chat1 not found in result: %+v", result)
	}
	if chat1["id"] != "c1" {
		t.Errorf("id = %v, want c1", chat1["id"])
	}
}

func TestCreateChat(t *testing.T) {
	t.Parallel()
	var gotBody string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api/v1/chats/new" {
			t.Errorf("path = %s, want /api/v1/chats/new", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"c1","title":"New Chat","archived":false,"user_id":"u1","created_at":1,"updated_at":1,"chat":{}}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := gen.ChatForm{Chat: []byte(`{"messages":[]}`)}
	chat, err := c.CreateChat(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if chat.Id != "c1" {
		t.Errorf("id = %s, want c1", chat.Id)
	}
	if chat.Title != "New Chat" {
		t.Errorf("title = %s, want New Chat", chat.Title)
	}
	if !strings.Contains(gotBody, `"chat"`) {
		t.Errorf("body missing chat field: %s", gotBody)
	}
}

func TestShareChat(t *testing.T) {
	t.Parallel()
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"c1","title":"Shared Chat","archived":false,"user_id":"u1","share_id":"sh-abc","created_at":1,"updated_at":1,"chat":{}}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	chat, err := c.ShareChat(context.Background(), "c1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if chat.ShareId == nil || *chat.ShareId != "sh-abc" {
		t.Errorf("share_id = %v, want sh-abc", chat.ShareId)
	}
	if !strings.Contains(gotPath, "/api/v1/chats/c1/share") {
		t.Errorf("path = %s, want /api/v1/chats/c1/share", gotPath)
	}
}

func TestGetChatListByFolder(t *testing.T) {
	t.Parallel()
	var gotURL string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURL = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"items":[{"id":"c1","title":"Chat in Folder","user_id":"u1","created_at":1,"updated_at":1}],"total":1}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetChatListByFolder(context.Background(), "f1", 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["total"] != float64(1) {
		t.Errorf("total = %v, want 1", result["total"])
	}
	if !strings.Contains(gotURL, "/api/v1/chats/folder/f1/list") {
		t.Errorf("URL missing path: %s", gotURL)
	}
	if !strings.Contains(gotURL, "page=3") {
		t.Errorf("URL missing page: %s", gotURL)
	}
}

func TestGetChatListByFolderNoPage(t *testing.T) {
	t.Parallel()
	var gotURL string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURL = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"items":[],"total":0}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetChatListByFolder(context.Background(), "f1", 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(gotURL, "page=") {
		t.Errorf("URL should not contain page param: %s", gotURL)
	}
}

func TestChatHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetChat(context.Background(), "missing-id")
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
	if string(he.Body) != `{"error":"not found"}` {
		t.Errorf("Body = %s, want %s", he.Body, `{"error":"not found"}`)
	}
}

func TestCloneChatWithTitle(t *testing.T) {
	t.Parallel()
	var gotBody string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"c2","title":"Cloned Chat","archived":false,"user_id":"u1","created_at":1,"updated_at":1,"chat":{}}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	title := "Cloned Chat"
	chat, err := c.CloneChat(context.Background(), "c1", &title)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if chat.Title != "Cloned Chat" {
		t.Errorf("title = %s, want Cloned Chat", chat.Title)
	}
	if !strings.Contains(gotBody, `Cloned Chat`) {
		t.Errorf("body missing title: %s", gotBody)
	}
}

func TestGetUserChatListByUserID(t *testing.T) {
	t.Parallel()
	var gotURL string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURL = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id":"c1","title":"User Chat","created_at":1,"updated_at":1}]`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	opts := ListChatsFilterOptions{Page: 2, OrderBy: "updated_at", Direction: "desc"}
	chats, err := c.GetUserChatListByUserID(context.Background(), "u1", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(chats) != 1 {
		t.Fatalf("len = %d, want 1", len(chats))
	}
	if chats[0].Title != "User Chat" {
		t.Errorf("title = %s, want User Chat", chats[0].Title)
	}
	if !strings.Contains(gotURL, "/api/v1/chats/list/user/u1") {
		t.Errorf("URL missing path: %s", gotURL)
	}
	if !strings.Contains(gotURL, "page=2") {
		t.Errorf("URL missing page: %s", gotURL)
	}
	if !strings.Contains(gotURL, "order_by=updated_at") {
		t.Errorf("URL missing order_by: %s", gotURL)
	}
	if !strings.Contains(gotURL, "direction=desc") {
		t.Errorf("URL missing direction: %s", gotURL)
	}
}
