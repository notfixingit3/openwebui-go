package client

import (
	"fmt"
)

// HTTPError represents a non-2xx HTTP response from the API.
type HTTPError struct {
	StatusCode int
	Body       []byte
	Message    string
}

// Error implements the error interface.
func (e *HTTPError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("openwebui: HTTP %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("openwebui: HTTP %d", e.StatusCode)
}

// HTTPValidationError is the response body for 422 validation errors.
type HTTPValidationError struct {
	Detail []ValidationError `json:"detail"`
}

// ValidationError describes a single validation failure.
type ValidationError struct {
	Loc  []string `json:"loc"`
	Msg  string   `json:"msg"`
	Type string   `json:"type"`
}
