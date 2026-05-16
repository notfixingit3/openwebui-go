package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// GetStatus returns the current status of the Ollama connection.
func (c *Client) GetStatus(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/ollama/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetStatusHEAD returns the current status via HEAD request.
func (c *Client) GetStatusHEAD(ctx context.Context) error {
	return c.do(ctx, http.MethodHead, "/ollama/", nil, nil)
}

// GenerateChatCompletion sends a chat completion request to Ollama.
func (c *Client) GenerateChatCompletion(ctx context.Context, body json.RawMessage) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/api/chat", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateChatCompletionWithURL sends a chat completion request to a specific Ollama URL index.
func (c *Client) GenerateChatCompletionWithURL(ctx context.Context, urlIdx string, body json.RawMessage) (map[string]any, error) {
	path := c.buildURL("/ollama/api/chat/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CopyModel copies an Ollama model from source to destination.
func (c *Client) CopyModel(ctx context.Context, form gen.CopyModelForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/api/copy", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CopyModelWithURL copies an Ollama model to a specific URL index.
func (c *Client) CopyModelWithURL(ctx context.Context, urlIdx string, form gen.CopyModelForm) (map[string]any, error) {
	path := c.buildURL("/ollama/api/copy/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateOllamaModel creates a new Ollama model from a Modelfile.
func (c *Client) CreateOllamaModel(ctx context.Context, form gen.CreateModelForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/api/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateOllamaModelWithURL creates a new Ollama model on a specific URL index.
func (c *Client) CreateOllamaModelWithURL(ctx context.Context, urlIdx string, form gen.CreateModelForm) (map[string]any, error) {
	path := c.buildURL("/ollama/api/create/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteModel deletes an Ollama model by name.
func (c *Client) DeleteModel(ctx context.Context, form gen.ModelNameForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodDelete, "/ollama/api/delete", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteModelWithURL deletes an Ollama model on a specific URL index.
func (c *Client) DeleteModelWithURL(ctx context.Context, urlIdx string, form gen.ModelNameForm) (map[string]any, error) {
	path := c.buildURL("/ollama/api/delete/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodDelete, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Embed generates embeddings from text input using Ollama's embed API.
func (c *Client) Embed(ctx context.Context, form gen.GenerateEmbedForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/api/embed", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// EmbedWithURL generates embeddings on a specific URL index.
func (c *Client) EmbedWithURL(ctx context.Context, urlIdx string, form gen.GenerateEmbedForm) (map[string]any, error) {
	path := c.buildURL("/ollama/api/embed/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Embeddings generates embeddings using Ollama's embeddings API (legacy).
func (c *Client) Embeddings(ctx context.Context, form gen.GenerateEmbeddingsForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/api/embeddings", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// EmbeddingsWithURL generates embeddings on a specific URL index (legacy).
func (c *Client) EmbeddingsWithURL(ctx context.Context, urlIdx string, form gen.GenerateEmbeddingsForm) (map[string]any, error) {
	path := c.buildURL("/ollama/api/embeddings/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateCompletion sends a completion generation request to Ollama.
func (c *Client) GenerateCompletion(ctx context.Context, form gen.GenerateCompletionForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/api/generate", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateCompletionWithURL sends a completion request to a specific URL index.
func (c *Client) GenerateCompletionWithURL(ctx context.Context, urlIdx string, form gen.GenerateCompletionForm) (map[string]any, error) {
	path := c.buildURL("/ollama/api/generate/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// PS returns the list of currently loaded Ollama models.
func (c *Client) PS(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/ollama/api/ps", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// PullModel pulls an Ollama model from a registry.
func (c *Client) PullModel(ctx context.Context, form gen.ModelNameForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/api/pull", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// PullModelWithURL pulls an Ollama model on a specific URL index.
func (c *Client) PullModelWithURL(ctx context.Context, urlIdx string, form gen.ModelNameForm) (map[string]any, error) {
	path := c.buildURL("/ollama/api/pull/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// PushModel pushes an Ollama model to a registry.
func (c *Client) PushModel(ctx context.Context, form gen.PushModelForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodDelete, "/ollama/api/push", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// PushModelWithURL pushes an Ollama model on a specific URL index.
func (c *Client) PushModelWithURL(ctx context.Context, urlIdx string, form gen.PushModelForm) (map[string]any, error) {
	path := c.buildURL("/ollama/api/push/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodDelete, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ShowModelInfo shows information about an Ollama model.
func (c *Client) ShowModelInfo(ctx context.Context, form gen.ModelNameForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/api/show", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetOllamaTags returns the list of available Ollama models.
func (c *Client) GetOllamaTags(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/ollama/api/tags", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetOllamaTagsWithURL returns the list of available models on a specific URL index.
func (c *Client) GetOllamaTagsWithURL(ctx context.Context, urlIdx string) (map[string]any, error) {
	path := c.buildURL("/ollama/api/tags/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UnloadModel unloads an Ollama model from memory.
func (c *Client) UnloadModel(ctx context.Context, form gen.ModelNameForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/api/unload", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetOllamaVersions returns the version information of Ollama.
func (c *Client) GetOllamaVersions(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/ollama/api/version", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetOllamaVersionsWithURL returns version info for a specific URL index.
func (c *Client) GetOllamaVersionsWithURL(ctx context.Context, urlIdx string) (map[string]any, error) {
	path := c.buildURL("/ollama/api/version/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetConfig returns the current Ollama configuration.
func (c *Client) GetConfig(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/ollama/config", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateConfig updates the Ollama configuration.
func (c *Client) UpdateConfig(ctx context.Context, form gen.OpenWebuiRoutersOllamaOllamaConfigForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/config/update", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DownloadModel downloads an Ollama model from a URL.
func (c *Client) DownloadModel(ctx context.Context, form gen.UrlForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/models/download", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DownloadModelWithURL downloads an Ollama model on a specific URL index.
func (c *Client) DownloadModelWithURL(ctx context.Context, urlIdx string, form gen.UrlForm) (map[string]any, error) {
	path := c.buildURL("/ollama/models/download/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UploadModel uploads an Ollama model file using multipart/form-data.
func (c *Client) UploadModel(ctx context.Context, filename string, file io.Reader) (map[string]any, error) {
	return c.uploadModel(ctx, "/ollama/models/upload", filename, file)
}

// UploadModelWithURL uploads an Ollama model file to a specific URL index.
func (c *Client) UploadModelWithURL(ctx context.Context, urlIdx, filename string, file io.Reader) (map[string]any, error) {
	path := c.buildURL("/ollama/models/upload/{url_idx}", map[string]string{"url_idx": urlIdx})
	return c.uploadModel(ctx, path, filename, file)
}

func (c *Client) uploadModel(ctx context.Context, path, filename string, file io.Reader) (map[string]any, error) {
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

	var result map[string]any
	if err := c.doMultipart(ctx, http.MethodPost, path, &buf, w.FormDataContentType(), &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateOpenAIChatCompletion sends an OpenAI-compatible chat completion request via Ollama.
func (c *Client) GenerateOpenAIChatCompletion(ctx context.Context, body json.RawMessage) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/v1/chat/completions", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateOpenAIChatCompletionWithURL sends an OpenAI-compatible chat completion to a specific URL index.
func (c *Client) GenerateOpenAIChatCompletionWithURL(ctx context.Context, urlIdx string, body json.RawMessage) (map[string]any, error) {
	path := c.buildURL("/ollama/v1/chat/completions/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateOpenAICompletion sends an OpenAI-compatible completion request via Ollama.
func (c *Client) GenerateOpenAICompletion(ctx context.Context, body json.RawMessage) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/v1/completions", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateOpenAICompletionWithURL sends an OpenAI-compatible completion to a specific URL index.
func (c *Client) GenerateOpenAICompletionWithURL(ctx context.Context, urlIdx string, body json.RawMessage) (map[string]any, error) {
	path := c.buildURL("/ollama/v1/completions/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateAnthropicMessages sends an Anthropic-compatible messages request via Ollama.
func (c *Client) GenerateAnthropicMessages(ctx context.Context, body json.RawMessage) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/v1/messages", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateAnthropicMessagesWithURL sends an Anthropic-compatible messages request to a specific URL index.
func (c *Client) GenerateAnthropicMessagesWithURL(ctx context.Context, urlIdx string, body json.RawMessage) (map[string]any, error) {
	path := c.buildURL("/ollama/v1/messages/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetOpenAIModels returns the list of OpenAI-compatible models via Ollama.
func (c *Client) GetOpenAIModels(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/ollama/v1/models", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetOpenAIModelsWithURL returns the list of OpenAI-compatible models on a specific URL index.
func (c *Client) GetOpenAIModelsWithURL(ctx context.Context, urlIdx string) (map[string]any, error) {
	path := c.buildURL("/ollama/v1/models/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateResponses sends an OpenAI-compatible responses request via Ollama.
func (c *Client) GenerateResponses(ctx context.Context, form gen.OpenWebuiRoutersOllamaResponsesForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/v1/responses", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateResponsesWithURL sends an OpenAI-compatible responses request to a specific URL index.
func (c *Client) GenerateResponsesWithURL(ctx context.Context, urlIdx string, form gen.OpenWebuiRoutersOllamaResponsesForm) (map[string]any, error) {
	path := c.buildURL("/ollama/v1/responses/{url_idx}", map[string]string{"url_idx": urlIdx})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// VerifyConnection verifies the Ollama connection using the provided config.
func (c *Client) VerifyConnection(ctx context.Context, form gen.OpenWebuiRoutersOllamaConnectionVerificationForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/ollama/verify", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}
