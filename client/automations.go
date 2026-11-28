package client

import (
	"context"
	"net/http"
)

// ListAutomations returns all automations.
func (c *Client) ListAutomations(ctx context.Context) ([]AutomationResponse, error) {
	var result []AutomationResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/automations/list", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateAutomation creates a new automation.
func (c *Client) CreateAutomation(ctx context.Context, form *AutomationForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/automations/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAutomation returns an automation by ID.
func (c *Client) GetAutomation(ctx context.Context, id string) (*AutomationResponse, error) {
	var result AutomationResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/automations/{id}", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateAutomation updates an automation by ID.
func (c *Client) UpdateAutomation(ctx context.Context, id string, form *AutomationForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/automations/{id}/update", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ToggleAutomation toggles an automation's active state.
func (c *Client) ToggleAutomation(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/automations/{id}/toggle", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// RunAutomation runs an automation by ID.
func (c *Client) RunAutomation(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/automations/{id}/run", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteAutomation deletes an automation by ID.
func (c *Client) DeleteAutomation(ctx context.Context, id string) (bool, error) {
	var result bool
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/automations/{id}/delete", map[string]string{"id": id}, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// GetAutomationRuns returns the runs for an automation.
func (c *Client) GetAutomationRuns(ctx context.Context, id string) ([]AutomationRunModel, error) {
	var result []AutomationRunModel
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/automations/{id}/runs", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
