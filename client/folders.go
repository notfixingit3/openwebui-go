package client

import (
	"context"
	"net/http"
)

// GetFolders returns all folders.
func (c *Client) GetFolders(ctx context.Context) ([]FolderNameIdResponse, error) {
	var result []FolderNameIdResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/folders/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateFolder creates a new folder.
func (c *Client) CreateFolder(ctx context.Context, form *FolderForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/folders/", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetFolder returns a folder by ID.
func (c *Client) GetFolder(ctx context.Context, id string) (*FolderModel, error) {
	var result FolderModel
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/folders/{id}", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteFolder deletes a folder by ID.
func (c *Client) DeleteFolder(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/folders/{id}", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateFolder updates a folder by ID.
func (c *Client) UpdateFolder(ctx context.Context, id string, form *FolderUpdateForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/folders/{id}/update", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateFolderParent updates the parent of a folder.
func (c *Client) UpdateFolderParent(ctx context.Context, id string, form *FolderParentIdForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/folders/{id}/update/parent", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateFolderExpanded updates the expanded state of a folder.
func (c *Client) UpdateFolderExpanded(ctx context.Context, id string, form *FolderIsExpandedForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/folders/{id}/update/expanded", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}
