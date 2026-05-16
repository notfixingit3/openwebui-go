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

func TestListGroups(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if !strings.HasSuffix(r.URL.Path, "/api/v1/groups/") {
			t.Errorf("path = %q, want suffix /api/v1/groups/", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id":"g1","name":"Admins","description":"Admin group","user_id":"u1","created_at":100,"updated_at":200}]`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	groups, err := c.ListGroups(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(groups) != 1 {
		t.Fatalf("got %d groups, want 1", len(groups))
	}
	if groups[0].Id != "g1" || groups[0].Name != "Admins" {
		t.Errorf("group = %+v", groups[0])
	}
}

func TestCreateGroup(t *testing.T) {
	t.Parallel()
	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		r.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"g-new","name":"TestGroup"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := gen.GroupForm{Name: "TestGroup", Description: "A test group"}
	result, err := c.CreateGroup(context.Background(), &form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if !strings.HasSuffix(gotPath, "/api/v1/groups/create") {
		t.Errorf("path = %q, want suffix /api/v1/groups/create", gotPath)
	}
	var bodyMap map[string]any
	if err := json.Unmarshal(gotBody, &bodyMap); err != nil {
		t.Fatalf("invalid JSON body: %v", err)
	}
	if bodyMap["name"] != "TestGroup" {
		t.Errorf("body name = %v, want TestGroup", bodyMap["name"])
	}
	if bodyMap["description"] != "A test group" {
		t.Errorf("body description = %v, want A test group", bodyMap["description"])
	}
	if result["id"] != "g-new" {
		t.Errorf("result id = %v, want g-new", result["id"])
	}
}

func TestGetGroup(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if !strings.Contains(r.URL.Path, "/api/v1/groups/id/g-42") {
			t.Errorf("path = %q, want to contain /api/v1/groups/id/g-42", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"g-42","name":"FoundGroup","description":"Found","user_id":"u1","created_at":100,"updated_at":200}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	group, err := c.GetGroup(context.Background(), "g-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if group.Id != "g-42" || group.Name != "FoundGroup" {
		t.Errorf("group = %+v", group)
	}
}

func TestGetGroupInfo(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if !strings.Contains(r.URL.Path, "/api/v1/groups/id/g-42/info") {
			t.Errorf("path = %q, want to contain /api/v1/groups/id/g-42/info", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"g-42","name":"InfoGroup"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	info, err := c.GetGroupInfo(context.Background(), "g-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info["id"] != "g-42" {
		t.Errorf("info id = %v, want g-42", info["id"])
	}
}

func TestExportGroup(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if !strings.Contains(r.URL.Path, "/api/v1/groups/id/g-42/export") {
			t.Errorf("path = %q, want to contain /api/v1/groups/id/g-42/export", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"name":"ExportedGroup"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	export, err := c.ExportGroup(context.Background(), "g-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if export["name"] != "ExportedGroup" {
		t.Errorf("export name = %v, want ExportedGroup", export["name"])
	}
}

func TestGetGroupUsers(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want %q", r.Method, http.MethodPost)
		}
		if !strings.Contains(r.URL.Path, "/api/v1/groups/id/g-42/users") {
			t.Errorf("path = %q, want to contain /api/v1/groups/id/g-42/users", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id":"u1","name":"Alice","email":"a@b.com","role":"admin"}]`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	users, err := c.GetGroupUsers(context.Background(), "g-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(users) != 1 {
		t.Fatalf("got %d users, want 1", len(users))
	}
	if users[0].Id != "u1" || users[0].Name != "Alice" {
		t.Errorf("user = %+v", users[0])
	}
}

func TestUpdateGroup(t *testing.T) {
	t.Parallel()
	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		r.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := gen.GroupUpdateForm{Name: "UpdatedGroup", Description: "Updated"}
	result, err := c.UpdateGroup(context.Background(), "g-42", &form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if !strings.Contains(gotPath, "/api/v1/groups/id/g-42/update") {
		t.Errorf("path = %q, want to contain /api/v1/groups/id/g-42/update", gotPath)
	}
	var bodyMap map[string]any
	if err := json.Unmarshal(gotBody, &bodyMap); err != nil {
		t.Fatalf("invalid JSON body: %v", err)
	}
	if bodyMap["name"] != "UpdatedGroup" {
		t.Errorf("body name = %v, want UpdatedGroup", bodyMap["name"])
	}
	if bodyMap["description"] != "Updated" {
		t.Errorf("body description = %v, want Updated", bodyMap["description"])
	}
	if result["ok"] != true {
		t.Errorf("result ok = %v", result["ok"])
	}
}

func TestAddGroupUsers(t *testing.T) {
	t.Parallel()
	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		r.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	userIds := []string{"u1", "u2"}
	form := gen.UserIdsForm{UserIds: &userIds}
	result, err := c.AddGroupUsers(context.Background(), "g-42", &form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if !strings.Contains(gotPath, "/api/v1/groups/id/g-42/users/add") {
		t.Errorf("path = %q, want to contain /api/v1/groups/id/g-42/users/add", gotPath)
	}
	var bodyMap map[string]any
	if err := json.Unmarshal(gotBody, &bodyMap); err != nil {
		t.Fatalf("invalid JSON body: %v", err)
	}
	ids, ok := bodyMap["user_ids"].([]any)
	if !ok || len(ids) != 2 {
		t.Errorf("body user_ids = %v, want [u1, u2]", bodyMap["user_ids"])
	}
	if result["ok"] != true {
		t.Errorf("result ok = %v", result["ok"])
	}
}

func TestRemoveGroupUsers(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want %q", r.Method, http.MethodPost)
		}
		if !strings.Contains(r.URL.Path, "/api/v1/groups/id/g-42/users/remove") {
			t.Errorf("path = %q, want to contain /api/v1/groups/id/g-42/users/remove", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	userIds := []string{"u1"}
	form := gen.UserIdsForm{UserIds: &userIds}
	result, err := c.RemoveGroupUsers(context.Background(), "g-42", &form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["ok"] != true {
		t.Errorf("result ok = %v", result["ok"])
	}
}

func TestDeleteGroup(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %q, want %q", r.Method, http.MethodDelete)
		}
		if !strings.Contains(r.URL.Path, "/api/v1/groups/id/g-42/delete") {
			t.Errorf("path = %q, want to contain /api/v1/groups/id/g-42/delete", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`true`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	deleted, err := c.DeleteGroup(context.Background(), "g-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !deleted {
		t.Errorf("deleted = false, want true")
	}
}

func TestListGroupsHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.ListGroups(context.Background())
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
