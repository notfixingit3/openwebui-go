package client

import (
	"context"
	"net/http"
	"strconv"
)

// ModelResponse represents a model record returned by the Open WebUI models API.
type ModelResponse struct {
	Id           string             `json:"id"`
	UserId       string             `json:"user_id"`
	BaseModelId  *string            `json:"base_model_id,omitempty"`
	Name         string             `json:"name"`
	Params       ModelParams        `json:"params"`
	Meta         ModelMeta          `json:"meta"`
	AccessGrants []AccessGrantModel `json:"access_grants,omitempty"`
	IsActive     bool               `json:"is_active"`
	UpdatedAt    int64              `json:"updated_at"`
	CreatedAt    int64              `json:"created_at"`
}

// ModelAccessResponse extends ModelResponse with user and write-access metadata.
type ModelAccessResponse struct {
	ModelResponse
	User        *OpenWebuiModelsUsersUserResponse `json:"user,omitempty"`
	WriteAccess *bool                             `json:"write_access,omitempty"`
}

// ModelAccessListResponse represents a paginated list of models with access details.
type ModelAccessListResponse struct {
	Items []ModelAccessResponse `json:"items"`
	Total int                   `json:"total"`
}

// SyncModelsForm holds the request payload for syncing models.
type SyncModelsForm struct {
	Models []ModelResponse `json:"models,omitempty"`
}

// ListModelsOptions holds optional query parameters for ListModels.
type ListModelsOptions struct {
	Query      string
	ViewOption string
	Tag        string
	OrderBy    string
	Direction  string
	Page       int
}

// ListModels returns a paginated list of custom/workspace models.
func (c *Client) ListModels(ctx context.Context, opts ListModelsOptions) (*ModelAccessListResponse, error) {
	q := map[string]string{}
	if opts.Query != "" {
		q["query"] = opts.Query
	}
	if opts.ViewOption != "" {
		q["view_option"] = opts.ViewOption
	}
	if opts.Tag != "" {
		q["tag"] = opts.Tag
	}
	if opts.OrderBy != "" {
		q["order_by"] = opts.OrderBy
	}
	if opts.Direction != "" {
		q["direction"] = opts.Direction
	}
	if opts.Page > 0 {
		q["page"] = strconv.Itoa(opts.Page)
	}

	var result ModelAccessListResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/models/list", q, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListBaseModels returns all base models in /api/v1/models/base.
func (c *Client) ListBaseModels(ctx context.Context) ([]ModelResponse, error) {
	var result []ModelResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/models/base", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListModelTags returns all unique model tags.
func (c *Client) ListModelTags(ctx context.Context) ([]string, error) {
	var result []string
	if err := c.do(ctx, http.MethodGet, "/api/v1/models/tags", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateModel registers a new workspace model.
func (c *Client) CreateModel(ctx context.Context, body ModelForm) (*ModelResponse, error) {
	var result ModelResponse
	if err := c.do(ctx, http.MethodPost, "/api/v1/models/create", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ExportModels exports all workspace models.
func (c *Client) ExportModels(ctx context.Context) ([]ModelResponse, error) {
	var result []ModelResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/models/export", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ImportModels imports workspace models.
func (c *Client) ImportModels(ctx context.Context, body ModelsImportForm) (bool, error) {
	var result bool
	if err := c.do(ctx, http.MethodPost, "/api/v1/models/import", body, &result); err != nil {
		return false, err
	}
	return result, nil
}

// SyncModels synchronizes workspace models.
func (c *Client) SyncModels(ctx context.Context, body SyncModelsForm) ([]ModelResponse, error) {
	var result []ModelResponse
	if err := c.do(ctx, http.MethodPost, "/api/v1/models/sync", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetModelByID retrieves a workspace model by ID.
func (c *Client) GetModelByID(ctx context.Context, id string) (*ModelAccessResponse, error) {
	q := map[string]string{"id": id}
	var result ModelAccessResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/models/model", q, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetModelProfileImage returns the raw image bytes for a model's profile image.
func (c *Client) GetModelProfileImage(ctx context.Context, id string) ([]byte, error) {
	return c.doBytes(ctx, http.MethodGet, "/api/v1/models/model/profile/image", map[string]string{"id": id}, nil)
}

// ToggleModelByID toggles active state for a workspace model by ID.
func (c *Client) ToggleModelByID(ctx context.Context, id string) (*ModelResponse, error) {
	q := map[string]string{"id": id}
	var result ModelResponse
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/models/model/toggle", q, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateModelByID updates a workspace model.
func (c *Client) UpdateModelByID(ctx context.Context, body ModelForm) (*ModelResponse, error) {
	var result ModelResponse
	if err := c.do(ctx, http.MethodPost, "/api/v1/models/model/update", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateModelAccessByID updates access grants for a workspace model.
func (c *Client) UpdateModelAccessByID(ctx context.Context, body ModelAccessGrantsForm) (*ModelResponse, error) {
	var result ModelResponse
	if err := c.do(ctx, http.MethodPost, "/api/v1/models/model/access/update", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteModelByID deletes a workspace model by ID.
func (c *Client) DeleteModelByID(ctx context.Context, body ModelIdForm) (bool, error) {
	var result bool
	if err := c.do(ctx, http.MethodPost, "/api/v1/models/model/delete", body, &result); err != nil {
		return false, err
	}
	return result, nil
}

// DeleteAllModels deletes all workspace models.
func (c *Client) DeleteAllModels(ctx context.Context) (bool, error) {
	var result bool
	if err := c.do(ctx, http.MethodDelete, "/api/v1/models/delete/all", nil, &result); err != nil {
		return false, err
	}
	return result, nil
}
