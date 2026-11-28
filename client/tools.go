package client

import (
	"context"
	"net/http"
)

// ListTools returns all tools for the current user.
func (c *Client) ListTools(ctx context.Context) ([]ToolUserResponse, error) {
	var result []ToolUserResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/tools/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListToolDetails returns all tools with access details.
func (c *Client) ListToolDetails(ctx context.Context) ([]ToolAccessResponse, error) {
	var result []ToolAccessResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/tools/list", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ExportTools exports all tools.
func (c *Client) ExportTools(ctx context.Context) ([]ToolModel, error) {
	var result []ToolModel
	if err := c.do(ctx, http.MethodGet, "/api/v1/tools/export", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateTool creates a new tool plugin.
func (c *Client) CreateTool(ctx context.Context, form *ToolForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/tools/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetTool returns a tool by ID.
func (c *Client) GetTool(ctx context.Context, id string) (*ToolAccessResponse, error) {
	var result ToolAccessResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/tools/id/{id}", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateTool updates a tool by ID.
func (c *Client) UpdateTool(ctx context.Context, id string, form *ToolForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/tools/id/{id}/update", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateToolAccess updates the access grants for a tool.
func (c *Client) UpdateToolAccess(ctx context.Context, id string, form *ToolAccessGrantsForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/tools/id/{id}/access/update", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteTool deletes a tool by ID.
func (c *Client) DeleteTool(ctx context.Context, id string) (bool, error) {
	var result bool
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/tools/id/{id}/delete", map[string]string{"id": id}, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// GetToolValves returns the valves configuration for a tool.
func (c *Client) GetToolValves(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/tools/id/{id}/valves", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetToolValvesSpec returns the valves spec for a tool.
func (c *Client) GetToolValvesSpec(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/tools/id/{id}/valves/spec", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateToolValves updates the valves configuration for a tool.
func (c *Client) UpdateToolValves(ctx context.Context, id string, valves map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/tools/id/{id}/valves/update", map[string]string{"id": id}, valves, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetToolUserValves returns the user valves for a tool.
func (c *Client) GetToolUserValves(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/tools/id/{id}/valves/user", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetToolUserValvesSpec returns the user valves spec for a tool.
func (c *Client) GetToolUserValvesSpec(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/tools/id/{id}/valves/user/spec", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateToolUserValves updates the user valves for a tool.
func (c *Client) UpdateToolUserValves(ctx context.Context, id string, valves map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/tools/id/{id}/valves/user/update", map[string]string{"id": id}, valves, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// LoadToolFromURL loads a tool from a remote URL.
func (c *Client) LoadToolFromURL(ctx context.Context, form *LoadUrlForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/tools/load/url", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}
