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

func TestGetLeaderboard(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/evaluations/leaderboard" {
			t.Errorf("path = %s, want /api/v1/evaluations/leaderboard", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.LeaderboardResponse{
			Entries: []gen.LeaderboardEntry{
				{ModelId: "model-1", Rating: 5, Count: 10, Won: 7, Lost: 3},
			},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetLeaderboard(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(result.Entries))
	}
	if result.Entries[0].ModelId != "model-1" {
		t.Errorf("ModelId = %s, want model-1", result.Entries[0].ModelId)
	}
	if result.Entries[0].Rating != 5 {
		t.Errorf("Rating = %d, want 5", result.Entries[0].Rating)
	}
}

func TestCreateFeedback(t *testing.T) {
	t.Parallel()

	var gotMethod string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		if r.URL.Path != "/api/v1/evaluations/feedback" {
			t.Errorf("path = %s, want /api/v1/evaluations/feedback", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.FeedbackModel{
			Id:        "fb-1",
			Type:      "rating",
			UserId:    "user-1",
			CreatedAt: 1000,
			UpdatedAt: 1000,
			Version:   1,
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.FeedbackForm{
		Type: "rating",
		Data: &gen.RatingData{
			ModelId: stringPtr("model-1"),
			Rating:  json.RawMessage(`5`),
		},
	}
	result, err := c.CreateFeedback(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if !strings.Contains(string(gotBody), `"type":"rating"`) {
		t.Errorf("body = %q, want type field", string(gotBody))
	}
	if result.Id != "fb-1" {
		t.Errorf("Id = %s, want fb-1", result.Id)
	}
	if result.Type != "rating" {
		t.Errorf("Type = %s, want rating", result.Type)
	}
}

func TestGetEvaluationConfig(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/evaluations/config" {
			t.Errorf("path = %s, want /api/v1/evaluations/config", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"enabled":true,"arena_models":["m1","m2"]}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetEvaluationConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["enabled"] != true {
		t.Errorf("enabled = %v, want true", result["enabled"])
	}
}

func TestGetLeaderboardHTTPError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"forbidden"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetLeaderboard(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	he, ok := err.(*HTTPError)
	if !ok {
		t.Fatalf("expected *HTTPError, got %T", err)
	}
	if he.StatusCode != http.StatusForbidden {
		t.Errorf("StatusCode = %d, want %d", he.StatusCode, http.StatusForbidden)
	}
}
