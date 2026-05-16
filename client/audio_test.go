package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetAudioConfig(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if !strings.HasSuffix(r.URL.Path, "/api/v1/audio/config") {
			t.Errorf("path = %q, want suffix /api/v1/audio/config", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"stt_engine":"whisper","tts_engine":"edge"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	cfg, err := c.GetAudioConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg["stt_engine"] != "whisper" {
		t.Errorf("stt_engine = %v, want whisper", cfg["stt_engine"])
	}
	if cfg["tts_engine"] != "edge" {
		t.Errorf("tts_engine = %v, want edge", cfg["tts_engine"])
	}
}

func TestGetAudioModels(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if !strings.HasSuffix(r.URL.Path, "/api/v1/audio/models") {
			t.Errorf("path = %q, want suffix /api/v1/audio/models", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"models":[{"id":"whisper-1","name":"Whisper"}]}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetAudioModels(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["models"] == nil {
		t.Errorf("result models is nil")
	}
}

func TestGetAudioVoices(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if !strings.HasSuffix(r.URL.Path, "/api/v1/audio/voices") {
			t.Errorf("path = %q, want suffix /api/v1/audio/voices", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"voices":["en-US-JennyNeural"]}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetAudioVoices(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["voices"] == nil {
		t.Errorf("result voices is nil")
	}
}

func TestSpeech(t *testing.T) {
	t.Parallel()
	var gotMethod, gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"audio_url":"https://example.com/audio.wav"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	body := map[string]any{"input": "Hello world", "voice": "alloy"}
	result, err := c.Speech(context.Background(), body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if !strings.HasSuffix(gotPath, "/api/v1/audio/speech") {
		t.Errorf("path = %q, want suffix /api/v1/audio/speech", gotPath)
	}
	if result["audio_url"] != "https://example.com/audio.wav" {
		t.Errorf("audio_url = %v, want https://example.com/audio.wav", result["audio_url"])
	}
}

func TestTranscribeAudio(t *testing.T) {
	t.Parallel()
	var gotContentType string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want %q", r.Method, http.MethodPost)
		}
		if !strings.HasSuffix(r.URL.Path, "/api/v1/audio/transcriptions") {
			t.Errorf("path = %q, want suffix /api/v1/audio/transcriptions", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"text":"hello world"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.TranscribeAudio(context.Background(), "test.wav", strings.NewReader("fake audio data"), "en")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(gotContentType, "multipart/form-data") {
		t.Errorf("Content-Type = %q, want multipart/form-data prefix", gotContentType)
	}
	if result["text"] != "hello world" {
		t.Errorf("text = %v, want hello world", result["text"])
	}
}

func TestGetAudioConfigHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetAudioConfig(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	he, ok := err.(*HTTPError)
	if !ok {
		t.Fatalf("expected *HTTPError, got %T", err)
	}
	if he.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, want %d", he.StatusCode, http.StatusNotFound)
	}
}
