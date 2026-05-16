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

func TestListFunctions(t *testing.T) {
	t.Parallel()

	var gotPath, gotMethod string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]gen.FunctionResponse{
			{
				Id:   "func-1",
				Name: "My Function",
			},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListFunctions(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/functions/" {
		t.Errorf("path = %q, want /api/v1/functions/", gotPath)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if len(result) != 1 {
		t.Fatalf("len(result) = %d, want 1", len(result))
	}
	if result[0].Id != "func-1" {
		t.Errorf("Id = %q, want func-1", result[0].Id)
	}
	if result[0].Name != "My Function" {
		t.Errorf("Name = %q, want My Function", result[0].Name)
	}
}

func TestToggleFunction(t *testing.T) {
	t.Parallel()

	var gotPath, gotMethod string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"success": true})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ToggleFunction(context.Background(), "func-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/functions/id/func-42/toggle" {
		t.Errorf("path = %q, want /api/v1/functions/id/func-42/toggle", gotPath)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if result["success"] != true {
		t.Errorf("result[success] = %v, want true", result["success"])
	}
}

func TestGetFunctionValves(t *testing.T) {
	t.Parallel()

	var gotPath, gotMethod string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"max_tokens": 100})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetFunctionValves(context.Background(), "func-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/functions/id/func-42/valves" {
		t.Errorf("path = %q, want /api/v1/functions/id/func-42/valves", gotPath)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if result["max_tokens"] != float64(100) {
		t.Errorf("max_tokens = %v, want 100", result["max_tokens"])
	}
}

func TestLoadFunctionFromURL(t *testing.T) {
	t.Parallel()

	var gotPath, gotMethod string
	var gotBody []byte

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"id": "func-99", "name": "Loaded Function"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.LoadUrlForm{Url: "https://example.com/function.py"}
	result, err := c.LoadFunctionFromURL(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/functions/load/url" {
		t.Errorf("path = %q, want /api/v1/functions/load/url", gotPath)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if !strings.Contains(string(gotBody), `"url":"https://example.com/function.py"`) {
		t.Errorf("body = %q, missing url field", string(gotBody))
	}
	if result["id"] != "func-99" {
		t.Errorf("result[id] = %v, want func-99", result["id"])
	}
	if result["name"] != "Loaded Function" {
		t.Errorf("result[name] = %v, want Loaded Function", result["name"])
	}
}

func TestListFunctionsHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.ListFunctions(context.Background())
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
