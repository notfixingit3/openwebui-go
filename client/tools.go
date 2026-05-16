package client

import (
	"context"
	"net/http"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// ListTools returns all tools for the current user.
func (c *Client) ListTools(ctx context.Context) ([]gen.ToolUserResponse, error) {
	var result []gen.ToolUserResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/tools/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListToolDetails returns all tools with access details.
func (c *Client) ListToolDetails(ctx context.Context) ([]gen.ToolAccessResponse, error) {
	var result []gen.ToolAccessResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/tools/list", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ExportTools exports all tools.
func (c *Client) ExportTools(ctx context.Context) ([]gen.ToolModel, error) {
	var result []gen.ToolModel
	if err := c.do(ctx, http.MethodGet, "/api/v1/tools/export", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateTool creates a new tool plugin.
func (c *Client) CreateTool(ctx context.Context, form *gen.ToolForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/tools/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetTool returns a tool by ID.
func (c *Client) GetTool(ctx context.Context, id string) (*gen.ToolAccessResponse, error) {
	path := c.buildURL("/api/v1/tools/id/{id}", map[string]string{"id": id})
	var result gen.ToolAccessResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateTool updates a tool by ID.
func (c *Client) UpdateTool(ctx context.Context, id string, form *gen.ToolForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/tools/id/{id}/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateToolAccess updates the access grants for a tool.
func (c *Client) UpdateToolAccess(ctx context.Context, id string, form *gen.ToolAccessGrantsForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/tools/id/{id}/access/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteTool deletes a tool by ID.
func (c *Client) DeleteTool(ctx context.Context, id string) (bool, error) {
	path := c.buildURL("/api/v1/tools/id/{id}/delete", map[string]string{"id": id})
	var result bool
	if err := c.do(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// GetToolValves returns the valves configuration for a tool.
func (c *Client) GetToolValves(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/tools/id/{id}/valves", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetToolValvesSpec returns the valves spec for a tool.
func (c *Client) GetToolValvesSpec(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/tools/id/{id}/valves/spec", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateToolValves updates the valves configuration for a tool.
func (c *Client) UpdateToolValves(ctx context.Context, id string, valves map[string]any) (map[string]any, error) {
	path := c.buildURL("/api/v1/tools/id/{id}/valves/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, valves, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetToolUserValves returns the user valves for a tool.
func (c *Client) GetToolUserValves(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/tools/id/{id}/valves/user", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetToolUserValvesSpec returns the user valves spec for a tool.
func (c *Client) GetToolUserValvesSpec(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/tools/id/{id}/valves/user/spec", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateToolUserValves updates the user valves for a tool.
func (c *Client) UpdateToolUserValves(ctx context.Context, id string, valves map[string]any) (map[string]any, error) {
	path := c.buildURL("/api/v1/tools/id/{id}/valves/user/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, valves, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// LoadToolFromURL loads a tool from a remote URL.
func (c *Client) LoadToolFromURL(ctx context.Context, form *gen.LoadUrlForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/tools/load/url", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}
