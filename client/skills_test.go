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

func TestListSkills(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotMethod string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]gen.SkillUserResponse{
			{
				Id:   "skill-1",
				Name: "My Skill",
				Meta: gen.SkillMeta{},
			},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListSkills(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/skills/" {
		t.Errorf("path = %q, want /api/v1/skills/", gotPath)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if len(result) != 1 {
		t.Fatalf("len(result) = %d, want 1", len(result))
	}
	if result[0].Id != "skill-1" {
		t.Errorf("Id = %q, want skill-1", result[0].Id)
	}
	if result[0].Name != "My Skill" {
		t.Errorf("Name = %q, want My Skill", result[0].Name)
	}
}

func TestCreateSkill(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotMethod string
	var gotBody []byte

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"id": "new-skill-1", "name": "New Skill"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.SkillForm{
		Id:      "new-skill-1",
		Name:    "New Skill",
		Content: "print('hello')",
	}
	result, err := c.CreateSkill(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/skills/create" {
		t.Errorf("path = %q, want /api/v1/skills/create", gotPath)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if !strings.Contains(string(gotBody), `"id":"new-skill-1"`) {
		t.Errorf("body = %q, missing id field", string(gotBody))
	}
	if !strings.Contains(string(gotBody), `"name":"New Skill"`) {
		t.Errorf("body = %q, missing name field", string(gotBody))
	}
	if result["id"] != "new-skill-1" {
		t.Errorf("result[id] = %v, want new-skill-1", result["id"])
	}
	if result["name"] != "New Skill" {
		t.Errorf("result[name] = %v, want New Skill", result["name"])
	}
}

func TestToggleSkill(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotMethod string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"success": true})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ToggleSkill(context.Background(), "skill-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/skills/id/skill-42/toggle" {
		t.Errorf("path = %q, want /api/v1/skills/id/skill-42/toggle", gotPath)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if result["success"] != true {
		t.Errorf("result[success] = %v, want true", result["success"])
	}
}

func TestListSkillsHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.ListSkills(context.Background())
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
