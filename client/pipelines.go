package client

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// ListPipelineItems returns a list of installed pipeline URLs.
func (c *Client) ListPipelineItems(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/pipelines/list", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UploadPipeline uploads a pipeline file using multipart/form-data.
func (c *Client) UploadPipeline(ctx context.Context, urlIdx int64, filename string, file io.Reader) (map[string]any, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	if err := w.WriteField("urlIdx", strconv.FormatInt(urlIdx, 10)); err != nil {
		return nil, fmt.Errorf("write urlIdx field: %w", err)
	}

	fw, err := w.CreateFormFile("file", filename)
	if err != nil {
		return nil, fmt.Errorf("create form file: %w", err)
	}
	if _, err := io.Copy(fw, file); err != nil {
		return nil, fmt.Errorf("copy file data: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("close multipart writer: %w", err)
	}

	var result map[string]any
	if err := c.doMultipart(ctx, http.MethodPost, "/api/v1/pipelines/upload", &buf, w.FormDataContentType(), &result); err != nil {
		return nil, err
	}
	return result, nil
}

// AddPipeline adds a pipeline from a URL.
func (c *Client) AddPipeline(ctx context.Context, form *gen.AddPipelineForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/pipelines/add", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeletePipeline removes a pipeline by ID.
func (c *Client) DeletePipeline(ctx context.Context, form *gen.DeletePipelineForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodDelete, "/api/v1/pipelines/delete", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetPipelines returns all pipelines.
func (c *Client) GetPipelines(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/pipelines/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetPipelineValves returns the valves for a pipeline.
func (c *Client) GetPipelineValves(ctx context.Context, pipelineID string) (map[string]any, error) {
	path := c.buildURL("/api/v1/pipelines/{pipeline_id}/valves", map[string]string{"pipeline_id": pipelineID})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetPipelineValvesSpec returns the valve specifications for a pipeline.
func (c *Client) GetPipelineValvesSpec(ctx context.Context, pipelineID string) (map[string]any, error) {
	path := c.buildURL("/api/v1/pipelines/{pipeline_id}/valves/spec", map[string]string{"pipeline_id": pipelineID})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdatePipelineValves updates the valves for a pipeline.
func (c *Client) UpdatePipelineValves(ctx context.Context, pipelineID string, body map[string]any) (map[string]any, error) {
	path := c.buildURL("/api/v1/pipelines/{pipeline_id}/valves/update", map[string]string{"pipeline_id": pipelineID})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, body, &result); err != nil {
		return nil, err
	}
	return result, nil
}
