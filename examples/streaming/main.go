package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/notfixingit3/openwebui-go/client"
)

func main() {
	// Create a client. The API key is read from the OPENWEBUI_API_KEY
	// environment variable; it is required for authenticated endpoints
	// such as the chat completions proxy.
	c, err := client.New(client.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating client: %v\n", err)
		os.Exit(1)
	}

	// Cancel the stream cleanly when SIGINT (Ctrl+C) is received.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Build the request body for a streaming chat completion.
	body := map[string]any{
		"model": "gpt-4o-mini",
		"messages": []map[string]any{
			{"role": "user", "content": "Hello! Tell me a short story in three sentences."},
		},
		"stream": true,
	}

	// StreamChatCompletion supports both Server-Sent Events (SSE) and NDJSON.
	// The events channel is always closed before errCh, so ranging over events
	// followed by reading <-errCh is race-free.
	events, errs := c.StreamChatCompletion(ctx, body)
	for evt := range events {
		fmt.Printf("[%s] %s\n", evt.Type, string(evt.Data))
	}

	if err := <-errs; err != nil {
		fmt.Fprintf(os.Stderr, "stream error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("stream finished")
}
