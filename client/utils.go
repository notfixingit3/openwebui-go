package client

import (
	"context"
	"io"
	"net/http"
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
func (c *Client) FormatCode(ctx context.Context, form *CodeForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/utils/code/format", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ExecuteCode executes source code on the server.
func (c *Client) ExecuteCode(ctx context.Context, form *CodeForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/utils/code/execute", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// MarkdownToHTML converts markdown to HTML.
func (c *Client) MarkdownToHTML(ctx context.Context, form *MarkdownForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/utils/markdown", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DownloadChatPDF renders and downloads a chat as PDF bytes.
func (c *Client) DownloadChatPDF(ctx context.Context, form *ChatTitleMessagesForm) ([]byte, error) {
	return c.doBytes(ctx, http.MethodPost, "/api/v1/utils/pdf", nil, form)
}

// DownloadDB downloads the database file into memory (bounded by Config.MaxResponseBytes).
func (c *Client) DownloadDB(ctx context.Context) ([]byte, error) {
	return c.doBytes(ctx, http.MethodGet, "/api/v1/utils/db/download", nil, nil)
}

// DownloadDBStream returns an open io.ReadCloser for streaming the database download without buffering in memory.
func (c *Client) DownloadDBStream(ctx context.Context) (io.ReadCloser, error) {
	return c.doStreamBody(ctx, http.MethodGet, "/api/v1/utils/db/download", nil)
}

// Health performs a health check on the server (public endpoint).
func (c *Client) Health(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.doPublic(ctx, http.MethodGet, "/health", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAppVersion returns the application version (public endpoint).
func (c *Client) GetAppVersion(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.doPublic(ctx, http.MethodGet, "/api/version", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAppConfig returns the public application configuration (public endpoint).
func (c *Client) GetAppConfig(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.doPublic(ctx, http.MethodGet, "/api/config", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Readiness performs a readiness check on the server (public endpoint).
func (c *Client) Readiness(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.doPublic(ctx, http.MethodGet, "/ready", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// HealthDB performs a database health check (public endpoint).
func (c *Client) HealthDB(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.doPublic(ctx, http.MethodGet, "/health/db", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
