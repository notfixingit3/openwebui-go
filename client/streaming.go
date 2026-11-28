package client

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// StreamEvent represents a single event from a streaming SSE or NDJSON response.
type StreamEvent struct {
	Data []byte // Raw JSON bytes for this event payload
	Type string // Value of the SSE "event:" header or JSON "type" / "object" field, if present
}

// StreamResponse executes an HTTP request and streams each SSE ("data: ...") or NDJSON line as a StreamEvent.
// The events channel is always closed before errCh, so callers can safely range over events and then check <-errCh.
func (c *Client) StreamResponse(ctx context.Context, req *http.Request) (<-chan StreamEvent, <-chan error) {
	if ctx == nil {
		ctx = context.Background()
	}

	ch := make(chan StreamEvent)
	errCh := make(chan error, 1)

	go func() {
		// LIFO order ensures ch is closed first, then errCh.
		defer close(errCh)
		defer close(ch)

		if err := ctx.Err(); err != nil {
			errCh <- err
			return
		}

		reqWithCtx := req.WithContext(ctx)
		hc := c.streamHTTP
		if hc == nil {
			hc = c.http
		}

		resp, err := hc.Do(reqWithCtx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			errCh <- fmt.Errorf("stream request: %w", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			errCh <- parseHTTPError(resp.Body, resp.StatusCode)
			return
		}

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)

		var pendingSSEEvent string
		for scanner.Scan() {
			line := bytes.TrimRight(scanner.Bytes(), "\r")
			if len(line) == 0 {
				pendingSSEEvent = ""
				continue
			}

			// Ignore SSE comments / keep-alives (": ping").
			if line[0] == ':' {
				continue
			}

			// Track SSE named event header ("event: ...").
			if after, ok := bytes.CutPrefix(line, []byte("event:")); ok {
				pendingSSEEvent = strings.TrimSpace(string(after))
				continue
			}

			// Ignore SSE id/retry metadata lines.
			if bytes.HasPrefix(line, []byte("id:")) || bytes.HasPrefix(line, []byte("retry:")) {
				continue
			}

			payload := line
			if after, ok := bytes.CutPrefix(line, []byte("data:")); ok {
				payload = bytes.TrimPrefix(after, []byte(" "))
				if bytes.Equal(bytes.TrimSpace(payload), []byte("[DONE]")) {
					return
				}
				if len(payload) == 0 {
					continue
				}
			}

			data := make([]byte, len(payload))
			copy(data, payload)

			evtType := extractType(data)
			if evtType == "" && pendingSSEEvent != "" {
				evtType = pendingSSEEvent
			}
			evt := StreamEvent{Data: data, Type: evtType}

			select {
			case ch <- evt:
			case <-ctx.Done():
				return
			}
		}

		if err := scanner.Err(); err != nil && ctx.Err() == nil {
			errCh <- fmt.Errorf("stream read: %w", err)
		}
	}()

	return ch, errCh
}

// StreamOllamaGenerate streams NDJSON from POST /ollama/api/generate.
func (c *Client) StreamOllamaGenerate(ctx context.Context, body any) (<-chan StreamEvent, <-chan error) {
	return c.streamEndpoint(ctx, http.MethodPost, "/ollama/api/generate", body)
}

// StreamOllamaChat streams NDJSON from POST /ollama/api/chat.
func (c *Client) StreamOllamaChat(ctx context.Context, body any) (<-chan StreamEvent, <-chan error) {
	return c.streamEndpoint(ctx, http.MethodPost, "/ollama/api/chat", body)
}

// StreamChatCompletion streams SSE/NDJSON from POST /api/v1/chat/completions.
func (c *Client) StreamChatCompletion(ctx context.Context, body any) (<-chan StreamEvent, <-chan error) {
	return c.streamEndpoint(ctx, http.MethodPost, "/api/v1/chat/completions", body)
}

// StreamLegacyChatCompletion streams SSE/NDJSON from POST /api/chat/completions.
func (c *Client) StreamLegacyChatCompletion(ctx context.Context, body any) (<-chan StreamEvent, <-chan error) {
	return c.streamEndpoint(ctx, http.MethodPost, "/api/chat/completions", body)
}

// StreamOpenAIChatCompletion streams SSE/NDJSON from POST /openai/chat/completions.
func (c *Client) StreamOpenAIChatCompletion(ctx context.Context, body any) (<-chan StreamEvent, <-chan error) {
	return c.streamEndpoint(ctx, http.MethodPost, "/openai/chat/completions", body)
}

func (c *Client) streamEndpoint(ctx context.Context, method, path string, body any) (<-chan StreamEvent, <-chan error) {
	req, err := c.newRequest(ctx, requestSpec{
		method:   method,
		path:     path,
		body:     body,
		accept:   "text/event-stream, application/x-ndjson, application/json",
		withAuth: true,
	})
	if err != nil {
		return closedChannels(err)
	}
	return c.StreamResponse(ctx, req)
}

func extractType(data []byte) string {
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return ""
	}
	if t, ok := m["type"].(string); ok {
		return t
	}
	if t, ok := m["object"].(string); ok {
		return t
	}
	return ""
}

func closedChannels(err error) (<-chan StreamEvent, <-chan error) {
	ch := make(chan StreamEvent)
	close(ch)
	errCh := make(chan error, 1)
	errCh <- err
	close(errCh)
	return ch, errCh
}
