<p align="center">
  <img src="docs/logo.png" alt="openwebui-go logo" width="160"/>
</p>

<h1 align="center">openwebui-go</h1>

<p align="center">
  <b>A complete Go client SDK for the <a href="https://github.com/open-webui/open-webui">Open WebUI</a> REST API.</b><br/>
  Covers all 462 endpoints across 29 domain tags — streaming, auth, Ollama &amp; OpenAI proxies, RAG, and more.
</p>

<p align="center">
  <a href="https://github.com/notfixingit3/openwebui-go/actions"><img src="https://github.com/notfixingit3/openwebui-go/workflows/CI/badge.svg" alt="CI Status"/></a>
  <a href="https://pkg.go.dev/github.com/notfixingit3/openwebui-go"><img src="https://pkg.go.dev/badge/github.com/notfixingit3/openwebui-go.svg" alt="Go Reference"/></a>
  <a href="https://opensource.org/licenses/MIT"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="MIT License"/></a>
  <a href="https://buymeacoffee.com/notfixingit"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-ffdd00?style=flat&logo=buy-me-a-coffee&logoColor=black" alt="Buy Me a Coffee"/></a>
</p>

<p align="center">
  <a href="#-install">Install</a> •
  <a href="#-quickstart">Quickstart</a> •
  <a href="#-configuration">Configuration</a> •
  <a href="#-api-coverage">API Coverage</a> •
  <a href="#-error-handling">Error Handling</a> •
  <a href="#-streaming">Streaming</a> •
  <a href="#-buy-me-a-coffee">Support</a>
</p>

---

## Install

```bash
go get github.com/notfixingit3/openwebui-go
```

Requires **Go 1.24** or later.

## Quickstart

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/notfixingit3/openwebui-go/client"
)

func main() {
    apiKey := os.Getenv("OPENWEBUI_API_KEY")
    if apiKey == "" {
        log.Fatal("OPENWEBUI_API_KEY not set")
    }

    c, err := client.New(client.Config{APIKey: apiKey})
    if err != nil {
        log.Fatal(err)
    }

    // Check service health (public endpoint, no auth required)
    version, err := c.GetAppVersion(context.Background())
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Open WebUI version: %s\n", version["version"])
}
```

## Configuration

`client.Config` accepts three fields:

| Field      | Default                              | Description                                    |
|------------|--------------------------------------|------------------------------------------------|
| `APIKey`   | `OPENWEBUI_API_KEY` env var          | Bearer token for authenticated endpoints       |
| `BaseURL`  | `http://localhost:8080`              | Root URL of the Open WebUI server              |
| `HTTPClient` | `&http.Client{Timeout: 30s}`        | Custom HTTP client (timeouts, TLS, proxies)    |

```go
// Custom timeout and TLS config
c, err := client.New(client.Config{
    APIKey:  "sk-...",
    BaseURL: "https://openwebui.example.com",
    HTTPClient: &http.Client{
        Timeout: 60 * time.Second,
        Transport: &http.Transport{TLSClientConfig: &tls.Config{...}},
    },
})
```

## API Coverage

The SDK covers **all 462 endpoints** across 29 domain tags.

| Domain       | Endpoints | Key Operations                                      |
|--------------|-----------|-----------------------------------------------------|
| analytics    | 8         | Daily stats, messages, models, tokens, users        |
| audio        | 6         | TTS, STT, voices, config                            |
| auths        | 21        | Signin, signup, OAuth, LDAP, API keys               |
| automations  | 8         | CRUD, toggle, runs                                  |
| calendars    | 13        | CRUD, events, RSVP                                  |
| channels     | 28        | Messaging, threads, reactions, webhooks, members    |
| chats        | 42        | CRUD, archive, share, clone, tag, search, stats     |
| configs      | 20        | Server config, banners, connections, code execution |
| evaluations  | 16        | Feedback, leaderboard, config                       |
| files        | 12        | Upload, content retrieval, processing, search       |
| folders      | 7         | CRUD, parent, expanded state                        |
| functions    | 17        | Plugin functions, valves, toggle, sync                |
| groups       | 10        | CRUD, user membership, export                       |
| images       | 6         | Generation, edit, config                            |
| knowledge    | 17        | Knowledge bases, files, search, reindex, access     |
| memories     | 7         | CRUD, query, reset                                  |
| models       | 14        | CRUD, tags, profile images, base models, import/export|
| notes        | 9         | CRUD, pin, search, access                           |
| ollama       | 43        | Proxy: chat, generate, embeddings, model management |
| openai       | 12        | OpenAI-compatible proxy, chat completions, audio    |
| pipelines    | 8         | Add, upload, valves                                 |
| prompts      | 17        | Prompt templates, history, versioning, tags         |
| retrieval    | 16        | RAG: embeddings, process file/text/web/youtube      |
| skills       | 9         | CRUD, access, toggle, export                       |
| tasks        | 11        | Auto-title, emoji, tags, follow-up, MOA completions |
| terminals    | 8         | Terminal server proxy                               |
| tools        | 15        | Tool plugins, valves, access, load from URL         |
| users        | 21        | CRUD, groups, permissions, settings, profile images |
| utils        | 6         | DB download, code execute/format, markdown, PDF     |

All generated request and response types live in `internal/gen` and are re-exported through the `client` package where appropriate.

## Error Handling

Non-2xx responses are returned as `*client.HTTPError`, which exposes the status code and raw response body.

```go
var httpErr *client.HTTPError
if errors.As(err, &httpErr) {
    fmt.Printf("HTTP %d: %s\n", httpErr.StatusCode, string(httpErr.Body))
}
```

Validation errors (422) include structured detail:

```go
var valErr *client.HTTPValidationError
if errors.As(err, &valErr) {
    for _, d := range valErr.Detail {
        fmt.Printf("Field %v: %s\n", d.Loc, d.Msg)
    }
}
```

## Streaming

Chat completions and Ollama generate/chat endpoints support NDJSON streaming. The SDK returns two channels: one for events and one for errors.

```go
events, errs := c.StreamChatCompletion(ctx, body)
for {
    select {
    case event, ok := <-events:
        if !ok { return }
        fmt.Printf("Type: %s, Data: %s\n", event.Type, string(event.Data))
    case err, ok := <-errs:
        if !ok { return }
        log.Fatal(err)
    }
}
```

See `examples/streaming/main.go` for a complete runnable example with graceful shutdown on `SIGINT`.

## Updating Types

The schema types in `internal/gen` are generated from `openapi.json`.

1. Update `openapi.json` in the repo root.
2. Run `go run ./cmd/gentypes`.
3. Run `go build ./...` to verify.
4. Commit the updated `openapi.json` and generated files.

## Examples

- `examples/basic/main.go` — Create a client, call a public endpoint, and handle errors.
- `examples/streaming/main.go` — Stream chat completions with graceful shutdown.

## Buy Me a Coffee

If you find this SDK useful, consider buying me a coffee to support ongoing development.

<p align="center">
  <a href="https://buymeacoffee.com/notfixingit">
    <img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-ffdd00?style=for-the-badge&logo=buy-me-a-coffee&logoColor=black" alt="Buy Me a Coffee"/>
  </a>
</p>

Thank you!

## License

MIT © 2026 notfixingit3

