package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const maxErrorDisplayLen = 512

// ErrPathTraversal is returned when a path parameter contains empty or dot-segment traversal values.
var ErrPathTraversal = errors.New("openwebui: invalid path segment")

// HTTPError represents a non-2xx HTTP response from the API.
type HTTPError struct {
	StatusCode int
	Body       []byte
	Message    string
}

// Error implements the error interface, truncating overly large response bodies for safe logging.
func (e *HTTPError) Error() string {
	if e.Message != "" {
		msg := e.Message
		if len(msg) > maxErrorDisplayLen {
			msg = msg[:maxErrorDisplayLen] + "...(truncated)"
		}
		return fmt.Sprintf("openwebui: HTTP %d: %s", e.StatusCode, msg)
	}
	return fmt.Sprintf("openwebui: HTTP %d", e.StatusCode)
}

// As supports errors.As(err, &valErr) to inspect structured 422 HTTPValidationError details
// while keeping *HTTPError as the concrete returned error type.
func (e *HTTPError) As(target any) bool {
	if e == nil || e.StatusCode != http.StatusUnprocessableEntity || len(e.Body) == 0 {
		return false
	}
	dst, ok := target.(**HTTPValidationError)
	if !ok {
		return false
	}
	var ve HTTPValidationError
	if err := json.Unmarshal(e.Body, &ve); err != nil || ve.Detail == nil {
		return false
	}
	ve.StatusCode = e.StatusCode
	ve.Body = e.Body
	ve.Message = e.Message
	*dst = &ve
	return true
}

// HTTPValidationError represents a structured HTTP 422 Unprocessable Entity validation response.
type HTTPValidationError struct {
	StatusCode int               `json:"-"`
	Body       []byte            `json:"-"`
	Message    string            `json:"-"`
	Detail     []ValidationError `json:"detail"`
}

// Error implements the error interface.
func (e *HTTPValidationError) Error() string {
	if len(e.Detail) == 0 {
		if e.StatusCode > 0 {
			return fmt.Sprintf("openwebui: HTTP %d validation error", e.StatusCode)
		}
		return "openwebui: validation error"
	}
	parts := make([]string, 0, len(e.Detail))
	for _, d := range e.Detail {
		parts = append(parts, fmt.Sprintf("%s: %s", strings.Join(d.Loc, "."), d.Msg))
	}
	code := e.StatusCode
	if code == 0 {
		code = http.StatusUnprocessableEntity
	}
	return fmt.Sprintf("openwebui: HTTP %d validation error: %s", code, strings.Join(parts, "; "))
}

// Unwrap returns the underlying *HTTPError when StatusCode is populated.
func (e *HTTPValidationError) Unwrap() error {
	if e.StatusCode == 0 && len(e.Body) == 0 && e.Message == "" {
		return nil
	}
	return &HTTPError{
		StatusCode: e.StatusCode,
		Body:       e.Body,
		Message:    e.Message,
	}
}

// ValidationError describes a single FastAPI / OpenAPI 3.1 validation failure.
type ValidationError struct {
	Loc  []string `json:"loc"`
	Msg  string   `json:"msg"`
	Type string   `json:"type"`
}

// UnmarshalJSON decodes ValidationError, converting both string and integer elements in "loc"
// (per OpenAPI 3.1 anyOf: [string, integer]) into strings.
func (v *ValidationError) UnmarshalJSON(data []byte) error {
	var raw struct {
		Loc  []json.RawMessage `json:"loc"`
		Msg  string            `json:"msg"`
		Type string            `json:"type"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v.Msg = raw.Msg
	v.Type = raw.Type
	if raw.Loc != nil {
		v.Loc = make([]string, 0, len(raw.Loc))
		for _, elem := range raw.Loc {
			var s string
			if err := json.Unmarshal(elem, &s); err == nil {
				v.Loc = append(v.Loc, s)
				continue
			}
			var n int64
			if err := json.Unmarshal(elem, &n); err == nil {
				v.Loc = append(v.Loc, strconv.FormatInt(n, 10))
				continue
			}
			v.Loc = append(v.Loc, strings.Trim(string(elem), `"`))
		}
	}
	return nil
}
