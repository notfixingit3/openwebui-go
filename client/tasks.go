package client

import (
	"context"
	"net/http"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// SendActiveChats sends active chat IDs for task processing.
func (c *Client) SendActiveChats(ctx context.Context, form *gen.ActiveChatsForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/tasks/active/chats", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetTaskConfig returns the task configuration.
func (c *Client) GetTaskConfig(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/tasks/config", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateTaskConfig updates the task configuration.
func (c *Client) UpdateTaskConfig(ctx context.Context, form *gen.TaskConfigForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/tasks/config/update", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateTitle generates a title completion for the given chat context.
func (c *Client) GenerateTitle(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/tasks/title/completions", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateFollowUp generates follow-up questions for the given chat context.
func (c *Client) GenerateFollowUp(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/tasks/follow_up/completions", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateTags generates tags for the given chat context.
func (c *Client) GenerateTags(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/tasks/tags/completions", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateImagePrompt generates an image prompt for the given chat context.
func (c *Client) GenerateImagePrompt(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/tasks/image_prompt/completions", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateQuery generates a retrieval query for the given chat context.
func (c *Client) GenerateQuery(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/tasks/queries/completions", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateAutoCompletion generates an auto-completion for the given chat context.
func (c *Client) GenerateAutoCompletion(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/tasks/auto/completions", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateEmoji generates an emoji for the given chat context.
func (c *Client) GenerateEmoji(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/tasks/emoji/completions", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateMOA generates a Mixture-of-Agents completion for the given chat context.
func (c *Client) GenerateMOA(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/tasks/moa/completions", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}
