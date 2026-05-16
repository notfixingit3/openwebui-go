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

func TestListKnowledge(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.KnowledgeAccessListResponse{
			Items: []gen.KnowledgeAccessResponse{
				{Id: "k1", Name: "Test Knowledge", Description: "desc", CreatedAt: 100, UpdatedAt: 100, UserId: "u1"},
			},
			Total: 1,
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListKnowledge(context.Background(), ListKnowledgeOptions{Page: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if gotPath != "/api/v1/knowledge/" {
		t.Errorf("path = %s, want /api/v1/knowledge/", gotPath)
	}
	if result.Total != 1 {
		t.Errorf("total = %d, want 1", result.Total)
	}
	if len(result.Items) != 1 {
		t.Fatalf("len(items) = %d, want 1", len(result.Items))
	}
	if result.Items[0].Id != "k1" {
		t.Errorf("item[0].Id = %q, want %q", result.Items[0].Id, "k1")
	}
	if result.Items[0].Name != "Test Knowledge" {
		t.Errorf("item[0].Name = %q, want %q", result.Items[0].Name, "Test Knowledge")
	}
}

func TestCreateKnowledge(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"id": "new-kb", "status": "created"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.KnowledgeForm{Name: "My KB", Description: "Knowledge base description"}
	result, err := c.CreateKnowledge(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if gotPath != "/api/v1/knowledge/create" {
		t.Errorf("path = %s, want /api/v1/knowledge/create", gotPath)
	}
	if !strings.Contains(string(gotBody), `"name":"My KB"`) {
		t.Errorf("body = %q, want name field", string(gotBody))
	}
	if !strings.Contains(string(gotBody), `"description":"Knowledge base description"`) {
		t.Errorf("body = %q, want description field", string(gotBody))
	}
	if result["id"] != "new-kb" {
		t.Errorf("result[id] = %v, want new-kb", result["id"])
	}
}

func TestSearchKnowledge(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath, gotRawQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotRawQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.KnowledgeAccessListResponse{
			Items: []gen.KnowledgeAccessResponse{
				{Id: "k2", Name: "Found", Description: "match", CreatedAt: 200, UpdatedAt: 200, UserId: "u1"},
			},
			Total: 1,
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.SearchKnowledge(context.Background(), SearchKnowledgeOptions{
		Query:      "test",
		ViewOption: "all",
		Page:       2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if gotPath != "/api/v1/knowledge/search" {
		t.Errorf("path = %s, want /api/v1/knowledge/search", gotPath)
	}
	if !strings.Contains(gotRawQuery, "query=test") {
		t.Errorf("query = %q, want query=test", gotRawQuery)
	}
	if !strings.Contains(gotRawQuery, "view_option=all") {
		t.Errorf("query = %q, want view_option=all", gotRawQuery)
	}
	if !strings.Contains(gotRawQuery, "page=2") {
		t.Errorf("query = %q, want page=2", gotRawQuery)
	}
	if result.Total != 1 {
		t.Errorf("total = %d, want 1", result.Total)
	}
}

func TestGetKnowledgeError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetKnowledge(context.Background(), "kb-missing")
	if err == nil {
		t.Fatal("expected HTTPError, got nil")
	}

	he, ok := err.(*HTTPError)
	if !ok {
		t.Fatalf("expected *HTTPError, got %T", err)
	}
	if he.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, want %d", he.StatusCode, http.StatusNotFound)
	}
	if string(he.Body) != `{"error":"not found"}` {
		t.Errorf("Body = %s, want %s", he.Body, `{"error":"not found"}`)
	}
}
