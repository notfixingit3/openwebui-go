package client_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/notfixingit3/openwebui-go/client"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func newMockClient(t *testing.T, baseURL, apiKey string, maxBytes int64, fn roundTripFunc) *client.Client {
	t.Helper()
	hc := &http.Client{Transport: fn}
	c, err := client.New(client.Config{
		BaseURL:          baseURL,
		APIKey:           apiKey,
		HTTPClient:       hc,
		MaxResponseBytes: maxBytes,
	})
	if err != nil {
		t.Fatalf("client.New failed: %v", err)
	}
	return c
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestBlackBoxReExportedTypes(t *testing.T) {
	t.Parallel()

	var gotPath string
	c := newMockClient(t, "https://openwebui.example.com", "sk-secret", 0, func(req *http.Request) (*http.Response, error) {
		gotPath = req.URL.Path
		return jsonResponse(http.StatusOK, `{"id":"chat-1","user_id":"u-1","title":"Hello","chat":{},"updated_at":1,"created_at":1,"archived":false}`), nil
	})

	// External callers must be able to construct request structs via package client alone.
	chat, err := c.CreateChat(context.Background(), client.ChatForm{
		Chat: json.RawMessage(`{"title":"Hello"}`),
	})
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}
	if gotPath != "/api/v1/chats/new" {
		t.Errorf("path = %q, want /api/v1/chats/new", gotPath)
	}
	if chat.Id != "chat-1" {
		t.Errorf("chat.Id = %q, want chat-1", chat.Id)
	}
}

func TestBaseURLValidation(t *testing.T) {
	t.Parallel()

	invalidURLs := []string{
		"ftp://example.com",
		"file:///etc/passwd",
		"javascript:alert(1)",
		"localhost:8080",
		"http://",
		"https://",
		"/relative/path",
	}

	for _, raw := range invalidURLs {
		if _, err := client.New(client.Config{BaseURL: raw}); err == nil {
			t.Errorf("client.New(%q) succeeded, expected validation error", raw)
		}
	}

	validURLs := []string{
		"",
		"http://localhost:8080",
		"https://openwebui.example.com/subpath",
	}
	for _, raw := range validURLs {
		if _, err := client.New(client.Config{BaseURL: raw}); err != nil {
			t.Errorf("client.New(%q) failed unexpectedly: %v", raw, err)
		}
	}
}

func TestPathTraversalRejected(t *testing.T) {
	t.Parallel()

	c := newMockClient(t, "https://openwebui.example.com", "sk-secret", 0, func(req *http.Request) (*http.Response, error) {
		t.Fatalf("request should have been blocked before RoundTrip: %s", req.URL.String())
		return nil, nil
	})

	traversalPayloads := []string{
		"",
		".",
		"..",
		"../admin",
		"../../api/v1/users/all",
		`foo\..\bar`,
	}

	for _, bad := range traversalPayloads {
		if _, err := c.GetFile(context.Background(), bad); !errors.Is(err, client.ErrPathTraversal) {
			t.Errorf("GetFile(%q) err = %v, want ErrPathTraversal", bad, err)
		}
		if _, err := c.GetUser(context.Background(), bad); !errors.Is(err, client.ErrPathTraversal) {
			t.Errorf("GetUser(%q) err = %v, want ErrPathTraversal", bad, err)
		}
	}

	// Subpath endpoints must allow normal slashes ("v1/models") while blocking dot-segments.
	subpathTraversal := []string{
		"..",
		"../api/v1/users/all",
		"v1/../../admin",
		`v1\..\admin`,
	}
	for _, bad := range subpathTraversal {
		if _, err := c.OpenAIProxy(context.Background(), http.MethodGet, bad, nil); !errors.Is(err, client.ErrPathTraversal) {
			t.Errorf("OpenAIProxy(%q) err = %v, want ErrPathTraversal", bad, err)
		}
		if _, err := c.GetCacheFile(context.Background(), bad); !errors.Is(err, client.ErrPathTraversal) {
			t.Errorf("GetCacheFile(%q) err = %v, want ErrPathTraversal", bad, err)
		}
		if _, err := c.ProxyTerminal(context.Background(), http.MethodGet, "srv1", bad, nil); !errors.Is(err, client.ErrPathTraversal) {
			t.Errorf("ProxyTerminal(%q) err = %v, want ErrPathTraversal", bad, err)
		}
	}
}

func TestModelIDWithSlashIsEscapedInSingleSegment(t *testing.T) {
	t.Parallel()

	var gotEscapedPath string
	c := newMockClient(t, "https://openwebui.example.com", "sk-secret", 0, func(req *http.Request) (*http.Response, error) {
		gotEscapedPath = req.URL.EscapedPath()
		return jsonResponse(http.StatusOK, `{"model_id":"meta-llama/Llama-3","history":[]}`), nil
	})

	if _, err := c.GetModelHistory(context.Background(), "meta-llama/Llama-3"); err != nil {
		t.Fatalf("GetModelHistory failed: %v", err)
	}
	want := "/api/v1/evaluations/leaderboard/meta-llama%2FLlama-3/history"
	if gotEscapedPath != want {
		t.Errorf("EscapedPath = %q, want %q", gotEscapedPath, want)
	}
}

func TestAPIKeyRedactionInFormatting(t *testing.T) {
	t.Parallel()

	const secret = "sk-live-super-secret-token-99999"
	cfg := client.Config{
		BaseURL: "https://openwebui.example.com",
		APIKey:  secret,
	}
	c, err := client.New(cfg)
	if err != nil {
		t.Fatalf("client.New: %v", err)
	}

	for _, formatted := range []string{
		cfg.String(),
		fmt.Sprintf("%v", cfg),
		fmt.Sprintf("%+v", cfg),
		fmt.Sprintf("%#v", cfg),
		c.String(),
		fmt.Sprintf("%v", c),
		fmt.Sprintf("%+v", c),
		fmt.Sprintf("%#v", c),
	} {
		if strings.Contains(formatted, secret) {
			t.Errorf("formatted output leaked secret API key: %q", formatted)
		}
	}
}

func TestMaxResponseBytesLimit(t *testing.T) {
	t.Parallel()

	oversized := bytes.Repeat([]byte("A"), 2048)
	c := newMockClient(t, "https://openwebui.example.com", "sk-secret", 1024, func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/octet-stream"}},
			Body:       io.NopCloser(bytes.NewReader(oversized)),
		}, nil
	})

	_, err := c.DownloadDB(context.Background())
	if err == nil || !strings.Contains(err.Error(), "exceeds maximum size") {
		t.Fatalf("DownloadDB err = %v, want max size error", err)
	}

	// Streaming variant must NOT enforce the buffered MaxResponseBytes limit.
	rc, err := c.DownloadDBStream(context.Background())
	if err != nil {
		t.Fatalf("DownloadDBStream failed: %v", err)
	}
	defer rc.Close()
	all, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("io.ReadAll(stream): %v", err)
	}
	if len(all) != 2048 {
		t.Errorf("stream len = %d, want 2048", len(all))
	}
}

func TestValidationErrorAsAndIntegerLoc(t *testing.T) {
	t.Parallel()

	body := `{"detail":[{"loc":["body","messages",0,"content"],"msg":"field required","type":"missing"}]}`
	c := newMockClient(t, "https://openwebui.example.com", "sk-secret", 0, func(req *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusUnprocessableEntity, body), nil
	})

	_, err := c.ChatCompletion(context.Background(), map[string]any{"model": "gpt-4o"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var httpErr *client.HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != 422 {
		t.Fatalf("errors.As(*HTTPError) failed: %v", err)
	}

	var valErr *client.HTTPValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("errors.As(*HTTPValidationError) failed: %v", err)
	}
	if len(valErr.Detail) != 1 {
		t.Fatalf("len(Detail) = %d, want 1", len(valErr.Detail))
	}
	gotLoc := strings.Join(valErr.Detail[0].Loc, ".")
	if gotLoc != "body.messages.0.content" {
		t.Errorf("Loc = %q, want body.messages.0.content", gotLoc)
	}
	if !strings.Contains(valErr.Error(), "body.messages.0.content: field required") {
		t.Errorf("valErr.Error() = %q", valErr.Error())
	}
	if !errors.As(valErr, &httpErr) {
		t.Errorf("expected HTTPValidationError.Unwrap() to unwrap to *HTTPError")
	}
}

func TestHTTPErrorTruncation(t *testing.T) {
	t.Parallel()

	huge := strings.Repeat("X", 2000)
	he := &client.HTTPError{
		StatusCode: http.StatusBadGateway,
		Body:       []byte(huge),
		Message:    huge,
	}
	if len(he.Error()) > 600 || !strings.HasSuffix(he.Error(), "...(truncated)") {
		t.Errorf("HTTPError.Error() was not safely truncated: len=%d", len(he.Error()))
	}
	if len(he.Body) != 2000 {
		t.Errorf("HTTPError.Body should remain intact, got len=%d", len(he.Body))
	}
}
