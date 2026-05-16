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

func TestListAutomations(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/automations/list" {
			t.Errorf("path = %s, want /api/v1/automations/list", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]gen.AutomationResponse{
			{Id: "auto-1", Name: "Daily Report", IsActive: true, CreatedAt: 100, UpdatedAt: 100, UserId: "u1"},
			{Id: "auto-2", Name: "Cleanup", IsActive: false, CreatedAt: 200, UpdatedAt: 200, UserId: "u2"},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListAutomations(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("got %d items, want 2", len(result))
	}
	if result[0].Id != "auto-1" || result[0].Name != "Daily Report" {
		t.Errorf("result[0] = %+v, want Id=auto-1 Name=Daily Report", result[0])
	}
	if result[1].Id != "auto-2" || result[1].Name != "Cleanup" {
		t.Errorf("result[1] = %+v, want Id=auto-2 Name=Cleanup", result[1])
	}
}

func TestCreateAutomation(t *testing.T) {
	t.Parallel()

	var gotMethod string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"id": "auto-new", "name": "New Auto"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.AutomationForm{
		Name: "New Auto",
		Data: gen.AutomationData{ModelId: "m1", Prompt: "run", Rrule: "daily"},
	}
	result, err := c.CreateAutomation(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if !strings.Contains(string(gotBody), `"name":"New Auto"`) {
		t.Errorf("body = %q, want name field", string(gotBody))
	}
	if result["id"] != "auto-new" {
		t.Errorf("result[id] = %v, want auto-new", result["id"])
	}
}

func TestGetAutomation(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if !strings.HasSuffix(r.URL.Path, "/auto-99") {
			t.Errorf("path = %s, want suffix /auto-99", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.AutomationResponse{Id: "auto-99", Name: "Specific", IsActive: true, CreatedAt: 300, UpdatedAt: 300, UserId: "u3"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetAutomation(context.Background(), "auto-99")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Id != "auto-99" || result.Name != "Specific" {
		t.Errorf("result = %+v, want Id=auto-99 Name=Specific", result)
	}
}

func TestUpdateAutomation(t *testing.T) {
	t.Parallel()

	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		if !strings.Contains(r.URL.Path, "/auto-up/update") {
			t.Errorf("path = %s, want /auto-up/update", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"id": "auto-up", "name": "Updated"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.AutomationForm{Name: "Updated", Data: gen.AutomationData{ModelId: "m1", Prompt: "run", Rrule: "daily"}}
	result, err := c.UpdateAutomation(context.Background(), "auto-up", form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if result["id"] != "auto-up" {
		t.Errorf("result[id] = %v, want auto-up", result["id"])
	}
}

func TestToggleAutomation(t *testing.T) {
	t.Parallel()

	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		if !strings.Contains(r.URL.Path, "/auto-t/toggle") {
			t.Errorf("path = %s, want /auto-t/toggle", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"is_active": true})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ToggleAutomation(context.Background(), "auto-t")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if result["is_active"] != true {
		t.Errorf("result[is_active] = %v, want true", result["is_active"])
	}
}

func TestRunAutomation(t *testing.T) {
	t.Parallel()

	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		if !strings.Contains(r.URL.Path, "/auto-run/run") {
			t.Errorf("path = %s, want /auto-run/run", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "started"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.RunAutomation(context.Background(), "auto-run")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if result["status"] != "started" {
		t.Errorf("result[status] = %v, want started", result["status"])
	}
}

func TestDeleteAutomation(t *testing.T) {
	t.Parallel()

	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		if !strings.Contains(r.URL.Path, "/auto-del/delete") {
			t.Errorf("path = %s, want /auto-del/delete", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`true`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.DeleteAutomation(context.Background(), "auto-del")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %s, want DELETE", gotMethod)
	}
	if result != true {
		t.Errorf("result = %v, want true", result)
	}
}

func TestGetAutomationRuns(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if !strings.Contains(r.URL.Path, "/auto-runs/runs") {
			t.Errorf("path = %s, want /auto-runs/runs", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]gen.AutomationRunModel{
			{Id: "run-1", AutomationId: "auto-runs", Status: "completed", CreatedAt: 400},
			{Id: "run-2", AutomationId: "auto-runs", Status: "failed", CreatedAt: 500},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetAutomationRuns(context.Background(), "auto-runs")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("got %d runs, want 2", len(result))
	}
	if result[0].Id != "run-1" || result[0].Status != "completed" {
		t.Errorf("result[0] = %+v, want Id=run-1 Status=completed", result[0])
	}
}

func TestListAutomationsHTTPError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.ListAutomations(context.Background())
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
