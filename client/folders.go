package client

import (
	"context"
	"net/http"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// GetFolders returns all folders.
func (c *Client) GetFolders(ctx context.Context) ([]gen.FolderNameIdResponse, error) {
	var result []gen.FolderNameIdResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/folders/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateFolder creates a new folder.
func (c *Client) CreateFolder(ctx context.Context, form *gen.FolderForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/folders/", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetFolder returns a folder by ID.
func (c *Client) GetFolder(ctx context.Context, id string) (*gen.FolderModel, error) {
	path := c.buildURL("/api/v1/folders/{id}", map[string]string{"id": id})
	var result gen.FolderModel
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteFolder deletes a folder by ID.
func (c *Client) DeleteFolder(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/folders/{id}", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateFolder updates a folder by ID.
func (c *Client) UpdateFolder(ctx context.Context, id string, form *gen.FolderUpdateForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/folders/{id}/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateFolderParent updates the parent of a folder.
func (c *Client) UpdateFolderParent(ctx context.Context, id string, form *gen.FolderParentIdForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/folders/{id}/update/parent", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateFolderExpanded updates the expanded state of a folder.
func (c *Client) UpdateFolderExpanded(ctx context.Context, id string, form *gen.FolderIsExpandedForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/folders/{id}/update/expanded", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}
