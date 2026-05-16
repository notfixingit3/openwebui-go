package client

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

func TestListRAGConfig(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"CHUNK_SIZE":512}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListRAGConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if gotPath != "/api/v1/retrieval/config" {
		t.Errorf("path = %s, want /api/v1/retrieval/config", gotPath)
	}
	if result == nil {
		t.Fatal("result is nil")
	}
	if result.CHUNKSIZE == nil || *result.CHUNKSIZE != 512 {
		t.Errorf("CHUNK_SIZE = %v, want 512", result.CHUNKSIZE)
	}
}

func TestProcessFile(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		contentType := r.Header.Get("Content-Type")
		if !strings.Contains(contentType, "application/json") {
			t.Errorf("Content-Type = %q, want application/json", contentType)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"processed"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.ProcessFileForm{FileId: "file-1"}
	result, err := c.ProcessFile(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if gotPath != "/api/v1/retrieval/process/file" {
		t.Errorf("path = %s, want /api/v1/retrieval/process/file", gotPath)
	}
	if !strings.Contains(string(gotBody), `"file_id":"file-1"`) {
		t.Errorf("body = %q, want file_id field", string(gotBody))
	}
	if result["status"] != "processed" {
		t.Errorf("result[status] = %v, want processed", result["status"])
	}
}

func TestQueryCollection(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"results":["doc1","doc2"]}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.QueryCollectionsForm{
		CollectionNames: []string{"col1", "col2"},
		Query:           "test query",
	}
	result, err := c.QueryCollection(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if gotPath != "/api/v1/retrieval/query/collection" {
		t.Errorf("path = %s, want /api/v1/retrieval/query/collection", gotPath)
	}
	if !strings.Contains(string(gotBody), `"collection_names":["col1","col2"]`) {
		t.Errorf("body = %q, want collection_names field", string(gotBody))
	}
	if !strings.Contains(string(gotBody), `"query":"test query"`) {
		t.Errorf("body = %q, want query field", string(gotBody))
	}
	if result["results"] == nil {
		t.Errorf("result[results] is nil, want results array")
	}
}

func TestGetEmbeddings(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"embeddings":[[0.1,0.2,0.3]]}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetEmbeddings(context.Background(), "hello world")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if !strings.Contains(gotPath, "/api/v1/retrieval/ef/") {
		t.Errorf("path = %s, want to contain /api/v1/retrieval/ef/", gotPath)
	}
	if result["embeddings"] == nil {
		t.Errorf("result[embeddings] is nil, want embeddings array")
	}
}

func TestListRAGConfigHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.ListRAGConfig(context.Background())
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
