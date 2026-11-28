package test_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/notfixingit3/openwebui-go/client"
)

func TestAuthSuccess(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"u1","email":"test@test.com","name":"Test User","token":"t1","token_type":"bearer","profile_image_url":"","role":"user"}`))
	}))
	defer ts.Close()

	c, err := client.New(client.Config{BaseURL: ts.URL})
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}

	res, err := c.SignIn(context.Background(), "test@test.com", "password")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Id != "u1" {
		t.Errorf("id = %q, want u1", res.Id)
	}
	if res.Email != "test@test.com" {
		t.Errorf("email = %q, want test@test.com", res.Email)
	}
	if res.Name != "Test User" {
		t.Errorf("name = %q, want Test User", res.Name)
	}
}

func TestAuthError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"detail":"Invalid"}`))
	}))
	defer ts.Close()

	c, err := client.New(client.Config{BaseURL: ts.URL})
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}

	_, err = c.SignIn(context.Background(), "test@test.com", "password")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	he, ok := err.(*client.HTTPError)
	if !ok {
		t.Fatalf("expected *client.HTTPError, got %T", err)
	}
	if he.StatusCode != 401 {
		t.Errorf("status code = %d, want 401", he.StatusCode)
	}
}

func TestBearerAuth(t *testing.T) {
	t.Parallel()

	var gotAuth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[]`))
	}))
	defer ts.Close()

	c, err := client.New(client.Config{BaseURL: ts.URL, APIKey: "test-key-123"})
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}

	_, err = c.ListBaseModels(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotAuth != "Bearer test-key-123" {
		t.Errorf("authorization = %q, want Bearer test-key-123", gotAuth)
	}
}

func TestEnvVarFallback(t *testing.T) {
	const envKey = "env-key-999"
	t.Setenv("OPENWEBUI_API_KEY", envKey)

	var gotAuth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[]`))
	}))
	defer ts.Close()

	c, err := client.New(client.Config{BaseURL: ts.URL})
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}

	_, err = c.ListBaseModels(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotAuth != "Bearer env-key-999" {
		t.Errorf("authorization = %q, want Bearer env-key-999", gotAuth)
	}
}

func TestEmptyResponse(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	c, err := client.New(client.Config{BaseURL: ts.URL})
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}

	if err := c.SignOut(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidationError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"detail":[{"loc":["body","email"],"msg":"field required","type":"string"}]}`))
	}))
	defer ts.Close()

	c, err := client.New(client.Config{BaseURL: ts.URL})
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}

	_, err = c.SignIn(context.Background(), "", "")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	he, ok := err.(*client.HTTPError)
	if !ok {
		t.Fatalf("expected *client.HTTPError, got %T", err)
	}
	if he.StatusCode != 422 {
		t.Errorf("status code = %d, want 422", he.StatusCode)
	}
	if !strings.Contains(he.Message, "field required") {
		t.Errorf("error message does not contain validation detail: %q", he.Message)
	}

	var valErr *client.HTTPValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected errors.As(*client.HTTPValidationError) to succeed")
	}
	if len(valErr.Detail) != 1 || valErr.Detail[0].Msg != "field required" {
		t.Errorf("unexpected validation detail: %+v", valErr.Detail)
	}
}

func TestQueryParams(t *testing.T) {
	t.Parallel()

	var gotQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"items":[],"total":0}`))
	}))
	defer ts.Close()

	c, err := client.New(client.Config{BaseURL: ts.URL, APIKey: "key"})
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}

	_, err = c.ListModels(context.Background(), client.ListModelsOptions{
		Query: "gpt",
		Tag:   "tag1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(gotQuery, "query=gpt") {
		t.Errorf("query params missing query=gpt: %q", gotQuery)
	}
	if !strings.Contains(gotQuery, "tag=tag1") {
		t.Errorf("query params missing tag=tag1: %q", gotQuery)
	}
}

func TestStreaming(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"done":false}
{"done":true}
`))
	}))
	defer ts.Close()

	c, err := client.New(client.Config{BaseURL: ts.URL, APIKey: "key"})
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}

	ctx := context.Background()
	body := map[string]any{"model": "test-model", "prompt": "hello"}
	events, errCh := c.StreamOllamaGenerate(ctx, body)

	var count int
	for range events {
		count++
	}

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("unexpected stream error: %v", err)
		}
	default:
	}

	if count != 2 {
		t.Errorf("event count = %d, want 2", count)
	}
}
