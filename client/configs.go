package client

import (
	"context"
	"net/http"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// GetBanners returns the current banners.
func (c *Client) GetBanners(ctx context.Context) ([]gen.BannerModel, error) {
	var result []gen.BannerModel
	if err := c.do(ctx, http.MethodGet, "/api/v1/configs/banners", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SetBanners sets the banners.
func (c *Client) SetBanners(ctx context.Context, form *gen.SetBannersForm) ([]gen.BannerModel, error) {
	var result []gen.BannerModel
	if err := c.do(ctx, http.MethodPost, "/api/v1/configs/banners", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetCodeExecutionConfig returns the code execution configuration.
func (c *Client) GetCodeExecutionConfig(ctx context.Context) (*gen.CodeInterpreterConfigForm, error) {
	var result gen.CodeInterpreterConfigForm
	if err := c.do(ctx, http.MethodGet, "/api/v1/configs/code_execution", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SetCodeExecutionConfig updates the code execution configuration.
func (c *Client) SetCodeExecutionConfig(ctx context.Context, form *gen.CodeInterpreterConfigForm) (*gen.CodeInterpreterConfigForm, error) {
	var result gen.CodeInterpreterConfigForm
	if err := c.do(ctx, http.MethodPost, "/api/v1/configs/code_execution", form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetConnectionsConfig returns the connections configuration.
func (c *Client) GetConnectionsConfig(ctx context.Context) (*gen.ConnectionsConfigForm, error) {
	var result gen.ConnectionsConfigForm
	if err := c.do(ctx, http.MethodGet, "/api/v1/configs/connections", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SetConnectionsConfig updates the connections configuration.
func (c *Client) SetConnectionsConfig(ctx context.Context, form *gen.ConnectionsConfigForm) (*gen.ConnectionsConfigForm, error) {
	var result gen.ConnectionsConfigForm
	if err := c.do(ctx, http.MethodPost, "/api/v1/configs/connections", form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ExportConfig exports the server configuration.
func (c *Client) ExportConfig(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/configs/export", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ImportConfig imports a server configuration.
func (c *Client) ImportConfig(ctx context.Context, form *gen.ImportConfigForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/configs/import", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetModelsConfig returns the models configuration.
func (c *Client) GetModelsConfig(ctx context.Context) (*gen.ModelsConfigForm, error) {
	var result gen.ModelsConfigForm
	if err := c.do(ctx, http.MethodGet, "/api/v1/configs/models", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SetModelsConfig updates the models configuration.
func (c *Client) SetModelsConfig(ctx context.Context, form *gen.ModelsConfigForm) (*gen.ModelsConfigForm, error) {
	var result gen.ModelsConfigForm
	if err := c.do(ctx, http.MethodPost, "/api/v1/configs/models", form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetModelDefaults returns the default model configuration.
func (c *Client) GetModelDefaults(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/configs/models/defaults", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// RegisterOAuthClient registers an OAuth client.
func (c *Client) RegisterOAuthClient(ctx context.Context, form *gen.OAuthClientRegistrationForm, typeHint ...string) (map[string]any, error) {
	q := map[string]string{}
	if len(typeHint) > 0 && typeHint[0] != "" {
		q["type"] = typeHint[0]
	}
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/configs/oauth/clients/register", q, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SetDefaultSuggestions sets the default prompt suggestions.
func (c *Client) SetDefaultSuggestions(ctx context.Context, form *gen.SetDefaultSuggestionsForm) ([]gen.PromptSuggestion, error) {
	var result []gen.PromptSuggestion
	if err := c.do(ctx, http.MethodPost, "/api/v1/configs/suggestions", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetTerminalServersConfig returns the terminal servers configuration.
func (c *Client) GetTerminalServersConfig(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/configs/terminal_servers", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SetTerminalServersConfig updates the terminal servers configuration.
func (c *Client) SetTerminalServersConfig(ctx context.Context, form *gen.TerminalServersConfigForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/configs/terminal_servers", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SetTerminalServerPolicy sets a terminal server policy.
func (c *Client) SetTerminalServerPolicy(ctx context.Context, form *gen.TerminalServerPolicyForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/configs/terminal_servers/policy", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// VerifyTerminalServerConnection verifies a terminal server connection.
func (c *Client) VerifyTerminalServerConnection(ctx context.Context, form *gen.TerminalServerConnection) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/configs/terminal_servers/verify", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetToolServersConfig returns the tool servers configuration.
func (c *Client) GetToolServersConfig(ctx context.Context) (*gen.ToolServersConfigForm, error) {
	var result gen.ToolServersConfigForm
	if err := c.do(ctx, http.MethodGet, "/api/v1/configs/tool_servers", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SetToolServersConfig updates the tool servers configuration.
func (c *Client) SetToolServersConfig(ctx context.Context, form *gen.ToolServersConfigForm) (*gen.ToolServersConfigForm, error) {
	var result gen.ToolServersConfigForm
	if err := c.do(ctx, http.MethodPost, "/api/v1/configs/tool_servers", form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// VerifyToolServersConfig verifies a tool server connection.
func (c *Client) VerifyToolServersConfig(ctx context.Context, form *gen.ToolServerConnection) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/configs/tool_servers/verify", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}
