package client

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestClientDefaults(t *testing.T) {
	c, err := New(Config{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.cfg.BaseURL != defaultBaseURL {
		t.Errorf("BaseURL = %q, want %q", c.cfg.BaseURL, defaultBaseURL)
	}
	if c.http == nil {
		t.Fatalf("HTTPClient is nil")
	}
	if c.http.Timeout != defaultTimeout {
		t.Errorf("Timeout = %v, want %v", c.http.Timeout, defaultTimeout)
	}
}

func TestEnvFallback(t *testing.T) {
	const envKey = "test-api-key-123"
	os.Setenv("OPENWEBUI_API_KEY", envKey)
	defer os.Unsetenv("OPENWEBUI_API_KEY")

	c, err := New(Config{BaseURL: "http://example.com"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.apiKey != envKey {
		t.Errorf("apiKey = %q, want %q", c.apiKey, envKey)
	}
}

func TestConfigKeyOverridesEnv(t *testing.T) {
	os.Setenv("OPENWEBUI_API_KEY", "env-key")
	defer os.Unsetenv("OPENWEBUI_API_KEY")

	c, err := New(Config{BaseURL: "http://example.com", APIKey: "cfg-key"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.apiKey != "cfg-key" {
		t.Errorf("apiKey = %q, want %q", c.apiKey, "cfg-key")
	}
}

func TestHTTPError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c, err := New(Config{BaseURL: ts.URL, APIKey: "key"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = c.do(context.Background(), "GET", "/test", nil, nil)
	if err == nil {
		t.Fatal("expected HTTPError, got nil")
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

func TestBuildURL(t *testing.T) {
	c, err := New(Config{BaseURL: "http://localhost:8080/api/v1/"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	u := c.buildURL("/users/{id}", map[string]string{"id": "42", "expand": "groups"})
	want := "http://localhost:8080/api/v1/users/42?expand=groups"
	if u != want {
		t.Errorf("buildURL = %q, want %q", u, want)
	}
}

func TestDoWithNilContext(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	c, err := New(Config{BaseURL: ts.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result map[string]any
	if err := c.do(nil, "GET", "/test", nil, &result); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["ok"] != true {
		t.Errorf("result = %v", result)
	}
}

func TestAuthHeaderSet(t *testing.T) {
	var got string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ts.Close()

	c, err := New(Config{BaseURL: ts.URL, APIKey: "my-token"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	c.do(context.Background(), "GET", "/test", nil, nil)
	if got != "Bearer my-token" {
		t.Errorf("Authorization = %q, want %q", got, "Bearer my-token")
	}
}

func TestPublicNoAuthHeader(t *testing.T) {
	var got string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ts.Close()

	c, err := New(Config{BaseURL: ts.URL, APIKey: "my-token"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	c.doPublic(context.Background(), "GET", "/test", nil, nil)
	if got != "" {
		t.Errorf("Authorization = %q, want empty", got)
	}
}

func setupClient(t *testing.T, ts *httptest.Server) *Client {
	t.Helper()
	c, err := New(Config{BaseURL: ts.URL, APIKey: "test-key"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return c
}

func TestDoQuery(t *testing.T) {
	t.Parallel()
	var gotURL string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURL = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	var result map[string]any
	q := map[string]string{"id": "42", "page": "3"}
	if err := c.doQuery(context.Background(), "GET", "/items/{id}", q, nil, &result); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotURL, "/items/42") {
		t.Errorf("URL missing path substitution: %q", gotURL)
	}
	if !strings.Contains(gotURL, "page=3") {
		t.Errorf("URL missing query param: %q", gotURL)
	}
	if result["ok"] != true {
		t.Errorf("result = %v", result)
	}
}

func TestDoRaw(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`raw-data`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	resp, err := c.doRaw(context.Background(), "GET", "/raw", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "raw-data" {
		t.Errorf("body = %q, want %q", body, "raw-data")
	}
}

func TestDoRawError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	resp, err := c.doRaw(context.Background(), "GET", "/raw-error", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}
	resp.Body.Close()
}

func TestDoMultipart(t *testing.T) {
	t.Parallel()
	var gotContentType string
	cts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"uploaded":true}`))
	}))
	defer cts.Close()

	c := setupClient(t, cts)
	body := strings.NewReader("--test-boundary\r\nContent-Disposition: form-data; name=\"file\"\r\n\r\ntest content\r\n--test-boundary--")
	contentType := "multipart/form-data; boundary=test-boundary"
	var result map[string]any
	if err := c.doMultipart(context.Background(), "POST", "/upload", body, contentType, &result); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(gotContentType, "multipart/form-data") {
		t.Errorf("Content-Type = %q, want multipart/form-data", gotContentType)
	}
	if result["uploaded"] != true {
		t.Errorf("result = %v", result)
	}
}

func TestBuildURLWithQuery(t *testing.T) {
	t.Parallel()
	c, err := New(Config{BaseURL: "http://localhost:8080"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	u := c.buildURL("/users/{id}/orders", map[string]string{"id": "42", "status": "active"})
	want := "http://localhost:8080/users/42/orders?status=active"
	if u != want {
		t.Errorf("buildURL = %q, want %q", u, want)
	}
}

func TestBuildURLURLEncoding(t *testing.T) {
	t.Parallel()
	c, err := New(Config{BaseURL: "http://localhost:8080"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// url.PathEscape encodes '[' and ']' as %5B / %5D but leaves
	// sub-delims like '@' and '+' unencoded (valid in path segments per RFC 3986).
	u := c.buildURL("/users/{name}", map[string]string{"name": "[alice]"})
	want := "http://localhost:8080/users/%5Balice%5D"
	if u != want {
		t.Errorf("buildURL = %q, want %q", u, want)
	}
}
