package client

import (
	"encoding/json"
	"testing"
)

func TestHTTPError_Error(t *testing.T) {
	t.Parallel()

	t.Run("with message", func(t *testing.T) {
		e := &HTTPError{StatusCode: 404, Message: "not found"}
		want := "openwebui: HTTP 404: not found"
		if got := e.Error(); got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
	})

	t.Run("empty message", func(t *testing.T) {
		e := &HTTPError{StatusCode: 500}
		want := "openwebui: HTTP 500"
		if got := e.Error(); got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
	})
}

func TestHTTPError_StatusCode(t *testing.T) {
	t.Parallel()

	e := &HTTPError{StatusCode: 403, Body: []byte(`{"error":"forbidden"}`), Message: "access denied"}
	if e.StatusCode != 403 {
		t.Errorf("StatusCode = %d, want %d", e.StatusCode, 403)
	}
	if string(e.Body) != `{"error":"forbidden"}` {
		t.Errorf("Body = %s, want %s", e.Body, `{"error":"forbidden"}`)
	}
	if e.Message != "access denied" {
		t.Errorf("Message = %q, want %q", e.Message, "access denied")
	}
}

func TestHTTPValidationError_Unmarshal(t *testing.T) {
	t.Parallel()

	data := []byte(`{"detail":[{"loc":["body","field"],"msg":"field required","type":"value_error"}]}`)
	var v HTTPValidationError
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(v.Detail) != 1 {
		t.Fatalf("len(Detail) = %d, want 1", len(v.Detail))
	}
	d := v.Detail[0]
	if len(d.Loc) != 2 || d.Loc[0] != "body" || d.Loc[1] != "field" {
		t.Errorf("Loc = %v, want %v", d.Loc, []string{"body", "field"})
	}
	if d.Msg != "field required" {
		t.Errorf("Msg = %q, want %q", d.Msg, "field required")
	}
	if d.Type != "value_error" {
		t.Errorf("Type = %q, want %q", d.Type, "value_error")
	}
}

func TestValidationError_Fields(t *testing.T) {
	t.Parallel()

	v := ValidationError{
		Loc:  []string{"query", "page"},
		Msg:  "must be a positive integer",
		Type: "type_error.integer",
	}
	if len(v.Loc) != 2 || v.Loc[0] != "query" || v.Loc[1] != "page" {
		t.Errorf("Loc = %v, want %v", v.Loc, []string{"query", "page"})
	}
	if v.Msg != "must be a positive integer" {
		t.Errorf("Msg = %q, want %q", v.Msg, "must be a positive integer")
	}
	if v.Type != "type_error.integer" {
		t.Errorf("Type = %q, want %q", v.Type, "type_error.integer")
	}
}
