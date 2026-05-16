package client

import (
	"context"
	"net/http"
	"strconv"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

// ListNotesOptions holds optional query params for ListNotes and SearchNotes.
type ListNotesOptions struct {
	Query      string
	ViewOption string
	Permission string
	OrderBy    string
	Direction  string
	Page       int
}

func (o ListNotesOptions) query() map[string]string {
	q := map[string]string{}
	if o.Query != "" {
		q["query"] = o.Query
	}
	if o.ViewOption != "" {
		q["view_option"] = o.ViewOption
	}
	if o.Permission != "" {
		q["permission"] = o.Permission
	}
	if o.OrderBy != "" {
		q["order_by"] = o.OrderBy
	}
	if o.Direction != "" {
		q["direction"] = o.Direction
	}
	if o.Page > 0 {
		q["page"] = strconv.Itoa(o.Page)
	}
	return q
}

// ListNotes returns all notes for the current user.
func (c *Client) ListNotes(ctx context.Context) ([]gen.NoteItemResponse, error) {
	var result []gen.NoteItemResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/notes/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListPinnedNotes returns all pinned notes.
func (c *Client) ListPinnedNotes(ctx context.Context) ([]gen.NoteItemResponse, error) {
	var result []gen.NoteItemResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/notes/pinned", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SearchNotes searches notes with optional filters.
func (c *Client) SearchNotes(ctx context.Context, opts ListNotesOptions) (*gen.NoteListResponse, error) {
	var result gen.NoteListResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/notes/search", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateNote creates a new note.
func (c *Client) CreateNote(ctx context.Context, form *gen.NoteForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/notes/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetNote returns a note by ID.
func (c *Client) GetNote(ctx context.Context, id string) (*gen.NoteResponse, error) {
	path := c.buildURL("/api/v1/notes/{id}", map[string]string{"id": id})
	var result gen.NoteResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateNote updates a note by ID.
func (c *Client) UpdateNote(ctx context.Context, id string, form *gen.NoteForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/notes/{id}/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateNoteAccess updates the access grants for a note.
func (c *Client) UpdateNoteAccess(ctx context.Context, id string, form *gen.NoteAccessGrantsForm) (map[string]any, error) {
	path := c.buildURL("/api/v1/notes/{id}/access/update", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// PinNote toggles the pinned state of a note.
func (c *Client) PinNote(ctx context.Context, id string) (map[string]any, error) {
	path := c.buildURL("/api/v1/notes/{id}/pin", map[string]string{"id": id})
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteNote deletes a note by ID.
func (c *Client) DeleteNote(ctx context.Context, id string) (bool, error) {
	path := c.buildURL("/api/v1/notes/{id}/delete", map[string]string{"id": id})
	var result bool
	if err := c.do(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return false, err
	}
	return result, nil
}
