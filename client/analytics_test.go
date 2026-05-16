package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

func TestGetAnalyticsModels(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotQuery string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.ModelAnalyticsResponse{
			Models: []gen.ModelAnalyticsEntry{
				{ModelId: "gpt-4", Count: 42},
			},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetAnalyticsModels(context.Background(), AnalyticsOptions{
		StartDate: "2025-01-01",
		EndDate:   "2025-12-31",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/analytics/models" {
		t.Errorf("path = %q, want /api/v1/analytics/models", gotPath)
	}
	if !strings.Contains(gotQuery, "start_date=2025-01-01") {
		t.Errorf("query = %q, want start_date param", gotQuery)
	}
	if !strings.Contains(gotQuery, "end_date=2025-12-31") {
		t.Errorf("query = %q, want end_date param", gotQuery)
	}
	if len(result.Models) != 1 {
		t.Fatalf("len(Models) = %d, want 1", len(result.Models))
	}
	if result.Models[0].ModelId != "gpt-4" {
		t.Errorf("ModelId = %q, want gpt-4", result.Models[0].ModelId)
	}
	if result.Models[0].Count != 42 {
		t.Errorf("Count = %d, want 42", result.Models[0].Count)
	}
}

func TestGetAnalyticsSummary(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotQuery string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.SummaryResponse{
			TotalChats:    100,
			TotalMessages: 500,
			TotalModels:   10,
			TotalUsers:    25,
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetAnalyticsSummary(context.Background(), AnalyticsOptions{
		Days: 7,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/analytics/summary" {
		t.Errorf("path = %q, want /api/v1/analytics/summary", gotPath)
	}
	if !strings.Contains(gotQuery, "days=7") {
		t.Errorf("query = %q, want days=7", gotQuery)
	}
	if result.TotalChats != 100 {
		t.Errorf("TotalChats = %d, want 100", result.TotalChats)
	}
	if result.TotalMessages != 500 {
		t.Errorf("TotalMessages = %d, want 500", result.TotalMessages)
	}
	if result.TotalModels != 10 {
		t.Errorf("TotalModels = %d, want 10", result.TotalModels)
	}
	if result.TotalUsers != 25 {
		t.Errorf("TotalUsers = %d, want 25", result.TotalUsers)
	}
}

func TestGetAnalyticsModelsHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetAnalyticsModels(context.Background(), AnalyticsOptions{})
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
