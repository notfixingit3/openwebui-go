package client

import (
	"context"
	"net/http"
)

// ListGroups returns all groups.
func (c *Client) ListGroups(ctx context.Context) ([]GroupResponse, error) {
	var result []GroupResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/groups/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateGroup creates a new group.
func (c *Client) CreateGroup(ctx context.Context, form *GroupForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/groups/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetGroup returns a group by ID.
func (c *Client) GetGroup(ctx context.Context, id string) (*GroupResponse, error) {
	var result GroupResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/groups/id/{id}", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetGroupInfo returns info for a group by ID.
func (c *Client) GetGroupInfo(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/groups/id/{id}/info", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ExportGroup exports a group by ID.
func (c *Client) ExportGroup(ctx context.Context, id string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/groups/id/{id}/export", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetGroupUsers returns the users in a group.
func (c *Client) GetGroupUsers(ctx context.Context, id string) ([]UserInfoResponse, error) {
	var result []UserInfoResponse
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/groups/id/{id}/users", map[string]string{"id": id}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateGroup updates a group by ID.
func (c *Client) UpdateGroup(ctx context.Context, id string, form *GroupUpdateForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/groups/id/{id}/update", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// AddGroupUsers adds users to a group.
func (c *Client) AddGroupUsers(ctx context.Context, id string, form *UserIdsForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/groups/id/{id}/users/add", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// RemoveGroupUsers removes users from a group.
func (c *Client) RemoveGroupUsers(ctx context.Context, id string, form *UserIdsForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/groups/id/{id}/users/remove", map[string]string{"id": id}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteGroup deletes a group by ID.
func (c *Client) DeleteGroup(ctx context.Context, id string) (bool, error) {
	var result bool
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/groups/id/{id}/delete", map[string]string{"id": id}, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}
