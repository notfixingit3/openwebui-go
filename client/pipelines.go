package client

import (
	"context"
	"io"
	"net/http"
	"strconv"
)

// ListPipelineItems returns a list of installed pipeline URLs.
func (c *Client) ListPipelineItems(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/pipelines/list", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UploadPipeline streams a pipeline file upload using multipart/form-data.
func (c *Client) UploadPipeline(ctx context.Context, urlIdx int64, filename string, file io.Reader) (map[string]any, error) {
	extra := map[string]string{
		"urlIdx": strconv.FormatInt(urlIdx, 10),
	}
	var result map[string]any
	if err := c.doMultipartUpload(ctx, http.MethodPost, "/api/v1/pipelines/upload", nil, "file", filename, file, extra, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// AddPipeline adds a pipeline from a URL.
func (c *Client) AddPipeline(ctx context.Context, form *AddPipelineForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/pipelines/add", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeletePipeline removes a pipeline by ID.
func (c *Client) DeletePipeline(ctx context.Context, form *DeletePipelineForm) (map[string]any, error) {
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
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/pipelines/{pipeline_id}/valves", map[string]string{"pipeline_id": pipelineID}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetPipelineValvesSpec returns the valve specifications for a pipeline.
func (c *Client) GetPipelineValvesSpec(ctx context.Context, pipelineID string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/pipelines/{pipeline_id}/valves/spec", map[string]string{"pipeline_id": pipelineID}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdatePipelineValves updates the valves for a pipeline.
func (c *Client) UpdatePipelineValves(ctx context.Context, pipelineID string, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/pipelines/{pipeline_id}/valves/update", map[string]string{"pipeline_id": pipelineID}, body, &result); err != nil {
		return nil, err
	}
	return result, nil
}
