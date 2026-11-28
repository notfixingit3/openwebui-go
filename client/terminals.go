package client

import (
	"context"
	"net/http"
)

// ListTerminalServers returns terminal servers the user has access to.
func (c *Client) ListTerminalServers(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/terminals/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ProxyTerminal sends a request to a terminal server proxy.
func (c *Client) ProxyTerminal(ctx context.Context, method, serverID, path string, body any) (map[string]any, error) {
	var result map[string]any
	params := map[string]string{
		"server_id": serverID,
		"path":      path,
	}
	if err := c.doSubpath(ctx, method, "/api/v1/terminals/{server_id}/{path}", params, "path", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}
