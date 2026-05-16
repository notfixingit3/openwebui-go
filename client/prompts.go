package client

import (
	"context"
	"net/http"
	"strconv"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// ListPromptsOptions holds optional query params for ListPrompts.
type ListPromptsOptions struct {
	Query      string
	ViewOption string
	Tag        string
	OrderBy    string
	Direction  string
	Page       int
}

func (o ListPromptsOptions) query() map[string]string {
	q := map[string]string{}
	if o.Query != "" {
		q["query"] = o.Query
	}
	if o.ViewOption != "" {
		q["view_option"] = o.ViewOption
	}
	if o.Tag != "" {
		q["tag"] = o.Tag
	}
	if o.OrderBy != "" {
		q["order_by"] = o.OrderBy
	}
	if o.Direction != "" {
		q["direction"] = o.Direction
	}
	if o.Page > 0 {
		q["page"] = strconv.Itoa(o.Page)
	}
	return q
}

// SearchPromptsOptions holds optional query params for SearchPrompts.
type SearchPromptsOptions struct {
	Query      string
	ViewOption string
	Tag        string
	OrderBy    string
	Direction  string
	Page       int
}

func (o SearchPromptsOptions) query() map[string]string {
	q := map[string]string{}
	if o.Query != "" {
		q["query"] = o.Query
	}
	if o.ViewOption != "" {
		q["view_option"] = o.ViewOption
	}
	if o.Tag != "" {
		q["tag"] = o.Tag
	}
	if o.OrderBy != "" {
		q["order_by"] = o.OrderBy
	}
	if o.Direction != "" {
		q["direction"] = o.Direction
	}
	if o.Page > 0 {
		q["page"] = strconv.Itoa(o.Page)
	}
	return q
}

// ListPrompts returns all prompts for the current user.
func (c *Client) ListPrompts(ctx context.Context) ([]gen.PromptModel, error) {
	var result []gen.PromptModel
	if err := c.do(ctx, http.MethodGet, "/api/v1/prompts/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListPromptTags returns all prompt tags.
func (c *Client) ListPromptTags(ctx context.Context) ([]string, error) {
	var result []string
	if err := c.do(ctx, http.MethodGet, "/api/v1/prompts/tags", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListPromptDetails returns all prompts with access details and pagination.
func (c *Client) ListPromptDetails(ctx context.Context, opts ListPromptsOptions) (*gen.PromptAccessListResponse, error) {
	var result gen.PromptAccessListResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/prompts/list", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreatePrompt creates a new prompt.
func (c *Client) CreatePrompt(ctx context.Context, form *gen.PromptForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/prompts/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetPromptByCommand returns a prompt by its command.
func (c *Client) GetPromptByCommand(ctx context.Context, command string) (map[string]any, error) {
	path := c.buildURL("/api/v1/prompts/command/{command}", map[string]string{"command": command})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetPrompt returns a prompt by ID.
func (c *Client) GetPrompt(ctx context.Context, promptID string) (*gen.PromptAccessResponse, error) {
	path := c.buildURL("/api/v1/prompts/id/{prompt_id}", map[string]string{"prompt_id": promptID})
	var result gen.PromptAccessResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdatePrompt updates a prompt by ID.
func (c *Client) UpdatePrompt(ctx context.Context, promptID string, form *gen.PromptForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/prompts/id/{prompt_id}/update", map[string]string{"prompt_id": promptID})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdatePromptMeta updates the metadata (name, command, tags) for a prompt.
func (c *Client) UpdatePromptMeta(ctx context.Context, promptID string, form *gen.PromptMetadataForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/prompts/id/{prompt_id}/update/meta", map[string]string{"prompt_id": promptID})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdatePromptVersion updates the version of a prompt.
func (c *Client) UpdatePromptVersion(ctx context.Context, promptID string, form *gen.PromptVersionUpdateForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/prompts/id/{prompt_id}/update/version", map[string]string{"prompt_id": promptID})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdatePromptAccess updates the access grants for a prompt.
func (c *Client) UpdatePromptAccess(ctx context.Context, promptID string, form *gen.PromptAccessGrantsForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/prompts/id/{prompt_id}/access/update", map[string]string{"prompt_id": promptID})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// TogglePrompt toggles a prompt's active state.
func (c *Client) TogglePrompt(ctx context.Context, promptID string) (map[string]any, error) {
	path := c.buildURL("/api/v1/prompts/id/{prompt_id}/toggle", map[string]string{"prompt_id": promptID})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeletePrompt deletes a prompt by ID.
func (c *Client) DeletePrompt(ctx context.Context, promptID string) (bool, error) {
	path := c.buildURL("/api/v1/prompts/id/{prompt_id}/delete", map[string]string{"prompt_id": promptID})
	var result bool
	if err := c.do(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// GetPromptHistory returns the version history for a prompt.
func (c *Client) GetPromptHistory(ctx context.Context, promptID string) ([]gen.PromptHistoryResponse, error) {
	path := c.buildURL("/api/v1/prompts/id/{prompt_id}/history", map[string]string{"prompt_id": promptID})
	var result []gen.PromptHistoryResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetPromptHistoryEntry returns a specific history entry for a prompt.
func (c *Client) GetPromptHistoryEntry(ctx context.Context, promptID, historyID string) (*gen.PromptHistoryModel, error) {
	path := c.buildURL("/api/v1/prompts/id/{prompt_id}/history/{history_id}", map[string]string{
		"prompt_id":  promptID,
		"history_id": historyID,
	})
	var result gen.PromptHistoryModel
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeletePromptHistoryEntry deletes a specific history entry for a prompt.
func (c *Client) DeletePromptHistoryEntry(ctx context.Context, promptID, historyID string) (bool, error) {
	path := c.buildURL("/api/v1/prompts/id/{prompt_id}/history/{history_id}", map[string]string{
		"prompt_id":  promptID,
		"history_id": historyID,
	})
	var result bool
	if err := c.do(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// GetPromptHistoryDiff returns the diff between history entries.
func (c *Client) GetPromptHistoryDiff(ctx context.Context, promptID string) (map[string]any, error) {
	path := c.buildURL("/api/v1/prompts/id/{prompt_id}/history/diff", map[string]string{"prompt_id": promptID})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
