package test_test

import (
	"context"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/notfixingit3/openwebui-go/client"
)

func TestUploadFileMultipart(t *testing.T) {
	t.Parallel()
	var contentType string
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		contentType = r.Header.Get("Content-Type")
		if !strings.HasPrefix(contentType, "multipart/form-data") {
			t.Errorf("expected multipart content type, got %s", contentType)
		}

		_, params, err := mime.ParseMediaType(contentType)
		if err != nil {
			t.Fatalf("parse media type: %v", err)
		}
		reader := multipart.NewReader(r.Body, params["boundary"])

		foundFile := false
		for {
			part, err := reader.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("next part: %v", err)
			}
			if part.FormName() == "file" {
				foundFile = true
			}
		}
		if !foundFile {
			t.Error("missing file part in multipart body")
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"f-123","user_id":"u-1","filename":"hello.txt","created_at":1700000000}`))
	}))
	defer ts.Close()

	c, err := client.New(client.Config{BaseURL: ts.URL, APIKey: "key"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fileContent := strings.NewReader("hello world")
	res, err := c.UploadFile(context.Background(), "hello.txt", fileContent, client.UploadFileOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotPath != "/api/v1/files/" {
		t.Errorf("path = %q, want /api/v1/files/", gotPath)
	}
	if res.Id != "f-123" {
		t.Errorf("id = %q, want f-123", res.Id)
	}
	if res.Filename != "hello.txt" {
		t.Errorf("filename = %q, want hello.txt", res.Filename)
	}
}
