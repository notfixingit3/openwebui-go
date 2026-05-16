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

func TestListNotes(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/notes/" {
			t.Errorf("path = %s, want /api/v1/notes/", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]gen.NoteItemResponse{
			{Id: "n1", Title: "Note 1"},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	notes, err := c.ListNotes(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(notes) != 1 {
		t.Fatalf("len = %d, want 1", len(notes))
	}
	if notes[0].Id != "n1" {
		t.Errorf("Id = %q, want n1", notes[0].Id)
	}
}

func TestListPinnedNotes(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/notes/pinned" {
			t.Errorf("path = %s, want /api/v1/notes/pinned", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]gen.NoteItemResponse{})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	notes, err := c.ListPinnedNotes(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(notes) != 0 {
		t.Errorf("len = %d, want 0", len(notes))
	}
}

func TestSearchNotes(t *testing.T) {
	t.Parallel()

	var gotQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.NoteListResponse{
			Items: []gen.NoteUserResponse{
				{Title: "Found Note"},
			},
			Total: 1,
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	opts := ListNotesOptions{Query: "test", Page: 1}
	result, err := c.SearchNotes(context.Background(), opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotQuery, "query=test") {
		t.Errorf("query missing query=test: %q", gotQuery)
	}
	if !strings.Contains(gotQuery, "page=1") {
		t.Errorf("query missing page=1: %q", gotQuery)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if len(result.Items) != 1 {
		t.Fatalf("len(Items) = %d, want 1", len(result.Items))
	}
	if result.Items[0].Title != "Found Note" {
		t.Errorf("Title = %q, want Found Note", result.Items[0].Title)
	}
}

func TestCreateNote(t *testing.T) {
	t.Parallel()

	var gotMethod string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"id": "new-note"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.NoteForm{Title: "Hello"}
	result, err := c.CreateNote(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if !strings.Contains(string(gotBody), `"title":"Hello"`) {
		t.Errorf("body = %q, want title field", string(gotBody))
	}
	if result["id"] != "new-note" {
		t.Errorf("result[id] = %v, want new-note", result["id"])
	}
}

func TestGetNote(t *testing.T) {
	t.Parallel()

	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.NoteResponse{Id: "n42", Title: "My Note"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	note, err := c.GetNote(context.Background(), "n42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "n42") {
		t.Errorf("path = %q, want to contain n42", gotPath)
	}
	if note.Id != "n42" {
		t.Errorf("Id = %q, want n42", note.Id)
	}
	if note.Title != "My Note" {
		t.Errorf("Title = %q, want My Note", note.Title)
	}
}

func TestUpdateNote(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"id": "n42"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.NoteForm{Title: "Updated"}
	result, err := c.UpdateNote(context.Background(), "n42", form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "n42") {
		t.Errorf("path = %q, want to contain n42", gotPath)
	}
	if !strings.Contains(string(gotBody), `"title":"Updated"`) {
		t.Errorf("body = %q, want title field", string(gotBody))
	}
	if result["id"] != "n42" {
		t.Errorf("result[id] = %v, want n42", result["id"])
	}
}

func TestUpdateNoteAccess(t *testing.T) {
	t.Parallel()

	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.NoteAccessGrantsForm{AccessGrants: []json.RawMessage{}}
	result, err := c.UpdateNoteAccess(context.Background(), "n42", form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "n42") {
		t.Errorf("path = %q, want to contain n42", gotPath)
	}
	if !strings.Contains(gotPath, "access/update") {
		t.Errorf("path = %q, want to contain access/update", gotPath)
	}
	if result["status"] != "ok" {
		t.Errorf("result[status] = %v, want ok", result["status"])
	}
}

func TestPinNote(t *testing.T) {
	t.Parallel()

	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"pinned": true})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.PinNote(context.Background(), "n42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "n42") {
		t.Errorf("path = %q, want to contain n42", gotPath)
	}
	if !strings.Contains(gotPath, "pin") {
		t.Errorf("path = %q, want to contain pin", gotPath)
	}
	if result["pinned"] != true {
		t.Errorf("result[pinned] = %v, want true", result["pinned"])
	}
}

func TestDeleteNote(t *testing.T) {
	t.Parallel()

	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(true)
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	ok, err := c.DeleteNote(context.Background(), "n42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Error("result = false, want true")
	}
	if !strings.Contains(gotPath, "n42") {
		t.Errorf("path = %q, want to contain n42", gotPath)
	}
	if !strings.Contains(gotPath, "delete") {
		t.Errorf("path = %q, want to contain delete", gotPath)
	}
}

func TestNotesHTTPError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"notes error"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.ListNotes(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	he, ok := err.(*HTTPError)
	if !ok {
		t.Fatalf("expected *HTTPError, got %T", err)
	}
	if he.StatusCode != http.StatusInternalServerError {
		t.Errorf("StatusCode = %d, want %d", he.StatusCode, http.StatusInternalServerError)
	}
	if !strings.Contains(string(he.Body), "notes error") {
		t.Errorf("Body = %q, want error body", string(he.Body))
	}
}
