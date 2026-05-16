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
		// Demonstrate proper *client.HTTPError handling.
		var httpErr *client.HTTPError
		if errors.As(err, &httpErr) {
			fmt.Fprintf(os.Stderr, "API error (HTTP %d): %s\n", httpErr.StatusCode, httpErr.Message)
		} else {
			fmt.Fprintf(os.Stderr, "request failed: %v\n", err)
		}
		os.Exit(1)
	}

	fmt.Printf("Open WebUI version: %v\n", version["version"])

	// Also show the health check endpoint (public).
	health, err := c.Health(ctx)
	if err != nil {
		var httpErr *client.HTTPError
		if errors.As(err, &httpErr) {
			fmt.Fprintf(os.Stderr, "health check failed (HTTP %d): %s\n", httpErr.StatusCode, httpErr.Message)
		} else {
			fmt.Fprintf(os.Stderr, "health check error: %v\n", err)
		}
		os.Exit(1)
	}
	fmt.Printf("Server status: %v\n", health["status"])
}
