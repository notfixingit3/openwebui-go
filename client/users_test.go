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

func TestListUsers(t *testing.T) {
	t.Parallel()

	var gotURL string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURL = r.URL.String()
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if !strings.HasSuffix(r.URL.Path, "/api/v1/users/") {
			t.Errorf("path = %q, want suffix /api/v1/users/", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.UserGroupIdsListResponse{
			Total: 1,
			Users: []gen.UserGroupIdsModel{
				{Id: "u1", Name: "Alice", Email: "a@b.com", GroupIds: []string{"g1"}},
			},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListUsers(context.Background(), ListUsersOptions{Query: "alice", OrderBy: "name", Direction: "asc", Page: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotURL, "query=alice") {
		t.Errorf("URL missing query: %q", gotURL)
	}
	if !strings.Contains(gotURL, "order_by=name") {
		t.Errorf("URL missing order_by: %q", gotURL)
	}
	if !strings.Contains(gotURL, "direction=asc") {
		t.Errorf("URL missing direction: %q", gotURL)
	}
	if !strings.Contains(gotURL, "page=2") {
		t.Errorf("URL missing page: %q", gotURL)
	}
	if result.Total != 1 || len(result.Users) != 1 {
		t.Fatalf("result = %+v", result)
	}
	if result.Users[0].Name != "Alice" {
		t.Errorf("user name = %q, want Alice", result.Users[0].Name)
	}
	if result.Users[0].GroupIds[0] != "g1" {
		t.Errorf("group_ids[0] = %q, want g1", result.Users[0].GroupIds[0])
	}
}

func TestGetUserInfo(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if r.URL.Path != "/api/v1/users/user/info" {
			t.Errorf("path = %q, want /api/v1/users/user/info", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"me","name":"Alice","email":"a@b.com","role":"admin"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetUserInfo(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["name"] != "Alice" {
		t.Errorf("result[name] = %v, want Alice", result["name"])
	}
	if result["role"] != "admin" {
		t.Errorf("result[role] = %v, want admin", result["role"])
	}
}

func TestGetUserProfileImage(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if !strings.Contains(r.URL.Path, "/api/v1/users/u-42/profile/image") {
			t.Errorf("path = %q, want to contain /api/v1/users/u-42/profile/image", r.URL.Path)
		}
		w.Header().Set("Content-Type", "image/png")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`binary-img-data`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	data, err := c.GetUserProfileImage(context.Background(), "u-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != "binary-img-data" {
		t.Errorf("data = %q, want binary-img-data", string(data))
	}
}

func TestGetUserProfileImageServerError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetUserProfileImage(context.Background(), "u-99")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "HTTP 404") && !strings.Contains(err.Error(), "openwebui: HTTP 404") {
		t.Errorf("error = %q, want HTTP 404", err.Error())
	}
}

func TestUpdateUser(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"updated":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	name := "Alice Smith"
	form := gen.UserUpdateForm{Name: &name}
	result, err := c.UpdateUser(context.Background(), "u-42", &form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if !strings.Contains(gotPath, "/api/v1/users/u-42/update") {
		t.Errorf("path = %q, want to contain /api/v1/users/u-42/update", gotPath)
	}
	var bodyMap map[string]any
	if err := json.Unmarshal(gotBody, &bodyMap); err != nil {
		t.Fatalf("invalid JSON body: %v", err)
	}
	if bodyMap["name"] != "Alice Smith" {
		t.Errorf("body name = %v, want Alice Smith", bodyMap["name"])
	}
	if result["updated"] != true {
		t.Errorf("result[updated] = %v, want true", result["updated"])
	}
}
