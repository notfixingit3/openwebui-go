package client

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

func TestListModels(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotQuery string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"items":[{"id":"m1","name":"gpt-4","user_id":"u1","is_active":true,"updated_at":100,"created_at":50,"params":{},"meta":{}}],"total":1}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListModels(context.Background(), ListModelsOptions{
		Query:      "gpt",
		ViewOption: "public",
		Tag:        "llm",
		OrderBy:    "name",
		Direction:  "asc",
		Page:       2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/models/list" {
		t.Errorf("path = %q, want /api/v1/models/list", gotPath)
	}
	if !strings.Contains(gotQuery, "query=gpt") {
		t.Errorf("query = %q, want query=gpt", gotQuery)
	}
	if !strings.Contains(gotQuery, "view_option=public") {
		t.Errorf("query = %q, want view_option=public", gotQuery)
	}
	if !strings.Contains(gotQuery, "tag=llm") {
		t.Errorf("query = %q, want tag=llm", gotQuery)
	}
	if !strings.Contains(gotQuery, "order_by=name") {
		t.Errorf("query = %q, want order_by=name", gotQuery)
	}
	if !strings.Contains(gotQuery, "direction=asc") {
		t.Errorf("query = %q, want direction=asc", gotQuery)
	}
	if !strings.Contains(gotQuery, "page=2") {
		t.Errorf("query = %q, want page=2", gotQuery)
	}
	if result.Total != 1 {
		t.Errorf("total = %d, want 1", result.Total)
	}
	if len(result.Items) != 1 || result.Items[0].Name != "gpt-4" {
		t.Errorf("items = %+v", result.Items)
	}
}

func TestCreateModel(t *testing.T) {
	t.Parallel()

	var gotMethod string
	var gotBody []byte

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		r.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"m-new","name":"TestModel","user_id":"u1","is_active":true,"updated_at":200,"created_at":100}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	body := gen.ModelForm{
		Id:   "m-new",
		Name: "TestModel",
		Meta: gen.ModelMeta{},
	}
	result, err := c.CreateModel(context.Background(), body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	var bodyMap map[string]any
	if err := json.Unmarshal(gotBody, &bodyMap); err != nil {
		t.Fatalf("invalid JSON body: %v", err)
	}
	if bodyMap["name"] != "TestModel" {
		t.Errorf("body name = %v", bodyMap["name"])
	}
	if result.Id != "m-new" {
		t.Errorf("result.Id = %q, want m-new", result.Id)
	}
	if result.Name != "TestModel" {
		t.Errorf("result.Name = %q, want TestModel", result.Name)
	}
}

func TestGetModelByID(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotQuery string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"m-42","name":"FoundModel","user_id":"u1","is_active":true,"updated_at":200,"created_at":100,"params":{},"meta":{}}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetModelByID(context.Background(), "m-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/models/model" {
		t.Errorf("path = %q, want /api/v1/models/model", gotPath)
	}
	if !strings.Contains(gotQuery, "id=m-42") {
		t.Errorf("query = %q, want id=m-42", gotQuery)
	}
	if result.Id != "m-42" {
		t.Errorf("result.Id = %q, want m-42", result.Id)
	}
	if result.Name != "FoundModel" {
		t.Errorf("result.Name = %q, want FoundModel", result.Name)
	}
}

func TestModelResponseUnmarshal(t *testing.T) {
	t.Parallel()

	jsonData := []byte(`{
		"id": "m1",
		"user_id": "u1",
		"base_model_id": "base-1",
		"name": "MyModel",
		"params": {},
		"meta": {"description":"desc"},
		"is_active": true,
		"updated_at": 200,
		"created_at": 100
	}`)

	var m ModelResponse
	if err := json.Unmarshal(jsonData, &m); err != nil {
		t.Fatalf("unmarshal ModelResponse: %v", err)
	}
	if m.Id != "m1" {
		t.Errorf("Id = %q, want m1", m.Id)
	}
	if m.UserId != "u1" {
		t.Errorf("UserId = %q, want u1", m.UserId)
	}
	if m.BaseModelId == nil || *m.BaseModelId != "base-1" {
		t.Errorf("BaseModelId = %v, want base-1", m.BaseModelId)
	}
	if m.Name != "MyModel" {
		t.Errorf("Name = %q, want MyModel", m.Name)
	}
	if m.IsActive != true {
		t.Errorf("IsActive = %v, want true", m.IsActive)
	}
	if m.UpdatedAt != 200 {
		t.Errorf("UpdatedAt = %d, want 200", m.UpdatedAt)
	}
	if m.CreatedAt != 100 {
		t.Errorf("CreatedAt = %d, want 100", m.CreatedAt)
	}
}

func TestModelAccessResponseUnmarshal(t *testing.T) {
	t.Parallel()

	jsonData := []byte(`{
		"id": "m2",
		"user_id": "u2",
		"name": "AccessModel",
		"params": {},
		"meta": {},
		"is_active": false,
		"updated_at": 300,
		"created_at": 200,
		"user": {"id":"u2","name":"Alice","email":"a@b.com","role":"user"},
		"write_access": true
	}`)

	var m ModelAccessResponse
	if err := json.Unmarshal(jsonData, &m); err != nil {
		t.Fatalf("unmarshal ModelAccessResponse: %v", err)
	}
	if m.Id != "m2" {
		t.Errorf("Id = %q, want m2", m.Id)
	}
	if m.User == nil {
		t.Fatal("User is nil")
	}
	if m.User.Name != "Alice" {
		t.Errorf("User.Name = %q, want Alice", m.User.Name)
	}
	if m.WriteAccess == nil || *m.WriteAccess != true {
		t.Errorf("WriteAccess = %v, want true", m.WriteAccess)
	}
}

func TestListBaseModels(t *testing.T) {
	t.Parallel()

	var gotPath string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id":"base-1","name":"Base1","user_id":"u1","is_active":true,"updated_at":100,"created_at":50}]`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListBaseModels(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/models/base" {
		t.Errorf("path = %q, want /api/v1/models/base", gotPath)
	}
	if len(result) != 1 {
		t.Fatalf("len(result) = %d, want 1", len(result))
	}
	if result[0].Name != "Base1" {
		t.Errorf("Name = %q, want Base1", result[0].Name)
	}
}

func TestListModelTags(t *testing.T) {
	t.Parallel()

	var gotPath string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`["tag1","tag2"]`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListModelTags(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/models/tags" {
		t.Errorf("path = %q, want /api/v1/models/tags", gotPath)
	}
	if len(result) != 2 || result[0] != "tag1" {
		t.Errorf("tags = %v", result)
	}
}

func TestGetModelProfileImage(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotQuery string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("image-bytes"))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	data, err := c.GetModelProfileImage(context.Background(), "m-7")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/models/model/profile/image" {
		t.Errorf("path = %q, want /api/v1/models/model/profile/image", gotPath)
	}
	if !strings.Contains(gotQuery, "id=m-7") {
		t.Errorf("query = %q, want id=m-7", gotQuery)
	}
	if !bytes.Equal(data, []byte("image-bytes")) {
		t.Errorf("data = %q, want image-bytes", data)
	}
}

func TestToggleModelByID(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotQuery string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"m-7","name":"Toggled","user_id":"u1","is_active":false,"updated_at":200,"created_at":100}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ToggleModelByID(context.Background(), "m-7")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/models/model/toggle" {
		t.Errorf("path = %q, want /api/v1/models/model/toggle", gotPath)
	}
	if !strings.Contains(gotQuery, "id=m-7") {
		t.Errorf("query = %q, want id=m-7", gotQuery)
	}
	if result.IsActive != false {
		t.Errorf("IsActive = %v, want false", result.IsActive)
	}
}

func TestDeleteModelByID(t *testing.T) {
	t.Parallel()

	var gotMethod string
	var gotBody []byte

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		r.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`true`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	deleted, err := c.DeleteModelByID(context.Background(), gen.ModelIdForm{Id: "m-7"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if !strings.Contains(string(gotBody), `"id":"m-7"`) {
		t.Errorf("body = %s", gotBody)
	}
	if !deleted {
		t.Errorf("deleted = false, want true")
	}
}

func TestListModelsHTTPError(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.ListModels(context.Background(), ListModelsOptions{})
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
