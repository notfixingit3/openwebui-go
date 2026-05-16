package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// ListUsersOptions holds optional query params for ListUsers.
type ListUsersOptions struct {
	Query     string
	OrderBy   string
	Direction string
	Page      int
}

func (o ListUsersOptions) query() map[string]string {
	q := map[string]string{}
	if o.Query != "" {
		q["query"] = o.Query
	}
	if o.OrderBy != "" {
		q["order_by"] = o.OrderBy
	}
	if o.Direction != "" {
		q["direction"] = o.Direction
	}
	if o.Page > 0 {
		q["page"] = strconv.Itoa(o.Page)
	}
	return q
}

// ListUsers returns a paginated list of users.
func (c *Client) ListUsers(ctx context.Context, opts ListUsersOptions) (*gen.UserGroupIdsListResponse, error) {
	var result gen.UserGroupIdsListResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/users/", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetAllUsers returns all users.
func (c *Client) GetAllUsers(ctx context.Context) (*gen.UserInfoListResponse, error) {
	var result gen.UserInfoListResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/users/all", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetDefaultUserPermissions returns the default user permissions.
func (c *Client) GetDefaultUserPermissions(ctx context.Context) (*gen.UserPermissions, error) {
	var result gen.UserPermissions
	if err := c.do(ctx, http.MethodGet, "/api/v1/users/default/permissions", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateDefaultUserPermissions updates the default user permissions.
func (c *Client) UpdateDefaultUserPermissions(ctx context.Context, form *gen.UserPermissions) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/users/default/permissions", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetUserGroups returns the current user's groups.
func (c *Client) GetUserGroups(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/users/groups", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetUserPermissions returns the current user's permissions.
func (c *Client) GetUserPermissions(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/users/permissions", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SearchUsers searches users by query.
func (c *Client) SearchUsers(ctx context.Context, opts ListUsersOptions) (*gen.UserInfoListResponse, error) {
	var result gen.UserInfoListResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/users/search", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetUserInfo returns the current session user's info.
func (c *Client) GetUserInfo(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/users/user/info", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateUserInfo updates the current session user's info.
func (c *Client) UpdateUserInfo(ctx context.Context, form *gen.UserUpdateForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/users/user/info/update", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetUserSettings returns the current session user's settings.
func (c *Client) GetUserSettings(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/users/user/settings", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateUserSettings updates the current session user's settings.
func (c *Client) UpdateUserSettings(ctx context.Context, form *gen.UserSettings) (*gen.UserSettings, error) {
	var result gen.UserSettings
	if err := c.do(ctx, http.MethodPost, "/api/v1/users/user/settings/update", form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetUserStatus returns the current session user's status.
func (c *Client) GetUserStatus(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/users/user/status", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateUserStatus updates the current session user's status.
func (c *Client) UpdateUserStatus(ctx context.Context, form *gen.UserStatus) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/users/user/status/update", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetUser returns a user by ID.
func (c *Client) GetUser(ctx context.Context, userID string) (*gen.UserActiveResponse, error) {
	path := c.buildURL("/api/v1/users/{user_id}", map[string]string{"user_id": userID})
	var result gen.UserActiveResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteUser deletes a user by ID.
func (c *Client) DeleteUser(ctx context.Context, userID string) (bool, error) {
	path := c.buildURL("/api/v1/users/{user_id}", map[string]string{"user_id": userID})
	var result bool
	if err := c.do(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// GetUserActiveStatus returns the active status of a user.
func (c *Client) GetUserActiveStatus(ctx context.Context, userID string) (map[string]any, error) {
	path := c.buildURL("/api/v1/users/{user_id}/active", map[string]string{"user_id": userID})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetUserGroupsByID returns the groups for a specific user.
func (c *Client) GetUserGroupsByID(ctx context.Context, userID string) (map[string]any, error) {
	path := c.buildURL("/api/v1/users/{user_id}/groups", map[string]string{"user_id": userID})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetUserInfoByID returns info for a specific user.
func (c *Client) GetUserInfoByID(ctx context.Context, userID string) (*gen.UserInfoResponse, error) {
	path := c.buildURL("/api/v1/users/{user_id}/info", map[string]string{"user_id": userID})
	var result gen.UserInfoResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetUserOAuthSessions returns OAuth sessions for a specific user.
func (c *Client) GetUserOAuthSessions(ctx context.Context, userID string) (map[string]any, error) {
	path := c.buildURL("/api/v1/users/{user_id}/oauth/sessions", map[string]string{"user_id": userID})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetUserProfileImage returns the profile image for a specific user as raw bytes.
func (c *Client) GetUserProfileImage(ctx context.Context, userID string) ([]byte, error) {
	path := c.buildURL("/api/v1/users/{user_id}/profile/image", map[string]string{"user_id": userID})
	resp, err := c.doRaw(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("openwebui: HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// UpdateUser updates a user by ID.
func (c *Client) UpdateUser(ctx context.Context, userID string, form *gen.UserUpdateForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/users/{user_id}/update", map[string]string{"user_id": userID})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}
