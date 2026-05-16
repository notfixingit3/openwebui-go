package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"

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

	// Create a context that is cancelled on SIGINT (Ctrl+C) so the
	// stream can be torn down cleanly.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	go func() {
		<-sigCh
		fmt.Fprintln(os.Stderr, "\ninterrupt received, shutting down…")
		cancel()
	}()

	// Build the request body for a streaming chat completion.
	body := map[string]any{
		"model": "gpt-4o-mini",
		"messages": []map[string]any{
			{"role": "user", "content": "Hello! Tell me a short story in three sentences."},
		},
		"stream": true,
	}

	// Start streaming. StreamChatCompletion returns two channels:
	//   ch    – receives each NDJSON line as a StreamEvent
	//   errCh – receives either a *client.HTTPError or a transport error
	ch, errCh := c.StreamChatCompletion(ctx, body)

	// Read events from the stream until it completes or the context
	// is cancelled.
	done := make(chan struct{})
	go func() {
		for evt := range ch {
			fmt.Printf("[%s] %s\n", evt.Type, string(evt.Data))
		}
		close(done)
	}()

	// Wait for either the stream to finish or an error.
	select {
	case err := <-errCh:
		if err != nil {
			fmt.Fprintf(os.Stderr, "stream error: %v\n", err)
			os.Exit(1)
		}
	case <-done:
		// All events consumed successfully.
	case <-ctx.Done():
		// Context was cancelled (e.g. SIGINT). Drain remaining
		// events briefly, then exit.
		fmt.Fprintln(os.Stderr, "context cancelled, draining…")
		time.Sleep(500 * time.Millisecond)
	}

	fmt.Println("stream finished")
}
