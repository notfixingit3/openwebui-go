package client

import (
	"context"
	"net/http"
	"strconv"
)

// GetAppChangelog returns the application changelog (public endpoint: GET /api/changelog).
func (c *Client) GetAppChangelog(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.doPublic(ctx, http.MethodGet, "/api/changelog", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAppLatestReleaseVersion checks for the latest upstream release version (GET /api/version/updates).
func (c *Client) GetAppLatestReleaseVersion(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/version/updates", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetManifest returns the web app manifest JSON (public endpoint: GET /manifest.json).
func (c *Client) GetManifest(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.doPublic(ctx, http.MethodGet, "/manifest.json", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetOpenSearchXML returns the OpenSearch XML descriptor (public endpoint: GET /opensearch.xml).
func (c *Client) GetOpenSearchXML(ctx context.Context) ([]byte, error) {
	return c.doBytesPublic(ctx, http.MethodGet, "/opensearch.xml", nil, nil)
}

// ChatCompletion executes a synchronous chat completion via POST /api/v1/chat/completions.
func (c *Client) ChatCompletion(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/chat/completions", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateLegacyChatCompletion executes a chat completion via POST /api/chat/completions.
func (c *Client) GenerateLegacyChatCompletion(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/chat/completions", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ChatCompleted notifies the server that a chat turn completed (POST /api/chat/completed).
func (c *Client) ChatCompleted(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/chat/completed", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ChatAction triggers a custom chat action by ID (POST /api/chat/actions/{action_id}).
func (c *Client) ChatAction(ctx context.Context, actionID string, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/chat/actions/{action_id}", map[string]string{"action_id": actionID}, body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateEmbeddings generates embeddings via POST /api/v1/embeddings.
func (c *Client) CreateEmbeddings(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/embeddings", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateLegacyEmbeddings generates embeddings via POST /api/embeddings.
func (c *Client) CreateLegacyEmbeddings(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/embeddings", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateMessages generates messages via the Anthropic-compatible POST /api/v1/messages route.
func (c *Client) GenerateMessages(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/messages", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateLegacyMessage generates messages via POST /api/message.
func (c *Client) GenerateLegacyMessage(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/message", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAllModels returns all aggregated models via GET /api/v1/models.
func (c *Client) GetAllModels(ctx context.Context, refresh *bool) (map[string]any, error) {
	q := map[string]string{}
	if refresh != nil {
		q["refresh"] = strconv.FormatBool(*refresh)
	}
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/models", q, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAllModelsLegacy returns all aggregated models via GET /api/models.
func (c *Client) GetAllModelsLegacy(ctx context.Context, refresh *bool) (map[string]any, error) {
	q := map[string]string{}
	if refresh != nil {
		q["refresh"] = strconv.FormatBool(*refresh)
	}
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/models", q, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetBaseModelsLegacy returns base models via GET /api/models/base.
func (c *Client) GetBaseModelsLegacy(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/models/base", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UnloadModelLegacy unloads a model via POST /api/models/unload.
func (c *Client) UnloadModelLegacy(ctx context.Context, form ModelUnloadForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/models/unload", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListActiveTasks lists active background generation tasks (GET /api/tasks).
func (c *Client) ListActiveTasks(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/tasks", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListTasksByChatID lists active tasks associated with a chat ID (GET /api/tasks/chat/{chat_id}).
func (c *Client) ListTasksByChatID(ctx context.Context, chatID string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/tasks/chat/{chat_id}", map[string]string{"chat_id": chatID}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// StopTasksByChatID stops active tasks for a chat ID (POST /api/tasks/chat/{chat_id}/stop).
func (c *Client) StopTasksByChatID(ctx context.Context, chatID string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/tasks/chat/{chat_id}/stop", map[string]string{"chat_id": chatID}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// StopTask stops a specific task by ID (POST /api/tasks/stop/{task_id}).
func (c *Client) StopTask(ctx context.Context, taskID string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/tasks/stop/{task_id}", map[string]string{"task_id": taskID}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetCurrentUsage returns current active model/user usage information (GET /api/usage).
func (c *Client) GetCurrentUsage(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/usage", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetWebhookURL retrieves the configured instance webhook URL (GET /api/webhook).
func (c *Client) GetWebhookURL(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/webhook", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateWebhookURL updates the configured instance webhook URL (POST /api/webhook).
func (c *Client) UpdateWebhookURL(ctx context.Context, form UrlForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/webhook", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetCacheFile fetches a cached asset from GET /cache/{path}.
func (c *Client) GetCacheFile(ctx context.Context, path string) ([]byte, error) {
	return c.doBytesSubpath(ctx, http.MethodGet, "/cache/{path}", map[string]string{"path": path}, "path")
}

// OAuthBackchannelLogout handles OIDC backchannel logout (public endpoint: POST /oauth/backchannel-logout).
func (c *Client) OAuthBackchannelLogout(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.doPublic(ctx, http.MethodPost, "/oauth/backchannel-logout", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// OAuthClientAuthorize initiates authorization for an OAuth client (GET /oauth/clients/{client_id}/authorize).
func (c *Client) OAuthClientAuthorize(ctx context.Context, clientID string) ([]byte, error) {
	return c.doBytes(ctx, http.MethodGet, "/oauth/clients/{client_id}/authorize", map[string]string{"client_id": clientID}, nil)
}

// OAuthClientCallback handles an OAuth client callback (GET /oauth/clients/{client_id}/callback).
func (c *Client) OAuthClientCallback(ctx context.Context, clientID string, query map[string]string) (map[string]any, error) {
	q := map[string]string{"client_id": clientID}
	for k, v := range query {
		if k != "client_id" {
			q[k] = v
		}
	}
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/oauth/clients/{client_id}/callback", q, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// OAuthLogin initiates OAuth login for a provider (public endpoint: GET /oauth/{provider}/login).
func (c *Client) OAuthLogin(ctx context.Context, provider string) ([]byte, error) {
	return c.doBytesPublic(ctx, http.MethodGet, "/oauth/{provider}/login", map[string]string{"provider": provider}, nil)
}

// OAuthCallback handles an OAuth provider callback (public endpoint: GET /oauth/{provider}/callback).
func (c *Client) OAuthCallback(ctx context.Context, provider string, query map[string]string) (map[string]any, error) {
	q := map[string]string{"provider": provider}
	for k, v := range query {
		if k != "provider" {
			q[k] = v
		}
	}
	var result map[string]any
	if err := c.doQueryPublic(ctx, http.MethodGet, "/oauth/{provider}/callback", q, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// OAuthLoginCallback handles an OAuth provider login callback (public endpoint: GET /oauth/{provider}/login/callback).
func (c *Client) OAuthLoginCallback(ctx context.Context, provider string, query map[string]string) (map[string]any, error) {
	q := map[string]string{"provider": provider}
	for k, v := range query {
		if k != "provider" {
			q[k] = v
		}
	}
	var result map[string]any
	if err := c.doQueryPublic(ctx, http.MethodGet, "/oauth/{provider}/login/callback", q, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
