package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

type ModelResponse struct {
	Id           string                 `json:"id"`
	UserId       string                 `json:"user_id"`
	BaseModelId  *string                `json:"base_model_id,omitempty"`
	Name         string                 `json:"name"`
	Params       gen.ModelParams        `json:"params"`
	Meta         gen.ModelMeta          `json:"meta"`
	AccessGrants []gen.AccessGrantModel `json:"access_grants,omitempty"`
	IsActive     bool                   `json:"is_active"`
	UpdatedAt    int64                  `json:"updated_at"`
	CreatedAt    int64                  `json:"created_at"`
}

type ModelAccessResponse struct {
	ModelResponse
	User        *gen.OpenWebuiModelsUsersUserResponse `json:"user,omitempty"`
	WriteAccess *bool                                 `json:"write_access,omitempty"`
}

type ModelAccessListResponse struct {
	Items []ModelAccessResponse `json:"items"`
	Total int                   `json:"total"`
}

type SyncModelsForm struct {
	Models []ModelResponse `json:"models,omitempty"`
}

type ListModelsOptions struct {
	Query      string
	ViewOption string
	Tag        string
	OrderBy    string
	Direction  string
	Page       int
}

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

func (c *Client) ListBaseModels(ctx context.Context) ([]ModelResponse, error) {
	var result []ModelResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/models/base", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) ListModelTags(ctx context.Context) ([]string, error) {
	resp, err := c.doRaw(ctx, http.MethodGet, "/api/v1/models/tags", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &HTTPError{StatusCode: resp.StatusCode, Message: fmt.Sprintf("openwebui: HTTP %d", resp.StatusCode)}
	}

	var result []string
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response body: %w", err)
	}
	return result, nil
}

func (c *Client) CreateModel(ctx context.Context, body gen.ModelForm) (*ModelResponse, error) {
	var result ModelResponse
	if err := c.do(ctx, http.MethodPost, "/api/v1/models/create", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) ExportModels(ctx context.Context) ([]ModelResponse, error) {
	var result []ModelResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/models/export", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) ImportModels(ctx context.Context, body gen.ModelsImportForm) (bool, error) {
	var result bool
	if err := c.do(ctx, http.MethodPost, "/api/v1/models/import", body, &result); err != nil {
		return false, err
	}
	return result, nil
}

func (c *Client) SyncModels(ctx context.Context, body SyncModelsForm) ([]ModelResponse, error) {
	var result []ModelResponse
	if err := c.do(ctx, http.MethodPost, "/api/v1/models/sync", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) GetModelByID(ctx context.Context, id string) (*ModelAccessResponse, error) {
	q := map[string]string{"id": id}
	var result ModelAccessResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/models/model", q, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetModelProfileImage(ctx context.Context, id string) ([]byte, error) {
	q := map[string]string{"id": id}
	resp, err := c.doRaw(ctx, http.MethodGet, "/api/v1/models/model/profile/image", q)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &HTTPError{StatusCode: resp.StatusCode, Message: fmt.Sprintf("openwebui: HTTP %d", resp.StatusCode)}
	}

	return io.ReadAll(resp.Body)
}

func (c *Client) ToggleModelByID(ctx context.Context, id string) (*ModelResponse, error) {
	q := map[string]string{"id": id}
	var result ModelResponse
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/models/model/toggle", q, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) UpdateModelByID(ctx context.Context, body gen.ModelForm) (*ModelResponse, error) {
	var result ModelResponse
	if err := c.do(ctx, http.MethodPost, "/api/v1/models/model/update", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) UpdateModelAccessByID(ctx context.Context, body gen.ModelAccessGrantsForm) (*ModelResponse, error) {
	var result ModelResponse
	if err := c.do(ctx, http.MethodPost, "/api/v1/models/model/access/update", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) DeleteModelByID(ctx context.Context, body gen.ModelIdForm) (bool, error) {
	var result bool
	if err := c.do(ctx, http.MethodPost, "/api/v1/models/model/delete", body, &result); err != nil {
		return false, err
	}
	return result, nil
}

func (c *Client) DeleteAllModels(ctx context.Context) (bool, error) {
	var result bool
	if err := c.do(ctx, http.MethodDelete, "/api/v1/models/delete/all", nil, &result); err != nil {
		return false, err
	}
	return result, nil
}
