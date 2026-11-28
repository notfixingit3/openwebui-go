package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	defaultBaseURL          = "http://localhost:8080"
	defaultTimeout          = 30 * time.Second
	DefaultMaxResponseBytes = 64 << 20 // 64 MiB default cap on buffered responses
	maxErrorBodyBytes       = 1 << 20  // 1 MiB cap on error response bodies
)

var placeholderRe = regexp.MustCompile(`\{([^{}]+)\}`)

// Config holds the configuration for the Client.
type Config struct {
	APIKey           string
	BaseURL          string
	HTTPClient       *http.Client
	MaxResponseBytes int64
}

// String returns a safe string representation with APIKey redacted.
func (c Config) String() string {
	key := ""
	if c.APIKey != "" {
		key = "[REDACTED]"
	}
	return fmt.Sprintf("Config{BaseURL:%q, APIKey:%q, MaxResponseBytes:%d}", c.BaseURL, key, c.MaxResponseBytes)
}

// GoString implements fmt.GoStringer with APIKey redacted.
func (c Config) GoString() string {
	return c.String()
}

// Client is the Go SDK client for the Open WebUI REST API.
type Client struct {
	cfg              Config
	base             *url.URL
	http             *http.Client
	streamHTTP       *http.Client
	apiKey           string
	maxResponseBytes int64
}

// String returns a safe string representation with the API key redacted.
func (c *Client) String() string {
	if c == nil {
		return "<nil>"
	}
	hasKey := c.apiKey != ""
	return fmt.Sprintf("Client{BaseURL:%q, Authenticated:%t}", c.base.String(), hasKey)
}

// GoString implements fmt.GoStringer with the API key redacted.
func (c *Client) GoString() string {
	return c.String()
}

// New constructs a new Client from the provided Config.
//
// Defaults:
//   - BaseURL: "http://localhost:8080"
//   - HTTPClient: &http.Client{Timeout: 30s} (streaming requests use ResponseHeaderTimeout: 30s without a body-read deadline)
//   - APIKey: falls back to OPENWEBUI_API_KEY environment variable if cfg.APIKey is empty
//   - MaxResponseBytes: 64 MiB
func New(cfg Config) (*Client, error) {
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}

	u, err := url.Parse(cfg.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL %q: %w", cfg.BaseURL, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("invalid base URL %q: scheme must be http or https", cfg.BaseURL)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("invalid base URL %q: host is required", cfg.BaseURL)
	}

	redirectPolicy := sameOriginAuthRedirect(u)

	hc := cfg.HTTPClient
	var streamHC *http.Client
	if hc == nil {
		hc = &http.Client{
			Timeout:       defaultTimeout,
			CheckRedirect: redirectPolicy,
		}
		streamHC = &http.Client{
			Timeout:       0,
			Transport:     newStreamTransport(),
			CheckRedirect: redirectPolicy,
		}
	} else {
		streamHC = hc
	}

	key := cfg.APIKey
	if key == "" {
		key = os.Getenv("OPENWEBUI_API_KEY")
	}

	maxBytes := cfg.MaxResponseBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxResponseBytes
	}

	return &Client{
		cfg:              cfg,
		base:             u,
		http:             hc,
		streamHTTP:       streamHC,
		apiKey:           key,
		maxResponseBytes: maxBytes,
	}, nil
}

func newStreamTransport() http.RoundTripper {
	if dt, ok := http.DefaultTransport.(*http.Transport); ok {
		cloned := dt.Clone()
		if cloned.ResponseHeaderTimeout == 0 {
			cloned.ResponseHeaderTimeout = defaultTimeout
		}
		return cloned
	}
	return http.DefaultTransport
}

func sameOriginAuthRedirect(base *url.URL) func(req *http.Request, via []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return fmt.Errorf("stopped after 10 redirects")
		}
		if !strings.EqualFold(req.URL.Host, base.Host) ||
			(strings.EqualFold(base.Scheme, "https") && !strings.EqualFold(req.URL.Scheme, "https")) {
			req.Header.Del("Authorization")
		}
		return nil
	}
}

type requestSpec struct {
	method      string
	path        string
	query       map[string]string
	subpathKeys map[string]bool
	body        any
	rawBody     io.Reader
	contentType string
	accept      string
	withAuth    bool
}

// do sends an authenticated JSON HTTP request.
func (c *Client) do(ctx context.Context, method, path string, body, result any) error {
	return c.sendJSON(ctx, requestSpec{
		method:   method,
		path:     path,
		body:     body,
		withAuth: true,
	}, result)
}

// doPublic sends an unauthenticated JSON HTTP request (for public endpoints).
func (c *Client) doPublic(ctx context.Context, method, path string, body, result any) error {
	return c.sendJSON(ctx, requestSpec{
		method:   method,
		path:     path,
		body:     body,
		withAuth: false,
	}, result)
}

// doQuery sends an authenticated JSON HTTP request with path/query parameter substitution.
func (c *Client) doQuery(ctx context.Context, method, path string, query map[string]string, body, result any) error {
	return c.sendJSON(ctx, requestSpec{
		method:   method,
		path:     path,
		query:    query,
		body:     body,
		withAuth: true,
	}, result)
}

// doQueryPublic sends an unauthenticated JSON HTTP request with path/query parameter substitution.
func (c *Client) doQueryPublic(ctx context.Context, method, path string, query map[string]string, body, result any) error {
	return c.sendJSON(ctx, requestSpec{
		method:   method,
		path:     path,
		query:    query,
		body:     body,
		withAuth: false,
	}, result)
}

// doSubpath sends an authenticated JSON HTTP request where subpathKey allows slash-delimited relative segments.
func (c *Client) doSubpath(ctx context.Context, method, path string, params map[string]string, subpathKey string, body, result any) error {
	return c.sendJSON(ctx, requestSpec{
		method:      method,
		path:        path,
		query:       params,
		subpathKeys: map[string]bool{subpathKey: true},
		body:        body,
		withAuth:    true,
	}, result)
}

// doBytes sends an authenticated HTTP request and returns the raw response bytes.
func (c *Client) doBytes(ctx context.Context, method, path string, query map[string]string, body any) ([]byte, error) {
	return c.sendBytes(ctx, requestSpec{
		method:   method,
		path:     path,
		query:    query,
		body:     body,
		accept:   "*/*",
		withAuth: true,
	})
}

// doBytesPublic sends an unauthenticated HTTP request and returns the raw response bytes.
func (c *Client) doBytesPublic(ctx context.Context, method, path string, query map[string]string, body any) ([]byte, error) {
	return c.sendBytes(ctx, requestSpec{
		method:   method,
		path:     path,
		query:    query,
		body:     body,
		accept:   "*/*",
		withAuth: false,
	})
}

// doBytesSubpath sends an authenticated HTTP request with a slash-delimited subpath parameter and returns raw bytes.
func (c *Client) doBytesSubpath(ctx context.Context, method, path string, params map[string]string, subpathKey string) ([]byte, error) {
	return c.sendBytes(ctx, requestSpec{
		method:      method,
		path:        path,
		query:       params,
		subpathKeys: map[string]bool{subpathKey: true},
		accept:      "*/*",
		withAuth:    true,
	})
}

// doStreamBody sends an authenticated HTTP request and returns the open response body stream for caller-managed reading.
func (c *Client) doStreamBody(ctx context.Context, method, path string, query map[string]string) (io.ReadCloser, error) {
	req, err := c.newRequest(ctx, requestSpec{
		method:   method,
		path:     path,
		query:    query,
		accept:   "*/*",
		withAuth: true,
	})
	if err != nil {
		return nil, err
	}

	resp, err := c.streamHTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		return nil, parseHTTPError(resp.Body, resp.StatusCode)
	}
	return resp.Body, nil
}

// doRaw executes an authenticated HTTP request and returns the raw *http.Response.
func (c *Client) doRaw(ctx context.Context, method, path string, query map[string]string) (*http.Response, error) {
	req, err := c.newRequest(ctx, requestSpec{
		method:   method,
		path:     path,
		query:    query,
		withAuth: true,
	})
	if err != nil {
		return nil, err
	}
	return c.http.Do(req)
}

// doMultipart sends an authenticated multipart/form-data request from an io.Reader body.
func (c *Client) doMultipart(ctx context.Context, method, path string, body io.Reader, contentType string, result any) error {
	return c.sendJSON(ctx, requestSpec{
		method:      method,
		path:        path,
		rawBody:     body,
		contentType: contentType,
		withAuth:    true,
	}, result)
}

// doMultipartUpload streams a file and optional form fields via io.Pipe without buffering the entire file in memory.
func (c *Client) doMultipartUpload(
	ctx context.Context,
	method, path string,
	query map[string]string,
	fileField, filename string,
	file io.Reader,
	extraFields map[string]string,
	result any,
) error {
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	contentType := mw.FormDataContentType()

	go func() {
		for k, v := range extraFields {
			if err := mw.WriteField(k, v); err != nil {
				_ = pw.CloseWithError(fmt.Errorf("write form field %q: %w", k, err))
				return
			}
		}
		fw, err := mw.CreateFormFile(fileField, filename)
		if err != nil {
			_ = pw.CloseWithError(fmt.Errorf("create form file: %w", err))
			return
		}
		if _, err := io.Copy(fw, file); err != nil {
			_ = pw.CloseWithError(fmt.Errorf("copy file data: %w", err))
			return
		}
		if err := mw.Close(); err != nil {
			_ = pw.CloseWithError(fmt.Errorf("close multipart writer: %w", err))
			return
		}
		_ = pw.Close()
	}()

	err := c.sendJSON(ctx, requestSpec{
		method:      method,
		path:        path,
		query:       query,
		rawBody:     pr,
		contentType: contentType,
		withAuth:    true,
	}, result)
	if err != nil {
		_ = pr.CloseWithError(err)
		return err
	}
	return nil
}

func (c *Client) sendJSON(ctx context.Context, spec requestSpec, result any) error {
	respBody, err := c.sendBytes(ctx, spec)
	if err != nil {
		return err
	}
	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("decode response body: %w", err)
		}
	}
	return nil
}

func (c *Client) sendBytes(ctx context.Context, spec requestSpec) ([]byte, error) {
	req, err := c.newRequest(ctx, spec)
	if err != nil {
		return nil, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseHTTPError(resp.Body, resp.StatusCode)
	}

	respBody, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}
	return respBody, nil
}

func (c *Client) newRequest(ctx context.Context, spec requestSpec) (*http.Request, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	u, err := c.buildCheckedURL(spec.path, spec.query, spec.subpathKeys)
	if err != nil {
		return nil, err
	}

	bodyReader := spec.rawBody
	contentType := spec.contentType
	if bodyReader == nil && spec.body != nil {
		data, err := json.Marshal(spec.body)
		if err != nil {
			return nil, fmt.Errorf("encode request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
		if contentType == "" {
			contentType = "application/json"
		}
	}

	req, err := http.NewRequestWithContext(ctx, spec.method, u, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	if spec.withAuth && c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	accept := spec.accept
	if accept == "" {
		accept = "application/json"
	}
	req.Header.Set("Accept", accept)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return req, nil
}

// buildURL combines the base URL and path, safely escaping single-segment placeholders
// like "{id}" with values from query and appending the remaining params as a query string.
func (c *Client) buildURL(path string, query map[string]string) string {
	u, err := c.buildCheckedURL(path, query, nil)
	if err != nil {
		// Fallback only if called directly on invalid segments outside request pipeline.
		return ""
	}
	return u
}

func (c *Client) buildCheckedURL(path string, query map[string]string, subpathKeys map[string]bool) (string, error) {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		parsed, err := url.Parse(path)
		if err != nil {
			return "", fmt.Errorf("invalid URL %q: %w", path, err)
		}
		if len(query) > 0 {
			q := parsed.Query()
			for k, v := range query {
				q.Set(k, v)
			}
			parsed.RawQuery = q.Encode()
		}
		return parsed.String(), nil
	}

	consumed := make(map[string]bool, len(query))
	var decodedBuf strings.Builder
	var escapedBuf strings.Builder

	last := 0
	matches := placeholderRe.FindAllStringSubmatchIndex(path, -1)
	for _, idx := range matches {
		literal := path[last:idx[0]]
		decodedBuf.WriteString(literal)
		escapedBuf.WriteString(literal)
		last = idx[1]

		key := path[idx[2]:idx[3]]
		val, ok := query[key]
		if !ok {
			rawPlaceholder := path[idx[0]:idx[1]]
			decodedBuf.WriteString(rawPlaceholder)
			escapedBuf.WriteString(rawPlaceholder)
			continue
		}
		consumed[key] = true

		if subpathKeys != nil && subpathKeys[key] {
			decSegs, escSegs, err := sanitizeSubpath(val)
			if err != nil {
				return "", err
			}
			decodedBuf.WriteString(decSegs)
			escapedBuf.WriteString(escSegs)
			continue
		}

		if err := validateSingleSegment(key, val); err != nil {
			return "", err
		}
		decodedBuf.WriteString(val)
		escapedBuf.WriteString(url.PathEscape(val))
	}
	tail := path[last:]
	decodedBuf.WriteString(tail)
	escapedBuf.WriteString(tail)

	baseDecoded := strings.TrimSuffix(c.base.Path, "/")
	baseEscaped := strings.TrimSuffix(c.base.EscapedPath(), "/")
	relDecoded := strings.TrimPrefix(decodedBuf.String(), "/")
	relEscaped := strings.TrimPrefix(escapedBuf.String(), "/")

	u := *c.base
	u.Path = baseDecoded + "/" + relDecoded
	u.RawPath = baseEscaped + "/" + relEscaped

	q := u.Query()
	for k, v := range query {
		if !consumed[k] {
			q.Set(k, v)
		}
	}
	if len(q) > 0 {
		u.RawQuery = q.Encode()
	}

	return u.String(), nil
}

func validateSingleSegment(key, val string) error {
	if val == "" {
		return fmt.Errorf("%w: empty value for {%s}", ErrPathTraversal, key)
	}
	if val == "." || val == ".." {
		return fmt.Errorf("%w: %q", ErrPathTraversal, val)
	}
	// Reject traversal segments embedded with slashes or backslashes.
	for _, part := range strings.FieldsFunc(val, func(r rune) bool { return r == '/' || r == '\\' }) {
		if part == "." || part == ".." {
			return fmt.Errorf("%w: %q", ErrPathTraversal, val)
		}
	}
	return nil
}

func sanitizeSubpath(val string) (string, string, error) {
	trimmed := strings.TrimPrefix(val, "/")
	if trimmed == "" {
		return "", "", nil
	}
	rawParts := strings.Split(trimmed, "/")
	decParts := make([]string, 0, len(rawParts))
	escParts := make([]string, 0, len(rawParts))
	for _, p := range rawParts {
		if p == "." || p == ".." || strings.Contains(p, `\`) {
			return "", "", fmt.Errorf("%w: %q", ErrPathTraversal, val)
		}
		decParts = append(decParts, p)
		escParts = append(escParts, url.PathEscape(p))
	}
	return strings.Join(decParts, "/"), strings.Join(escParts, "/"), nil
}

func readBounded(r io.Reader, limit int64) ([]byte, error) {
	if limit <= 0 {
		limit = DefaultMaxResponseBytes
	}
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("openwebui: response body exceeds maximum size of %d bytes", limit)
	}
	return data, nil
}

func parseHTTPError(r io.Reader, statusCode int) error {
	respBody, _ := io.ReadAll(io.LimitReader(r, maxErrorBodyBytes))
	return &HTTPError{
		StatusCode: statusCode,
		Body:       respBody,
		Message:    string(respBody),
	}
}
