package client

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// GetAudioConfig returns the audio configuration.
func (c *Client) GetAudioConfig(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/audio/config", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateAudioConfig updates the audio configuration.
func (c *Client) UpdateAudioConfig(ctx context.Context, form *gen.AudioConfigUpdateForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/audio/config/update", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Speech generates speech (TTS) from text.
func (c *Client) Speech(ctx context.Context, body map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/audio/speech", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// TranscribeAudio transcribes audio using multipart/form-data.
func (c *Client) TranscribeAudio(ctx context.Context, filename string, file io.Reader, language string) (map[string]any, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	if language != "" {
		if err := w.WriteField("language", language); err != nil {
			return nil, fmt.Errorf("write language field: %w", err)
		}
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
	if err := c.doMultipart(ctx, http.MethodPost, "/api/v1/audio/transcriptions", &buf, w.FormDataContentType(), &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAudioModels returns the available audio models.
func (c *Client) GetAudioModels(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/audio/models", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAudioVoices returns the available TTS voices.
func (c *Client) GetAudioVoices(ctx context.Context) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/audio/voices", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
