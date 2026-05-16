package client

import (
	"context"
	"net/http"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// SignIn authenticates a user with email and password. Public endpoint.
func (c *Client) SignIn(ctx context.Context, email, password string) (*gen.SessionUserResponse, error) {
	body := gen.SigninForm{Email: email, Password: password}
	var result gen.SessionUserResponse
	if err := c.doPublic(ctx, http.MethodPost, "/api/v1/auths/signin", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SignUp registers a new user account. Public endpoint.
func (c *Client) SignUp(ctx context.Context, name, email, password string) (*gen.SessionUserResponse, error) {
	body := gen.SignupForm{Name: name, Email: email, Password: password}
	var result gen.SessionUserResponse
	if err := c.doPublic(ctx, http.MethodPost, "/api/v1/auths/signup", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SignOut signs out the current session. Public endpoint.
func (c *Client) SignOut(ctx context.Context) error {
	return c.doPublic(ctx, http.MethodPost, "/api/v1/auths/signout", nil, nil)
}

// GetSessionUser returns the current session user's profile.
func (c *Client) GetSessionUser(ctx context.Context) (*gen.SessionUserResponse, error) {
	var result gen.SessionUserResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/auths/", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateProfile updates the current user's profile name and email.
func (c *Client) UpdateProfile(ctx context.Context, name, email string) (*gen.SessionUserResponse, error) {
	body := gen.UpdateProfileForm{Name: name}
	var result gen.SessionUserResponse
	if err := c.do(ctx, http.MethodPost, "/api/v1/auths/update/profile", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateTimezone updates the current user's timezone.
func (c *Client) UpdateTimezone(ctx context.Context, timezone string) (*gen.SessionUserResponse, error) {
	body := gen.UpdateTimezoneForm{Timezone: timezone}
	var result gen.SessionUserResponse
	if err := c.do(ctx, http.MethodPost, "/api/v1/auths/update/timezone", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdatePassword changes the current user's password. The API returns a boolean
// indicating whether the password was updated successfully.
func (c *Client) UpdatePassword(ctx context.Context, pwd, newPwd string) (bool, error) {
	body := gen.UpdatePasswordForm{Password: pwd, NewPassword: newPwd}
	var result bool
	if err := c.do(ctx, http.MethodPost, "/api/v1/auths/update/password", body, &result); err != nil {
		return false, err
	}
	return result, nil
}

// GetAdminDetails returns admin details for the current instance.
func (c *Client) GetAdminDetails(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/auths/admin/details", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAdminConfig returns the current admin configuration.
func (c *Client) GetAdminConfig(ctx context.Context) (*gen.AdminConfig, error) {
	var result gen.AdminConfig
	if err := c.do(ctx, http.MethodGet, "/api/v1/auths/admin/config", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateAdminConfig updates the admin configuration and returns the updated config.
func (c *Client) UpdateAdminConfig(ctx context.Context, cfg *gen.AdminConfig) (*gen.AdminConfig, error) {
	var result gen.AdminConfig
	if err := c.do(ctx, http.MethodPost, "/api/v1/auths/admin/config", cfg, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetAPIKey returns the current API key.
func (c *Client) GetAPIKey(ctx context.Context) (*gen.ApiKey, error) {
	var result gen.ApiKey
	if err := c.do(ctx, http.MethodGet, "/api/v1/auths/api_key", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GenerateAPIKey generates a new API key.
func (c *Client) GenerateAPIKey(ctx context.Context) (*gen.ApiKey, error) {
	var result gen.ApiKey
	if err := c.do(ctx, http.MethodPost, "/api/v1/auths/api_key", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteAPIKey deletes the current API key.
func (c *Client) DeleteAPIKey(ctx context.Context) error {
	return c.do(ctx, http.MethodDelete, "/api/v1/auths/api_key", nil, nil)
}

// LDAPAuth authenticates a user via LDAP. Public endpoint.
func (c *Client) LDAPAuth(ctx context.Context, form *gen.LdapForm) (*gen.SessionUserResponse, error) {
	var result gen.SessionUserResponse
	if err := c.doPublic(ctx, http.MethodPost, "/api/v1/auths/ldap", form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AddUser creates a new user account (admin only).
func (c *Client) AddUser(ctx context.Context, form *gen.AddUserForm) (*gen.SigninResponse, error) {
	var result gen.SigninResponse
	if err := c.do(ctx, http.MethodPost, "/api/v1/auths/add", form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteOAuthSession deletes an OAuth session for the given provider.
func (c *Client) DeleteOAuthSession(ctx context.Context, provider string) error {
	path := c.buildURL("/api/v1/auths/oauth/sessions/{provider}", map[string]string{"provider": provider})
	return c.do(ctx, http.MethodDelete, path, nil, nil)
}

// GetLDAPConfig retrieves the LDAP configuration.
func (c *Client) GetLDAPConfig(ctx context.Context) error {
	return c.do(ctx, http.MethodGet, "/api/v1/auths/admin/config/ldap", nil, nil)
}

// UpdateLDAPConfig updates the LDAP configuration.
func (c *Client) UpdateLDAPConfig(ctx context.Context, form *gen.LdapConfigForm) error {
	return c.do(ctx, http.MethodPost, "/api/v1/auths/admin/config/ldap", form, nil)
}

// GetLDAPServerConfig retrieves the LDAP server configuration.
func (c *Client) GetLDAPServerConfig(ctx context.Context) (*gen.LdapServerConfig, error) {
	var result gen.LdapServerConfig
	if err := c.do(ctx, http.MethodGet, "/api/v1/auths/admin/config/ldap/server", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateLDAPServerConfig updates the LDAP server configuration.
func (c *Client) UpdateLDAPServerConfig(ctx context.Context, cfg *gen.LdapServerConfig) error {
	return c.do(ctx, http.MethodPost, "/api/v1/auths/admin/config/ldap/server", cfg, nil)
}

// TokenExchange exchanges an OAuth token for a session token.
func (c *Client) TokenExchange(ctx context.Context, provider, token string) (*gen.SessionUserResponse, error) {
	body := gen.TokenExchangeForm{Token: token}
	path := c.buildURL("/api/v1/auths/oauth/{provider}/token/exchange", map[string]string{"provider": provider})
	var result gen.SessionUserResponse
	if err := c.do(ctx, http.MethodPost, path, body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
