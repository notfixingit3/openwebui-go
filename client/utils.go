package client

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// GetGravatar returns a Gravatar URL or data for the given email.
func (c *Client) GetGravatar(ctx context.Context, email string) (map[string]any, error) {
	q := map[string]string{"email": email}
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/utils/gravatar", q, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// FormatCode formats source code using the server.
func (c *Client) FormatCode(ctx context.Context, form *gen.CodeForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/utils/code/format", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ExecuteCode executes source code on the server.
func (c *Client) ExecuteCode(ctx context.Context, form *gen.CodeForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/utils/code/execute", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// MarkdownToHTML converts markdown to HTML.
func (c *Client) MarkdownToHTML(ctx context.Context, form *gen.MarkdownForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/utils/markdown", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DownloadChatPDF downloads a chat as a PDF.
func (c *Client) DownloadChatPDF(ctx context.Context, form *gen.ChatTitleMessagesForm) ([]byte, error) {
	u := c.buildURL("/api/v1/utils/pdf", nil)
	resp, err := c.doRaw(ctx, http.MethodPost, u, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("openwebui: HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// DownloadDB downloads the database file.
func (c *Client) DownloadDB(ctx context.Context) ([]byte, error) {
	u := c.buildURL("/api/v1/utils/db/download", nil)
	resp, err := c.doRaw(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("openwebui: HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// Health performs a health check on the server.
func (c *Client) Health(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.doPublic(ctx, http.MethodGet, "/health", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAppVersion returns the application version.
func (c *Client) GetAppVersion(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.doPublic(ctx, http.MethodGet, "/api/version", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAppConfig returns the public application configuration.
func (c *Client) GetAppConfig(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.doPublic(ctx, http.MethodGet, "/api/config", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Readiness performs a readiness check on the server.
func (c *Client) Readiness(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.doPublic(ctx, http.MethodGet, "/ready", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// HealthDB performs a database health check.
func (c *Client) HealthDB(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.doPublic(ctx, http.MethodGet, "/health/db", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
