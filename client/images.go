package client

import (
	"context"
	"net/http"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// GetImagesConfig returns the image generation configuration.
func (c *Client) GetImagesConfig(ctx context.Context) (*gen.ImagesConfig, error) {
	var result gen.ImagesConfig
	if err := c.do(ctx, http.MethodGet, "/api/v1/images/config", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateImagesConfig updates the image generation configuration.
func (c *Client) UpdateImagesConfig(ctx context.Context, form *gen.ImagesConfig) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/images/config/update", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// VerifyImageURL verifies the image generation URL.
func (c *Client) VerifyImageURL(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/images/config/url/verify", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetImageModels returns the available image generation models.
func (c *Client) GetImageModels(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/images/models", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateImages generates images from a prompt.
func (c *Client) GenerateImages(ctx context.Context, form *gen.CreateImageForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/images/generations", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// EditImage performs an image edit.
func (c *Client) EditImage(ctx context.Context, form *gen.BodyImageEditsApiV1ImagesEditPost) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/images/edit", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}
