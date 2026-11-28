package client_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/notfixingit3/openwebui-go/client"
)

func TestSystemAndUntaggedEndpoints(t *testing.T) {
	t.Parallel()

	type callRecord struct {
		method string
		path   string
		query  string
		auth   string
	}
	var last callRecord

	c := newMockClient(t, "https://openwebui.example.com", "sk-test", 0, func(req *http.Request) (*http.Response, error) {
		last = callRecord{
			method: req.Method,
			path:   req.URL.Path,
			query:  req.URL.RawQuery,
			auth:   req.Header.Get("Authorization"),
		}
		if req.URL.Path == "/opensearch.xml" || strings.HasPrefix(req.URL.Path, "/cache/") ||
			strings.HasSuffix(req.URL.Path, "/authorize") || strings.HasSuffix(req.URL.Path, "/login") ||
			strings.HasSuffix(req.URL.Path, "/speech") {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/octet-stream"}},
				Body:       io.NopCloser(strings.NewReader("raw-payload")),
			}, nil
		}
		if req.URL.Path == "/api/v1/chats/list" {
			return jsonResponse(http.StatusOK, `[{"id":"c1","title":"Chat 1","updated_at":1,"created_at":1}]`), nil
		}
		return jsonResponse(http.StatusOK, `{"ok":true}`), nil
	})

	ctx := context.Background()
	refresh := true

	// Public system endpoints (must NOT send Authorization header)
	if _, err := c.GetAppChangelog(ctx); err != nil || last.path != "/api/changelog" || last.auth != "" {
		t.Errorf("GetAppChangelog: err=%v last=%+v", err, last)
	}
	if _, err := c.GetManifest(ctx); err != nil || last.path != "/manifest.json" || last.auth != "" {
		t.Errorf("GetManifest: err=%v last=%+v", err, last)
	}
	if b, err := c.GetOpenSearchXML(ctx); err != nil || string(b) != "raw-payload" || last.path != "/opensearch.xml" || last.auth != "" {
		t.Errorf("GetOpenSearchXML: err=%v last=%+v", err, last)
	}
	if _, err := c.OAuthBackchannelLogout(ctx); err != nil || last.path != "/oauth/backchannel-logout" || last.auth != "" {
		t.Errorf("OAuthBackchannelLogout: err=%v last=%+v", err, last)
	}
	if _, err := c.OAuthLogin(ctx, "github"); err != nil || last.path != "/oauth/github/login" || last.auth != "" {
		t.Errorf("OAuthLogin: err=%v last=%+v", err, last)
	}
	if _, err := c.OAuthCallback(ctx, "github", map[string]string{"code": "123"}); err != nil || last.path != "/oauth/github/callback" || last.query != "code=123" || last.auth != "" {
		t.Errorf("OAuthCallback: err=%v last=%+v", err, last)
	}
	if _, err := c.OAuthLoginCallback(ctx, "github", map[string]string{"state": "xyz"}); err != nil || last.path != "/oauth/github/login/callback" || last.query != "state=xyz" || last.auth != "" {
		t.Errorf("OAuthLoginCallback: err=%v last=%+v", err, last)
	}

	// Authenticated endpoints
	if _, err := c.GetAppLatestReleaseVersion(ctx); err != nil || last.path != "/api/version/updates" || last.auth != "Bearer sk-test" {
		t.Errorf("GetAppLatestReleaseVersion: err=%v last=%+v", err, last)
	}
	if _, err := c.ChatCompletion(ctx, map[string]any{"model": "gpt-4o"}); err != nil || last.path != "/api/v1/chat/completions" {
		t.Errorf("ChatCompletion: err=%v last=%+v", err, last)
	}
	if _, err := c.GenerateLegacyChatCompletion(ctx, map[string]any{"model": "gpt-4o"}); err != nil || last.path != "/api/chat/completions" {
		t.Errorf("GenerateLegacyChatCompletion: err=%v last=%+v", err, last)
	}
	if _, err := c.ChatCompleted(ctx, map[string]any{"id": "1"}); err != nil || last.path != "/api/chat/completed" {
		t.Errorf("ChatCompleted: err=%v last=%+v", err, last)
	}
	if _, err := c.ChatAction(ctx, "act-1", map[string]any{}); err != nil || last.path != "/api/chat/actions/act-1" {
		t.Errorf("ChatAction: err=%v last=%+v", err, last)
	}
	if _, err := c.CreateEmbeddings(ctx, map[string]any{"input": "hi"}); err != nil || last.path != "/api/v1/embeddings" {
		t.Errorf("CreateEmbeddings: err=%v last=%+v", err, last)
	}
	if _, err := c.CreateLegacyEmbeddings(ctx, map[string]any{"input": "hi"}); err != nil || last.path != "/api/embeddings" {
		t.Errorf("CreateLegacyEmbeddings: err=%v last=%+v", err, last)
	}
	if _, err := c.GenerateMessages(ctx, map[string]any{}); err != nil || last.path != "/api/v1/messages" {
		t.Errorf("GenerateMessages: err=%v last=%+v", err, last)
	}
	if _, err := c.GenerateLegacyMessage(ctx, map[string]any{}); err != nil || last.path != "/api/message" {
		t.Errorf("GenerateLegacyMessage: err=%v last=%+v", err, last)
	}
	if _, err := c.GetAllModels(ctx, &refresh); err != nil || last.path != "/api/v1/models" || last.query != "refresh=true" {
		t.Errorf("GetAllModels: err=%v last=%+v", err, last)
	}
	if _, err := c.GetAllModelsLegacy(ctx, &refresh); err != nil || last.path != "/api/models" || last.query != "refresh=true" {
		t.Errorf("GetAllModelsLegacy: err=%v last=%+v", err, last)
	}
	if _, err := c.GetBaseModelsLegacy(ctx); err != nil || last.path != "/api/models/base" {
		t.Errorf("GetBaseModelsLegacy: err=%v last=%+v", err, last)
	}
	if _, err := c.UnloadModelLegacy(ctx, client.ModelUnloadForm{Model: "llama3"}); err != nil || last.path != "/api/models/unload" {
		t.Errorf("UnloadModelLegacy: err=%v last=%+v", err, last)
	}
	if _, err := c.ListActiveTasks(ctx); err != nil || last.path != "/api/tasks" {
		t.Errorf("ListActiveTasks: err=%v last=%+v", err, last)
	}
	if _, err := c.ListTasksByChatID(ctx, "c-1"); err != nil || last.path != "/api/tasks/chat/c-1" {
		t.Errorf("ListTasksByChatID: err=%v last=%+v", err, last)
	}
	if _, err := c.StopTasksByChatID(ctx, "c-1"); err != nil || last.path != "/api/tasks/chat/c-1/stop" {
		t.Errorf("StopTasksByChatID: err=%v last=%+v", err, last)
	}
	if _, err := c.StopTask(ctx, "t-1"); err != nil || last.path != "/api/tasks/stop/t-1" {
		t.Errorf("StopTask: err=%v last=%+v", err, last)
	}
	if _, err := c.GetCurrentUsage(ctx); err != nil || last.path != "/api/usage" {
		t.Errorf("GetCurrentUsage: err=%v last=%+v", err, last)
	}
	if _, err := c.GetWebhookURL(ctx); err != nil || last.path != "/api/webhook" || last.method != http.MethodGet {
		t.Errorf("GetWebhookURL: err=%v last=%+v", err, last)
	}
	if _, err := c.UpdateWebhookURL(ctx, client.UrlForm{Url: "https://hook.example.com"}); err != nil || last.path != "/api/webhook" || last.method != http.MethodPost {
		t.Errorf("UpdateWebhookURL: err=%v last=%+v", err, last)
	}
	if b, err := c.GetCacheFile(ctx, "images/generated/pic.png"); err != nil || string(b) != "raw-payload" || last.path != "/cache/images/generated/pic.png" {
		t.Errorf("GetCacheFile: err=%v last=%+v", err, last)
	}
	if _, err := c.OAuthClientAuthorize(ctx, "mcp-1"); err != nil || last.path != "/oauth/clients/mcp-1/authorize" {
		t.Errorf("OAuthClientAuthorize: err=%v last=%+v", err, last)
	}
	if _, err := c.OAuthClientCallback(ctx, "mcp-1", map[string]string{"code": "abc"}); err != nil || last.path != "/oauth/clients/mcp-1/callback" || last.query != "code=abc" {
		t.Errorf("OAuthClientCallback: err=%v last=%+v", err, last)
	}
	if chats, err := c.ListChats(ctx, client.ListSessionChatsOptions{Page: 2}); err != nil || len(chats) != 1 || last.path != "/api/v1/chats/list" || last.query != "page=2" {
		t.Errorf("ListChats: err=%v last=%+v", err, last)
	}
	if audio, err := c.GenerateOpenAISpeech(ctx, json.RawMessage(`{"input":"hi"}`)); err != nil || string(audio) != "raw-payload" || last.path != "/openai/audio/speech" {
		t.Errorf("GenerateOpenAISpeech: err=%v last=%+v", err, last)
	}
	if _, err := c.GetPromptHistoryDiff(ctx, "p1", "h1", "h2"); err != nil || last.path != "/api/v1/prompts/id/p1/history/diff" || !strings.Contains(last.query, "from_id=h1") || !strings.Contains(last.query, "to_id=h2") {
		t.Errorf("GetPromptHistoryDiff: err=%v last=%+v", err, last)
	}
}

func TestSSEStreamingSupport(t *testing.T) {
	t.Parallel()

	ssePayload := strings.Join([]string{
		": keep-alive",
		"event: message_delta",
		`data: {"delta":"Hello"}`,
		"",
		`data: {"object":"chat.completion.chunk","choices":[{"delta":{"content":" world"}}]}`,
		"",
		"data: [DONE]",
		`data: {"ignored_after_done":true}`,
	}, "\r\n") + "\r\n"

	var gotPaths []string
	c := newMockClient(t, "https://openwebui.example.com", "sk-test", 0, func(req *http.Request) (*http.Response, error) {
		gotPaths = append(gotPaths, req.URL.Path)
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
			Body:       io.NopCloser(strings.NewReader(ssePayload)),
		}, nil
	})

	events, errs := c.StreamLegacyChatCompletion(context.Background(), map[string]any{"stream": true})
	var collected []client.StreamEvent
	for evt := range events {
		collected = append(collected, evt)
	}
	if err := <-errs; err != nil {
		t.Fatalf("unexpected stream error: %v", err)
	}

	if len(collected) != 2 {
		t.Fatalf("got %d events, want 2 (stopped cleanly at [DONE])", len(collected))
	}
	if collected[0].Type != "message_delta" || string(collected[0].Data) != `{"delta":"Hello"}` {
		t.Errorf("event[0] = %+v", collected[0])
	}
	if collected[1].Type != "chat.completion.chunk" {
		t.Errorf("event[1].Type = %q, want chat.completion.chunk", collected[1].Type)
	}

	// Also verify StreamOpenAIChatCompletion hits /openai/chat/completions.
	ev2, err2 := c.StreamOpenAIChatCompletion(context.Background(), map[string]any{"stream": true})
	for range ev2 {
	}
	if err := <-err2; err != nil {
		t.Fatalf("StreamOpenAIChatCompletion error: %v", err)
	}
	if len(gotPaths) != 2 || gotPaths[0] != "/api/chat/completions" || gotPaths[1] != "/openai/chat/completions" {
		t.Errorf("gotPaths = %v", gotPaths)
	}
}
