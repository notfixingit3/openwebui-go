package client

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// GetOpenAIConfig returns the current OpenAI configuration.
func (c *Client) GetOpenAIConfig(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/openai/config", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateOpenAIConfig updates the OpenAI configuration.
func (c *Client) UpdateOpenAIConfig(ctx context.Context, form gen.OpenWebuiRoutersOpenaiOpenAIConfigForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/openai/config/update", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateOpenAISpeech sends a text-to-speech request to the OpenAI proxy.
func (c *Client) GenerateOpenAISpeech(ctx context.Context, body json.RawMessage) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/openai/audio/speech", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListOpenAIModels returns the list of available OpenAI-compatible models.
// The optional urlIdx parameter specifies which configured base URL to query.
func (c *Client) ListOpenAIModels(ctx context.Context, urlIdx ...string) (map[string]any, error) {
	q := map[string]string{}
	if len(urlIdx) > 0 && urlIdx[0] != "" {
		q["url_idx"] = urlIdx[0]
	}
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/openai/models", q, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListOpenAIModelsByURL returns the list of models from a specific OpenAI URL index.
func (c *Client) ListOpenAIModelsByURL(ctx context.Context, urlIdx string) (map[string]any, error) {
	path := c.buildURL("/openai/models/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// VerifyOpenAIConnection verifies the OpenAI connection using the provided credentials.
func (c *Client) VerifyOpenAIConnection(ctx context.Context, form gen.OpenWebuiRoutersOpenaiConnectionVerificationForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/openai/verify", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateChatCompletion sends a chat completion request to the OpenAI proxy.
// The optional bypassSystemPrompt query parameter controls system prompt bypass behavior.
func (c *Client) CreateChatCompletion(ctx context.Context, body json.RawMessage, bypassSystemPrompt ...string) (map[string]any, error) {
	q := map[string]string{}
	if len(bypassSystemPrompt) > 0 && bypassSystemPrompt[0] != "" {
		q["bypass_system_prompt"] = bypassSystemPrompt[0]
	}
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/openai/chat/completions", q, body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateOpenAIResponses sends a responses request to the OpenAI proxy.
func (c *Client) GenerateOpenAIResponses(ctx context.Context, form gen.OpenWebuiRoutersOpenaiResponsesForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/openai/responses", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// OpenAIProxy sends a generic request to the OpenAI proxy at the given sub-path.
// Supported methods: GET, PUT, POST, DELETE.
func (c *Client) OpenAIProxy(ctx context.Context, method, path string, body json.RawMessage) (map[string]any, error) {
	proxyPath := c.buildURL("/openai/{path}", map[string]string{"path": path})
	var result map[string]any
	if err := c.do(ctx, method, proxyPath, body, &result); err != nil {
		return nil, err
	}
	return result, nil
}
