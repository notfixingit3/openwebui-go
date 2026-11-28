package client

import (
	"context"
	"net/http"
)

// ListFunctions returns all functions for the current user.
func (c *Client) ListFunctions(ctx context.Context) ([]FunctionResponse, error) {
	var result []FunctionResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/functions/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListFunctionDetails returns all functions with user details.
func (c *Client) ListFunctionDetails(ctx context.Context) ([]FunctionUserResponse, error) {
	var result []FunctionUserResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/functions/list", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ExportFunctions exports all functions.
func (c *Client) ExportFunctions(ctx context.Context) ([]FunctionWithValvesModel, error) {
	var result []FunctionWithValvesModel
	if err := c.do(ctx, http.MethodGet, "/api/v1/functions/export", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateFunction creates a new function plugin.
func (c *Client) CreateFunction(ctx context.Context, form *FunctionForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/functions/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetFunction returns a function by ID.
func (c *Client) GetFunction(ctx context.Context, id string) (*FunctionModel, error) {
	var result FunctionModel
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/functions/id/{id}", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ToggleFunction toggles a function's active state.
func (c *Client) ToggleFunction(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/functions/id/{id}/toggle", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ToggleFunctionGlobal toggles a function's global state.
func (c *Client) ToggleFunctionGlobal(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/functions/id/{id}/toggle/global", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateFunction updates a function by ID.
func (c *Client) UpdateFunction(ctx context.Context, id string, form *FunctionForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/functions/id/{id}/update", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteFunction deletes a function by ID.
func (c *Client) DeleteFunction(ctx context.Context, id string) (bool, error) {
	var result bool
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/functions/id/{id}/delete", map[string]string{"id": id}, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// GetFunctionValves returns the valves configuration for a function.
func (c *Client) GetFunctionValves(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/functions/id/{id}/valves", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetFunctionValvesSpec returns the valves spec for a function.
func (c *Client) GetFunctionValvesSpec(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/functions/id/{id}/valves/spec", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateFunctionValves updates the valves configuration for a function.
func (c *Client) UpdateFunctionValves(ctx context.Context, id string, valves map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/functions/id/{id}/valves/update", map[string]string{"id": id}, valves, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetFunctionUserValves returns the user valves for a function.
func (c *Client) GetFunctionUserValves(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/functions/id/{id}/valves/user", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetFunctionUserValvesSpec returns the user valves spec for a function.
func (c *Client) GetFunctionUserValvesSpec(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/functions/id/{id}/valves/user/spec", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateFunctionUserValves updates the user valves for a function.
func (c *Client) UpdateFunctionUserValves(ctx context.Context, id string, valves map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/functions/id/{id}/valves/user/update", map[string]string{"id": id}, valves, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// LoadFunctionFromURL loads a function from a remote URL.
func (c *Client) LoadFunctionFromURL(ctx context.Context, form *LoadUrlForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/functions/load/url", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SyncFunctions synchronizes function plugins.
func (c *Client) SyncFunctions(ctx context.Context, form *SyncFunctionsForm) ([]FunctionWithValvesModel, error) {
	var result []FunctionWithValvesModel
	if err := c.do(ctx, http.MethodPost, "/api/v1/functions/sync", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}
