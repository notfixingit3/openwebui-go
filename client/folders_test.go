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

func TestGetFolders(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if r.URL.Path != "/api/v1/folders/" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/api/v1/folders/")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id":"f1","name":"My Folder","created_at":1000,"updated_at":1000,"user_id":"u1"}]`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	folders, err := c.GetFolders(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(folders) != 1 {
		t.Fatalf("len(folders) = %d, want 1", len(folders))
	}
	if folders[0].Id != "f1" {
		t.Errorf("Id = %q, want %q", folders[0].Id, "f1")
	}
	if folders[0].Name != "My Folder" {
		t.Errorf("Name = %q, want %q", folders[0].Name, "My Folder")
	}
}

func TestCreateFolder(t *testing.T) {
	t.Parallel()
	var gotMethod string
	var gotBody map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		if r.Body != nil {
			json.NewDecoder(r.Body).Decode(&gotBody)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"new-folder","ok":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.FolderForm{Name: "Test Folder"}
	result, err := c.CreateFolder(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if gotBody["name"] != "Test Folder" {
		t.Errorf("body name = %v, want %q", gotBody["name"], "Test Folder")
	}
	if result["ok"] != true {
		t.Errorf("result ok = %v, want true", result["ok"])
	}
}

func TestGetFolder(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if !strings.Contains(r.URL.Path, "/api/v1/folders/f-42") {
			t.Errorf("path = %q, want to contain %q", r.URL.Path, "/api/v1/folders/f-42")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"f-42","name":"Test","created_at":1000,"updated_at":1000,"user_id":"u1"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	folder, err := c.GetFolder(context.Background(), "f-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if folder.Id != "f-42" {
		t.Errorf("Id = %q, want %q", folder.Id, "f-42")
	}
	if folder.Name != "Test" {
		t.Errorf("Name = %q, want %q", folder.Name, "Test")
	}
}

func TestDeleteFolder(t *testing.T) {
	t.Parallel()
	var gotMethod string
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.DeleteFolder(context.Background(), "f-99")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodDelete)
	}
	if !strings.Contains(gotPath, "/api/v1/folders/f-99") {
		t.Errorf("path = %q, want to contain %q", gotPath, "/api/v1/folders/f-99")
	}
	if result["ok"] != true {
		t.Errorf("result ok = %v, want true", result["ok"])
	}
}

func TestUpdateFolder(t *testing.T) {
	t.Parallel()
	var gotMethod string
	var gotBody map[string]any
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		if r.Body != nil {
			json.NewDecoder(r.Body).Decode(&gotBody)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	name := "Updated Name"
	form := &gen.FolderUpdateForm{Name: &name}
	result, err := c.UpdateFolder(context.Background(), "f-42", form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if !strings.Contains(gotPath, "/api/v1/folders/f-42/update") {
		t.Errorf("path = %q, want to contain %q", gotPath, "/api/v1/folders/f-42/update")
	}
	if gotBody["name"] != "Updated Name" {
		t.Errorf("body name = %v, want %q", gotBody["name"], "Updated Name")
	}
	if result["ok"] != true {
		t.Errorf("result ok = %v, want true", result["ok"])
	}
}

func TestUpdateFolderParent(t *testing.T) {
	t.Parallel()
	var gotMethod string
	var gotBody map[string]any
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		if r.Body != nil {
			json.NewDecoder(r.Body).Decode(&gotBody)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	parentID := "parent-folder"
	form := &gen.FolderParentIdForm{ParentId: &parentID}
	result, err := c.UpdateFolderParent(context.Background(), "f-42", form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if !strings.Contains(gotPath, "/api/v1/folders/f-42/update/parent") {
		t.Errorf("path = %q, want to contain %q", gotPath, "/api/v1/folders/f-42/update/parent")
	}
	if gotBody["parent_id"] != "parent-folder" {
		t.Errorf("body parent_id = %v, want %q", gotBody["parent_id"], "parent-folder")
	}
	if result["ok"] != true {
		t.Errorf("result ok = %v, want true", result["ok"])
	}
}

func TestUpdateFolderExpanded(t *testing.T) {
	t.Parallel()
	var gotMethod string
	var gotBody map[string]any
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		if r.Body != nil {
			json.NewDecoder(r.Body).Decode(&gotBody)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.FolderIsExpandedForm{IsExpanded: true}
	result, err := c.UpdateFolderExpanded(context.Background(), "f-42", form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if !strings.Contains(gotPath, "/api/v1/folders/f-42/update/expanded") {
		t.Errorf("path = %q, want to contain %q", gotPath, "/api/v1/folders/f-42/update/expanded")
	}
	if gotBody["is_expanded"] != true {
		t.Errorf("body is_expanded = %v, want true", gotBody["is_expanded"])
	}
	if result["ok"] != true {
		t.Errorf("result ok = %v, want true", result["ok"])
	}
}

func TestGetFoldersHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetFolders(context.Background())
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
