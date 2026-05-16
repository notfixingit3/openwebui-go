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

func TestListTools(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/tools/" {
			t.Errorf("path = %s, want /api/v1/tools/", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]gen.ToolUserResponse{
			{Id: "tool-1", Name: "Calculator", CreatedAt: 100, UpdatedAt: 100, UserId: "u1"},
			{Id: "tool-2", Name: "Search", CreatedAt: 200, UpdatedAt: 200, UserId: "u2"},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListTools(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("got %d items, want 2", len(result))
	}
	if result[0].Id != "tool-1" || result[0].Name != "Calculator" {
		t.Errorf("result[0] = %+v, want Id=tool-1 Name=Calculator", result[0])
	}
	if result[1].Id != "tool-2" || result[1].Name != "Search" {
		t.Errorf("result[1] = %+v, want Id=tool-2 Name=Search", result[1])
	}
}

func TestCreateTool(t *testing.T) {
	t.Parallel()

	var gotMethod string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		if r.URL.Path != "/api/v1/tools/create" {
			t.Errorf("path = %s, want /api/v1/tools/create", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"tool-new","name":"Scraper"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.ToolForm{
		Name:    "Scraper",
		Content: "def scrape(): pass",
		Id:      "tool-new",
		Meta:    gen.ToolMeta{Description: stringPtr("A scraper tool")},
	}
	result, err := c.CreateTool(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if !strings.Contains(string(gotBody), `"name":"Scraper"`) {
		t.Errorf("body = %q, want name field", string(gotBody))
	}
	if result["id"] != "tool-new" {
		t.Errorf("result[id] = %v, want tool-new", result["id"])
	}
}

func TestGetToolValves(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if !strings.HasSuffix(r.URL.Path, "/api/v1/tools/id/tool-99/valves") {
			t.Errorf("path = %s, want suffix /api/v1/tools/id/tool-99/valves", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"timeout":30,"retries":3}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetToolValves(context.Background(), "tool-99")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["timeout"] != float64(30) {
		t.Errorf("timeout = %v, want 30", result["timeout"])
	}
	if result["retries"] != float64(3) {
		t.Errorf("retries = %v, want 3", result["retries"])
	}
}

func TestListToolsHTTPError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.ListTools(context.Background())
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
