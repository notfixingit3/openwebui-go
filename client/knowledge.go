package client

import (
	"context"
	"net/http"
	"strconv"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// ListKnowledgeOptions holds optional query params for ListKnowledge.
type ListKnowledgeOptions struct {
	Page int
}

func (o ListKnowledgeOptions) query() map[string]string {
	q := map[string]string{}
	if o.Page > 0 {
		q["page"] = strconv.Itoa(o.Page)
	}
	return q
}

// ListKnowledge returns all knowledge bases for the current user.
func (c *Client) ListKnowledge(ctx context.Context, opts ListKnowledgeOptions) (*gen.KnowledgeAccessListResponse, error) {
	var result gen.KnowledgeAccessListResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/knowledge/", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateKnowledge creates a new knowledge base.
func (c *Client) CreateKnowledge(ctx context.Context, form *gen.KnowledgeForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/knowledge/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ReindexKnowledgeMetadataEmbeddings reindexes metadata embeddings for all knowledge bases.
func (c *Client) ReindexKnowledgeMetadataEmbeddings(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/knowledge/metadata/reindex", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ReindexKnowledgeFiles reindexes all knowledge files.
func (c *Client) ReindexKnowledgeFiles(ctx context.Context) (bool, error) {
	var result bool
	if err := c.do(ctx, http.MethodPost, "/api/v1/knowledge/reindex", nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// SearchKnowledgeOptions holds optional query params for SearchKnowledge.
type SearchKnowledgeOptions struct {
	Query      string
	ViewOption string
	Page       int
}

func (o SearchKnowledgeOptions) query() map[string]string {
	q := map[string]string{}
	if o.Query != "" {
		q["query"] = o.Query
	}
	if o.ViewOption != "" {
		q["view_option"] = o.ViewOption
	}
	if o.Page > 0 {
		q["page"] = strconv.Itoa(o.Page)
	}
	return q
}

// SearchKnowledge searches knowledge bases.
func (c *Client) SearchKnowledge(ctx context.Context, opts SearchKnowledgeOptions) (*gen.KnowledgeAccessListResponse, error) {
	var result gen.KnowledgeAccessListResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/knowledge/search", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SearchKnowledgeFilesOptions holds optional query params for SearchKnowledgeFiles.
type SearchKnowledgeFilesOptions struct {
	Query string
	Page  int
}

func (o SearchKnowledgeFilesOptions) query() map[string]string {
	q := map[string]string{}
	if o.Query != "" {
		q["query"] = o.Query
	}
	if o.Page > 0 {
		q["page"] = strconv.Itoa(o.Page)
	}
	return q
}

// SearchKnowledgeFiles searches files within knowledge bases.
func (c *Client) SearchKnowledgeFiles(ctx context.Context, opts SearchKnowledgeFilesOptions) (*gen.KnowledgeFileListResponse, error) {
	var result gen.KnowledgeFileListResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/knowledge/search/files", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetKnowledge returns a knowledge base by ID.
func (c *Client) GetKnowledge(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/knowledge/{id}", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateKnowledgeAccess updates access grants for a knowledge base.
func (c *Client) UpdateKnowledgeAccess(ctx context.Context, id string, form *gen.KnowledgeAccessGrantsForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/knowledge/{id}/access/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteKnowledge deletes a knowledge base by ID.
func (c *Client) DeleteKnowledge(ctx context.Context, id string) (bool, error) {
	path := c.buildURL("/api/v1/knowledge/{id}/delete", map[string]string{"id": id})
	var result bool
	if err := c.do(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}

// ExportKnowledge exports a knowledge base by ID.
func (c *Client) ExportKnowledge(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/knowledge/{id}/export", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// AddKnowledgeFile adds a file to a knowledge base.
func (c *Client) AddKnowledgeFile(ctx context.Context, id string, form *gen.KnowledgeFileIdForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/knowledge/{id}/file/add", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// RemoveKnowledgeFile removes a file from a knowledge base.
func (c *Client) RemoveKnowledgeFile(ctx context.Context, id string, form *gen.KnowledgeFileIdForm, deleteFile ...bool) (map[string]any, error) {
	path := c.buildURL("/api/v1/knowledge/{id}/file/remove", map[string]string{"id": id})
	q := map[string]string{}
	if len(deleteFile) > 0 {
		q["delete_file"] = strconv.FormatBool(deleteFile[0])
	}
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, path, q, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateKnowledgeFile updates a file in a knowledge base.
func (c *Client) UpdateKnowledgeFile(ctx context.Context, id string, form *gen.KnowledgeFileIdForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/knowledge/{id}/file/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListKnowledgeFilesOptions holds optional query params for ListKnowledgeFiles.
type ListKnowledgeFilesOptions struct {
	Query      string
	ViewOption string
	OrderBy    string
	Direction  string
	Page       int
}

func (o ListKnowledgeFilesOptions) query() map[string]string {
	q := map[string]string{}
	if o.Query != "" {
		q["query"] = o.Query
	}
	if o.ViewOption != "" {
		q["view_option"] = o.ViewOption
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

// ListKnowledgeFiles returns files in a knowledge base.
func (c *Client) ListKnowledgeFiles(ctx context.Context, id string, opts ListKnowledgeFilesOptions) (*gen.KnowledgeFileListResponse, error) {
	path := c.buildURL("/api/v1/knowledge/{id}/files", map[string]string{"id": id})
	var result gen.KnowledgeFileListResponse
	if err := c.doQuery(ctx, http.MethodGet, path, opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AddKnowledgeFilesBatch adds multiple files to a knowledge base.
func (c *Client) AddKnowledgeFilesBatch(ctx context.Context, id string, form []gen.KnowledgeFileIdForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/knowledge/{id}/files/batch/add", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ResetKnowledge resets a knowledge base by ID.
func (c *Client) ResetKnowledge(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/knowledge/{id}/reset", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateKnowledge updates a knowledge base by ID.
func (c *Client) UpdateKnowledge(ctx context.Context, id string, form *gen.KnowledgeForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/knowledge/{id}/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}
