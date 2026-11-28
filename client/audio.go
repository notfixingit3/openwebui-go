package client

import (
	"context"
	"io"
	"net/http"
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
func (c *Client) UpdateAudioConfig(ctx context.Context, form *AudioConfigUpdateForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/audio/config/update", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Speech generates speech audio bytes (TTS) from text.
func (c *Client) Speech(ctx context.Context, body map[string]any) ([]byte, error) {
	return c.doBytes(ctx, http.MethodPost, "/api/v1/audio/speech", nil, body)
}

// TranscribeAudio streams audio for transcription using multipart/form-data.
func (c *Client) TranscribeAudio(ctx context.Context, filename string, file io.Reader, language string) (map[string]any, error) {
	var extra map[string]string
	if language != "" {
		extra = map[string]string{"language": language}
	}
	var result map[string]any
	if err := c.doMultipartUpload(ctx, http.MethodPost, "/api/v1/audio/transcriptions", nil, "file", filename, file, extra, &result); err != nil {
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
