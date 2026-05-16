package client

import (
	"context"
	"net/http"
	"strconv"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// ListRAGConfig returns the current RAG configuration.
func (c *Client) ListRAGConfig(ctx context.Context) (*gen.ConfigForm, error) {
	var result gen.ConfigForm
	if err := c.do(ctx, http.MethodGet, "/api/v1/retrieval/config", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateRAGConfig updates the RAG configuration.
func (c *Client) UpdateRAGConfig(ctx context.Context, form *gen.ConfigForm) (*gen.ConfigForm, error) {
	var result gen.ConfigForm
	if err := c.do(ctx, http.MethodPost, "/api/v1/retrieval/config/update", form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteEntriesFromCollection deletes entries from a vector collection.
func (c *Client) DeleteEntriesFromCollection(ctx context.Context, form *gen.DeleteForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/retrieval/delete", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetEmbeddings generates embeddings for the given text.
func (c *Client) GetEmbeddings(ctx context.Context, text string) (map[string]any, error) {
	path := c.buildURL("/api/v1/retrieval/ef/{text}", map[string]string{"text": text})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetEmbeddingConfig returns the current embedding configuration.
func (c *Client) GetEmbeddingConfig(ctx context.Context) (*gen.EmbeddingModelUpdateForm, error) {
	var result gen.EmbeddingModelUpdateForm
	if err := c.do(ctx, http.MethodGet, "/api/v1/retrieval/embedding", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateEmbeddingConfig updates the embedding configuration.
func (c *Client) UpdateEmbeddingConfig(ctx context.Context, form *gen.EmbeddingModelUpdateForm) (*gen.EmbeddingModelUpdateForm, error) {
	var result gen.EmbeddingModelUpdateForm
	if err := c.do(ctx, http.MethodPost, "/api/v1/retrieval/embedding/update", form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ProcessFile processes a file for RAG ingestion.
func (c *Client) ProcessFile(ctx context.Context, form *gen.ProcessFileForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/retrieval/process/file", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ProcessFilesBatch processes multiple files in batch.
func (c *Client) ProcessFilesBatch(ctx context.Context, form *gen.BatchProcessFilesForm, db ...string) (*gen.BatchProcessFilesResponse, error) {
	q := map[string]string{}
	if len(db) > 0 && db[0] != "" {
		q["db"] = db[0]
	}
	var result gen.BatchProcessFilesResponse
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/retrieval/process/files/batch", q, form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ProcessText processes text content for RAG ingestion.
func (c *Client) ProcessText(ctx context.Context, form *gen.ProcessTextForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/retrieval/process/text", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ProcessWebOptions holds optional query params for ProcessWeb and ProcessYoutube.
type ProcessWebOptions struct {
	Process   *bool
	Overwrite *bool
}

func (o ProcessWebOptions) query() map[string]string {
	q := map[string]string{}
	if o.Process != nil {
		q["process"] = strconv.FormatBool(*o.Process)
	}
	if o.Overwrite != nil {
		q["overwrite"] = strconv.FormatBool(*o.Overwrite)
	}
	return q
}

// ProcessWeb processes a URL for RAG ingestion.
func (c *Client) ProcessWeb(ctx context.Context, form *gen.ProcessUrlForm, opts ProcessWebOptions) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/retrieval/process/web", opts.query(), form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ProcessWebSearch performs a web search and processes the results for RAG.
func (c *Client) ProcessWebSearch(ctx context.Context, form *gen.SearchForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/retrieval/process/web/search", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ProcessYoutube processes a YouTube video for RAG ingestion.
func (c *Client) ProcessYoutube(ctx context.Context, form *gen.ProcessUrlForm, opts ProcessWebOptions) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/retrieval/process/youtube", opts.query(), form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// QueryCollection queries a vector collection using RAG.
func (c *Client) QueryCollection(ctx context.Context, form *gen.QueryCollectionsForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/retrieval/query/collection", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// QueryDoc queries a document in a vector collection.
func (c *Client) QueryDoc(ctx context.Context, form *gen.QueryDocForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/retrieval/query/doc", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ResetVectorDB resets the vector database.
func (c *Client) ResetVectorDB(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/retrieval/reset/db", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ResetUploadDir resets the upload directory.
func (c *Client) ResetUploadDir(ctx context.Context) (bool, error) {
	var result bool
	if err := c.do(ctx, http.MethodPost, "/api/v1/retrieval/reset/uploads", nil, &result); err != nil {
		return false, err
	}
	return result, nil
}
