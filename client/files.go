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

// UploadFileOptions holds optional query params for UploadFile.
type UploadFileOptions struct {
	Process             *bool
	ProcessInBackground *bool
}

func (o UploadFileOptions) query() map[string]string {
	q := map[string]string{}
	if o.Process != nil {
		q["process"] = strconv.FormatBool(*o.Process)
	}
	if o.ProcessInBackground != nil {
		q["process_in_background"] = strconv.FormatBool(*o.ProcessInBackground)
	}
	return q
}

// UploadFile uploads a file using multipart/form-data.
func (c *Client) UploadFile(ctx context.Context, filename string, file io.Reader, opts UploadFileOptions) (*gen.FileModelResponse, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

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

	var result gen.FileModelResponse
	path := c.buildURL("/api/v1/files/", opts.query())
	if err := c.doMultipart(ctx, http.MethodPost, path, &buf, w.FormDataContentType(), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListFilesOptions holds optional query params for ListFiles.
type ListFilesOptions struct {
	Page    int
	Content string
}

func (o ListFilesOptions) query() map[string]string {
	q := map[string]string{}
	if o.Page > 0 {
		q["page"] = strconv.Itoa(o.Page)
	}
	if o.Content != "" {
		q["content"] = o.Content
	}
	return q
}

// ListFiles returns all files for the current user.
func (c *Client) ListFiles(ctx context.Context, opts ListFilesOptions) (*gen.FileListResponse, error) {
	var result gen.FileListResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/files/", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteAllFiles deletes all files for the current user.
func (c *Client) DeleteAllFiles(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodDelete, "/api/v1/files/all", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SearchFilesOptions holds optional query params for SearchFiles.
type SearchFilesOptions struct {
	Content string
	Skip    int
	Limit   int
}

func (o SearchFilesOptions) query() map[string]string {
	q := map[string]string{}
	if o.Content != "" {
		q["content"] = o.Content
	}
	if o.Skip > 0 {
		q["skip"] = strconv.Itoa(o.Skip)
	}
	if o.Limit > 0 {
		q["limit"] = strconv.Itoa(o.Limit)
	}
	return q
}

// SearchFiles searches files by filename.
func (c *Client) SearchFiles(ctx context.Context, filename string, opts SearchFilesOptions) ([]gen.FileModelResponse, error) {
	q := opts.query()
	q["filename"] = filename
	var result []gen.FileModelResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/files/search", q, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetFile returns a file by ID.
func (c *Client) GetFile(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/files/{id}", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteFile deletes a file by ID.
func (c *Client) DeleteFile(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/files/{id}", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetFileContentOptions holds optional query params for GetFileContent.
type GetFileContentOptions struct {
	Attachment *bool
}

func (o GetFileContentOptions) query() map[string]string {
	q := map[string]string{}
	if o.Attachment != nil {
		q["attachment"] = strconv.FormatBool(*o.Attachment)
	}
	return q
}

// GetFileContent returns the raw content of a file.
func (c *Client) GetFileContent(ctx context.Context, id string, opts GetFileContentOptions) ([]byte, error) {
	path := c.buildURL("/api/v1/files/{id}/content", map[string]string{"id": id})
	q := opts.query()
	u := c.buildURL(path, q)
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

// GetHTMLFileContent returns the HTML content of a file.
func (c *Client) GetHTMLFileContent(ctx context.Context, id string) ([]byte, error) {
	path := c.buildURL("/api/v1/files/{id}/content/html", map[string]string{"id": id})
	resp, err := c.doRaw(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("openwebui: HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// GetFileContentByName returns file content by ID and filename.
func (c *Client) GetFileContentByName(ctx context.Context, id, fileName string) ([]byte, error) {
	path := c.buildURL("/api/v1/files/{id}/content/{file_name}", map[string]string{
		"id":        id,
		"file_name": fileName,
	})
	resp, err := c.doRaw(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("openwebui: HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// GetFileDataContent returns the data content of a file.
func (c *Client) GetFileDataContent(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/files/{id}/data/content", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateFileDataContent updates the data content of a file.
func (c *Client) UpdateFileDataContent(ctx context.Context, id string, form *gen.ContentForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/files/{id}/data/content/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetFileProcessStatusOptions holds optional query params for GetFileProcessStatus.
type GetFileProcessStatusOptions struct {
	Stream *bool
}

func (o GetFileProcessStatusOptions) query() map[string]string {
	q := map[string]string{}
	if o.Stream != nil {
		q["stream"] = strconv.FormatBool(*o.Stream)
	}
	return q
}

// GetFileProcessStatus returns the process status of a file.
func (c *Client) GetFileProcessStatus(ctx context.Context, id string, opts GetFileProcessStatusOptions) (map[string]any, error) {
	path := c.buildURL("/api/v1/files/{id}/process/status", map[string]string{"id": id})
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodGet, path, opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
