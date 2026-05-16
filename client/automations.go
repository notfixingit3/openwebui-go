package client

import (
	"context"
	"net/http"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// ListAutomations returns all automations.
func (c *Client) ListAutomations(ctx context.Context) ([]gen.AutomationResponse, error) {
	var result []gen.AutomationResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/automations/list", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateAutomation creates a new automation.
func (c *Client) CreateAutomation(ctx context.Context, form *gen.AutomationForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/automations/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAutomation returns an automation by ID.
func (c *Client) GetAutomation(ctx context.Context, id string) (*gen.AutomationResponse, error) {
	path := c.buildURL("/api/v1/automations/{id}", map[string]string{"id": id})
	var result gen.AutomationResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateAutomation updates an automation by ID.
func (c *Client) UpdateAutomation(ctx context.Context, id string, form *gen.AutomationForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/automations/{id}/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ToggleAutomation toggles an automation's active state.
func (c *Client) ToggleAutomation(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/automations/{id}/toggle", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// RunAutomation runs an automation by ID.
func (c *Client) RunAutomation(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/automations/{id}/run", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteAutomation deletes an automation by ID.
func (c *Client) DeleteAutomation(ctx context.Context, id string) (bool, error) {
	path := c.buildURL("/api/v1/automations/{id}/delete", map[string]string{"id": id})
	var result bool
	if err := c.do(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// GetAutomationRuns returns the runs for an automation.
func (c *Client) GetAutomationRuns(ctx context.Context, id string) ([]gen.AutomationRunModel, error) {
	path := c.buildURL("/api/v1/automations/{id}/runs", map[string]string{"id": id})
	var result []gen.AutomationRunModel
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
