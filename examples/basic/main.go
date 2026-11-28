package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/notfixingit3/openwebui-go/client"
)

func main() {
	// Create a client using the default base URL (http://localhost:8080).
	// The API key is read from the OPENWEBUI_API_KEY environment variable;
	// it may be empty for public endpoints like GetAppVersion / Health.
	c, err := client.New(client.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating client: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()

	// Call a public endpoint that does not require authentication.
	version, err := c.GetAppVersion(ctx)
	if err != nil {
		handleError(err)
	}
	fmt.Printf("Open WebUI version: %v\n", version["version"])

	// Also show the health check endpoint (public).
	health, err := c.Health(ctx)
	if err != nil {
		handleError(err)
	}
	fmt.Printf("Server status: %v\n", health["status"])
}

func handleError(err error) {
	var valErr *client.HTTPValidationError
	if errors.As(err, &valErr) {
		for _, d := range valErr.Detail {
			fmt.Fprintf(os.Stderr, "validation error (%v): %s\n", d.Loc, d.Msg)
		}
		os.Exit(1)
	}

	var httpErr *client.HTTPError
	if errors.As(err, &httpErr) {
		fmt.Fprintf(os.Stderr, "API error (HTTP %d): %s\n", httpErr.StatusCode, httpErr.Message)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "request failed: %v\n", err)
	os.Exit(1)
}
