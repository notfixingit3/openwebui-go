package client

import (
	"context"
	"net/http"
	"strconv"
)

// ListPromptsOptions holds optional query params for ListPromptDetails.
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

// SearchPromptsOptions is an alias for ListPromptsOptions retained for compatibility.
type SearchPromptsOptions = ListPromptsOptions

// ListPrompts returns all prompts for the current user.
func (c *Client) ListPrompts(ctx context.Context) ([]PromptModel, error) {
	var result []PromptModel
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
func (c *Client) ListPromptDetails(ctx context.Context, opts ListPromptsOptions) (*PromptAccessListResponse, error) {
	var result PromptAccessListResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/prompts/list", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreatePrompt creates a new prompt.
func (c *Client) CreatePrompt(ctx context.Context, form *PromptForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/prompts/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetPromptByCommand returns a prompt by its command.
func (c *Client) GetPromptByCommand(ctx context.Context, command string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/prompts/command/{command}", map[string]string{"command": command}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetPrompt returns a prompt by ID.
func (c *Client) GetPrompt(ctx context.Context, promptID string) (*PromptAccessResponse, error) {
	var result PromptAccessResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/prompts/id/{prompt_id}", map[string]string{"prompt_id": promptID}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdatePrompt updates a prompt by ID.
func (c *Client) UpdatePrompt(ctx context.Context, promptID string, form *PromptForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/prompts/id/{prompt_id}/update", map[string]string{"prompt_id": promptID}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdatePromptMeta updates the metadata (name, command, tags) for a prompt.
func (c *Client) UpdatePromptMeta(ctx context.Context, promptID string, form *PromptMetadataForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/prompts/id/{prompt_id}/update/meta", map[string]string{"prompt_id": promptID}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdatePromptVersion updates the version of a prompt.
func (c *Client) UpdatePromptVersion(ctx context.Context, promptID string, form *PromptVersionUpdateForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/prompts/id/{prompt_id}/update/version", map[string]string{"prompt_id": promptID}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdatePromptAccess updates the access grants for a prompt.
func (c *Client) UpdatePromptAccess(ctx context.Context, promptID string, form *PromptAccessGrantsForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/prompts/id/{prompt_id}/access/update", map[string]string{"prompt_id": promptID}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// TogglePrompt toggles a prompt's active state.
func (c *Client) TogglePrompt(ctx context.Context, promptID string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/prompts/id/{prompt_id}/toggle", map[string]string{"prompt_id": promptID}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeletePrompt deletes a prompt by ID.
func (c *Client) DeletePrompt(ctx context.Context, promptID string) (bool, error) {
	var result bool
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/prompts/id/{prompt_id}/delete", map[string]string{"prompt_id": promptID}, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// GetPromptHistory returns the version history for a prompt.
func (c *Client) GetPromptHistory(ctx context.Context, promptID string, page ...int) ([]PromptHistoryResponse, error) {
	q := map[string]string{"prompt_id": promptID}
	if len(page) > 0 && page[0] > 0 {
		q["page"] = strconv.Itoa(page[0])
	}
	var result []PromptHistoryResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/prompts/id/{prompt_id}/history", q, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetPromptHistoryEntry returns a specific history entry for a prompt.
func (c *Client) GetPromptHistoryEntry(ctx context.Context, promptID, historyID string) (*PromptHistoryModel, error) {
	var result PromptHistoryModel
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/prompts/id/{prompt_id}/history/{history_id}", map[string]string{
		"prompt_id":  promptID,
		"history_id": historyID,
	}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeletePromptHistoryEntry deletes a specific history entry for a prompt.
func (c *Client) DeletePromptHistoryEntry(ctx context.Context, promptID, historyID string) (bool, error) {
	var result bool
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/prompts/id/{prompt_id}/history/{history_id}", map[string]string{
		"prompt_id":  promptID,
		"history_id": historyID,
	}, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// GetPromptHistoryDiff returns the diff between two prompt history entries.
func (c *Client) GetPromptHistoryDiff(ctx context.Context, promptID, fromID, toID string) (map[string]any, error) {
	q := map[string]string{
		"prompt_id": promptID,
		"from_id":   fromID,
		"to_id":     toID,
	}
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/prompts/id/{prompt_id}/history/diff", q, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
