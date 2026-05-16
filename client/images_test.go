package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

func TestGetImagesConfig(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.ImagesConfig{
			ENABLEIMAGEGENERATION: true,
			IMAGEGENERATIONENGINE: "openai",
			IMAGEGENERATIONMODEL:  "dall-e-3",
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetImagesConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if gotPath != "/api/v1/images/config" {
		t.Errorf("path = %s, want /api/v1/images/config", gotPath)
	}
	if !result.ENABLEIMAGEGENERATION {
		t.Errorf("ENABLEIMAGEGENERATION = false, want true")
	}
	if result.IMAGEGENERATIONMODEL != "dall-e-3" {
		t.Errorf("IMAGEGENERATIONMODEL = %q, want dall-e-3", result.IMAGEGENERATIONMODEL)
	}
}

func TestUpdateImagesConfig(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "updated"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.ImagesConfig{
		ENABLEIMAGEGENERATION: true,
		IMAGEGENERATIONMODEL:  "stable-diffusion",
	}
	result, err := c.UpdateImagesConfig(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if gotPath != "/api/v1/images/config/update" {
		t.Errorf("path = %s, want /api/v1/images/config/update", gotPath)
	}
	if !strings.Contains(string(gotBody), `"ENABLE_IMAGE_GENERATION":true`) {
		t.Errorf("body = %q, want IMAGE_GENERATION field", string(gotBody))
	}
	if result["status"] != "updated" {
		t.Errorf("result[status] = %v, want updated", result["status"])
	}
}

func TestVerifyImageURL(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"valid": true})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.VerifyImageURL(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if gotPath != "/api/v1/images/config/url/verify" {
		t.Errorf("path = %s, want /api/v1/images/config/url/verify", gotPath)
	}
	if result["valid"] != true {
		t.Errorf("result[valid] = %v, want true", result["valid"])
	}
}

func TestGetImageModels(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"models": []string{"dall-e-3", "stable-diffusion"}})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetImageModels(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if gotPath != "/api/v1/images/models" {
		t.Errorf("path = %s, want /api/v1/images/models", gotPath)
	}
	if result["models"] == nil {
		t.Errorf("result[\"models\"] is nil, want models array")
	}
}

func TestGenerateImages(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"url": "https://example.com/image.png"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	model := "dall-e-3"
	form := &gen.CreateImageForm{
		Prompt: "a cat",
		Model:  &model,
	}
	result, err := c.GenerateImages(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if gotPath != "/api/v1/images/generations" {
		t.Errorf("path = %s, want /api/v1/images/generations", gotPath)
	}
	if !strings.Contains(string(gotBody), `"prompt":"a cat"`) {
		t.Errorf("body = %q, want prompt field", string(gotBody))
	}
	if result["url"] != "https://example.com/image.png" {
		t.Errorf("result[url] = %v, want https://example.com/image.png", result["url"])
	}
}

func TestEditImage(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"url": "https://example.com/edited.png"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.BodyImageEditsApiV1ImagesEditPost{
		FormData: gen.EditImageForm{
			Prompt: "make it blue",
			Image:  json.RawMessage(`"data:image/png;base64,abc"`),
		},
	}
	result, err := c.EditImage(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if gotPath != "/api/v1/images/edit" {
		t.Errorf("path = %s, want /api/v1/images/edit", gotPath)
	}
	if !strings.Contains(string(gotBody), `"prompt":"make it blue"`) {
		t.Errorf("body = %q, want prompt field", string(gotBody))
	}
	if result["url"] != "https://example.com/edited.png" {
		t.Errorf("result[url] = %v, want https://example.com/edited.png", result["url"])
	}
}

func TestGetImagesConfigHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetImagesConfig(context.Background())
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
