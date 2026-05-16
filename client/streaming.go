package client

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// StreamEvent represents a single line from a streaming NDJSON response.
type StreamEvent struct {
	Data []byte // Raw JSON bytes for this line
	Type string // Value of the "type" or "object" field from the JSON, if present
}

// StreamResponse executes an HTTP request and streams each NDJSON line as a StreamEvent.
// Both channels are closed when streaming completes, the context is cancelled, or an error occurs.
func (c *Client) StreamResponse(ctx context.Context, req *http.Request) (<-chan StreamEvent, <-chan error) {
	if ctx == nil {
		ctx = context.Background()
	}

	ch := make(chan StreamEvent)
	errCh := make(chan error, 1)

	go func() {
		defer close(ch)
		defer close(errCh)

		if err := ctx.Err(); err != nil {
			errCh <- err
			return
		}

		resp, err := c.http.Do(req)
		if err != nil {
			errCh <- fmt.Errorf("stream request: %w", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			body, _ := io.ReadAll(resp.Body)
			errCh <- &HTTPError{
				StatusCode: resp.StatusCode,
				Body:       body,
				Message:    string(body),
			}
			return
		}

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)

		readDone := make(chan struct{})
		go func() {
			select {
			case <-ctx.Done():
				_ = resp.Body.Close()
			case <-readDone:
			}
		}()

		for scanner.Scan() {
			line := scanner.Bytes()
			if len(line) == 0 {
				continue
			}

			data := make([]byte, len(line))
			copy(data, line)

			evt := StreamEvent{Data: data, Type: extractType(data)}

			select {
			case ch <- evt:
			case <-ctx.Done():
				close(readDone)
				return
			}
		}
		close(readDone)

		if err := scanner.Err(); err != nil {
			if ctx.Err() == nil {
				errCh <- fmt.Errorf("stream read: %w", err)
			}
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

// StreamChatCompletion streams NDJSON from POST /api/v1/chat/completions.
func (c *Client) StreamChatCompletion(ctx context.Context, body any) (<-chan StreamEvent, <-chan error) {
	return c.streamEndpoint(ctx, http.MethodPost, "/api/v1/chat/completions", body)
}

func (c *Client) streamEndpoint(ctx context.Context, method, path string, body any) (<-chan StreamEvent, <-chan error) {
	u := c.buildURL(path, nil)

	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return closedChannels(fmt.Errorf("encode request body: %w", err))
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return closedChannels(fmt.Errorf("create request: %w", err))
	}

	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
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
