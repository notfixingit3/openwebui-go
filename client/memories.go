package client

import (
	"context"
	"net/http"
)

// GetMemories returns all memories for the current user.
func (c *Client) GetMemories(ctx context.Context) ([]MemoryModel, error) {
	var result []MemoryModel
	if err := c.do(ctx, http.MethodGet, "/api/v1/memories/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// AddMemory adds a new memory.
func (c *Client) AddMemory(ctx context.Context, form *AddMemoryForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/memories/add", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// QueryMemory queries memories by content.
func (c *Client) QueryMemory(ctx context.Context, form *QueryMemoryForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/memories/query", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ResetMemories resets all memories from the vector database.
func (c *Client) ResetMemories(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/memories/reset", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteUserMemories deletes all memories for the current user.
func (c *Client) DeleteUserMemories(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodDelete, "/api/v1/memories/delete/user", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateMemory updates a memory by ID.
func (c *Client) UpdateMemory(ctx context.Context, memoryID string, form *MemoryUpdateModel) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/memories/{memory_id}/update", map[string]string{"memory_id": memoryID}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteMemory deletes a memory by ID.
func (c *Client) DeleteMemory(ctx context.Context, memoryID string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/memories/{memory_id}", map[string]string{"memory_id": memoryID}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
