package client

import (
	"context"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

func TestUploadFile(t *testing.T) {
	t.Parallel()

	var gotMethod string
	var gotPath string
	var gotContentType string
	var gotFileName string
	var gotFileContent string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		contentType := r.Header.Get("Content-Type")
		gotContentType = contentType

		mediaType, params, err := mime.ParseMediaType(contentType)
		if err != nil {
			t.Errorf("parse Content-Type: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if mediaType != "multipart/form-data" {
			t.Errorf("mediaType = %q, want multipart/form-data", mediaType)
		}

		reader := multipart.NewReader(r.Body, params["boundary"])
		for {
			part, err := reader.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Errorf("next part: %v", err)
				break
			}
			if part.FormName() == "file" {
				gotFileName = part.FileName()
				data, _ := io.ReadAll(part)
				gotFileContent = string(data)
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"f1","filename":"test.txt","user_id":"u1","created_at":100}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	tr := strings.NewReader("hello world")
	result, err := c.UploadFile(context.Background(), "test.txt", tr, UploadFileOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if gotPath != "/api/v1/files/" {
		t.Errorf("path = %q, want /api/v1/files/", gotPath)
	}
	if !strings.HasPrefix(gotContentType, "multipart/form-data") {
		t.Errorf("Content-Type = %q, want multipart/form-data prefix", gotContentType)
	}
	if gotFileName != "test.txt" {
		t.Errorf("filename = %q, want test.txt", gotFileName)
	}
	if gotFileContent != "hello world" {
		t.Errorf("file content = %q, want hello world", gotFileContent)
	}
	if result.Id != "f1" {
		t.Errorf("result.Id = %q, want f1", result.Id)
	}
}

func TestListFiles(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotQuery string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"items":[{"id":"f1","filename":"a.txt","user_id":"u1","created_at":100}],"total":1}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.ListFiles(context.Background(), ListFilesOptions{
		Page:    2,
		Content: "search-term",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/files/" {
		t.Errorf("path = %q, want /api/v1/files/", gotPath)
	}
	if !strings.Contains(gotQuery, "page=2") {
		t.Errorf("query = %q, want page=2", gotQuery)
	}
	if !strings.Contains(gotQuery, "content=search-term") {
		t.Errorf("query = %q, want content=search-term", gotQuery)
	}
	if result.Total != 1 {
		t.Errorf("total = %d, want 1", result.Total)
	}
	if len(result.Items) != 1 || result.Items[0].Filename != "a.txt" {
		t.Errorf("items = %+v", result.Items)
	}
}

func TestGetFileContent(t *testing.T) {
	t.Parallel()

	var gotMethod string
	var gotPath string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("binary-content"))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	attachment := true
	data, err := c.GetFileContent(context.Background(), "f-42", GetFileContentOptions{
		Attachment: &attachment,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodGet)
	}
	if gotPath != "/api/v1/files/f-42/content" {
		t.Errorf("path = %q, want /api/v1/files/f-42/content", gotPath)
	}
	if string(data) != "binary-content" {
		t.Errorf("content = %q, want binary-content", data)
	}
}

func TestDeleteFile(t *testing.T) {
	t.Parallel()

	var gotMethod string
	var gotPath string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"deleted":"f-42"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.DeleteFile(context.Background(), "f-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodDelete)
	}
	if !strings.Contains(gotPath, "/api/v1/files/f-42") {
		t.Errorf("path = %q, want to contain /api/v1/files/f-42", gotPath)
	}
	if result["deleted"] != "f-42" {
		t.Errorf("result = %v", result)
	}
}

func TestGetFileContentRawError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetFileContent(context.Background(), "f-99", GetFileContentOptions{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "403") {
		t.Errorf("error = %v, want 403 mention", err)
	}
}

func TestListFilesOptionsQuery(t *testing.T) {
	t.Parallel()

	var gotQuery string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"items":[],"total":0}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.ListFiles(context.Background(), ListFilesOptions{
		Page:    3,
		Content: "term",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotQuery, "page=3") {
		t.Errorf("query = %q, want page=3", gotQuery)
	}
	if !strings.Contains(gotQuery, "content=term") {
		t.Errorf("query = %q, want content=term", gotQuery)
	}
}

func TestGetFileDataContent(t *testing.T) {
	t.Parallel()

	var gotPath string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"data":"content"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetFileDataContent(context.Background(), "f-7")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "/api/v1/files/f-7/data/content") {
		t.Errorf("path = %q, want /api/v1/files/f-7/data/content", gotPath)
	}
	if result["data"] != "content" {
		t.Errorf("result = %v", result)
	}
}

func TestUpdateFileDataContent(t *testing.T) {
	t.Parallel()

	var gotMethod string
	var gotPath string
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
	result, err := c.UpdateFileDataContent(context.Background(), "f-7", &gen.ContentForm{Content: "new content"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodPost)
	}
	if gotPath != "/api/v1/files/f-7/data/content/update" {
		t.Errorf("path = %q, want /api/v1/files/f-7/data/content/update", gotPath)
	}
	if !strings.Contains(string(gotBody), `"content":"new content"`) {
		t.Errorf("body = %s", gotBody)
	}
	if result["ok"] != true {
		t.Errorf("result = %v", result)
	}
}
