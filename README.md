<p align="center">
  <img src="docs/logo.png" alt="openwebui-go logo" width="160"/>
</p>

<h1 align="center">openwebui-go</h1>

<p align="center">
  <b>A complete, zero-dependency Go client SDK for the <a href="https://github.com/open-webui/open-webui">Open WebUI</a> REST API.</b><br/>
  Covers all 462 OpenAPI operations across 29 domain tags plus system &amp; OAuth routes — SSE/NDJSON streaming, auth, Ollama &amp; OpenAI proxies, RAG, and more.
</p>

<p align="center">
  <a href="https://github.com/notfixingit3/openwebui-go/actions/workflows/ci.yml"><img src="https://github.com/notfixingit3/openwebui-go/actions/workflows/ci.yml/badge.svg" alt="CI Status"/></a>
  <a href="https://pkg.go.dev/github.com/notfixingit3/openwebui-go/client"><img src="https://pkg.go.dev/badge/github.com/notfixingit3/openwebui-go/client.svg" alt="Go Reference"/></a>
  <a href="https://opensource.org/licenses/MIT"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="MIT License"/></a>
  <a href="https://buymeacoffee.com/notfixingit"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-ffdd00?style=flat&logo=buy-me-a-coffee&logoColor=black" alt="Buy Me a Coffee"/></a>
</p>

<p align="center">
  <a href="#install">Install</a> •
  <a href="#quickstart">Quickstart</a> •
  <a href="#configuration">Configuration</a> •
  <a href="#api-coverage">API Coverage</a> •
  <a href="#error-handling">Error Handling</a> •
  <a href="#streaming">Streaming</a> •
  <a href="#buy-me-a-coffee">Support</a>
</p>

---

## Install

```bash
go get github.com/notfixingit3/openwebui-go
```

Requires **Go 1.26** or later. Zero third-party dependencies.

## Quickstart

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"

    "github.com/notfixingit3/openwebui-go/client"
)

func main() {
    // Reads OPENWEBUI_API_KEY from environment when APIKey is omitted
    c, err := client.New(client.Config{
        BaseURL: "http://localhost:8080",
    })
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()

    // Public endpoint (no Bearer token sent)
    version, err := c.GetAppVersion(ctx)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Open WebUI version: %v\n", version["version"])

    // Authenticated typed endpoint using re-exported schema structs
    chat, err := c.CreateChat(ctx, client.ChatForm{
        Chat: json.RawMessage(`{"title":"Hello from Go"}`),
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Created chat ID: %s\n", chat.Id)
}
```

## Configuration

`client.Config` accepts four optional fields:

| Field | Default | Description |
|---|---|---|
| `APIKey` | `OPENWEBUI_API_KEY` env var | Bearer token for authenticated endpoints (redacted in `fmt` output) |
| `BaseURL` | `http://localhost:8080` | Root `http://` or `https://` URL of the Open WebUI server |
| `HTTPClient` | `&http.Client{Timeout: 30s}` | Custom HTTP client (timeouts, TLS, proxies). Default streaming calls disable the 30s body-read cutoff while keeping a 30s response-header timeout. |
| `MaxResponseBytes` | `64 MiB` (`64 << 20`) | Upper bound on buffered JSON/byte responses (`GetFileContentStream` and `DownloadDBStream` stream without buffering) |

```go
c, err := client.New(client.Config{
    APIKey:  "sk-...",
    BaseURL: "https://openwebui.example.com",
    HTTPClient: &http.Client{
        Timeout:   60 * time.Second,
        Transport: &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS13}},
    },
})
```

## API Coverage

The SDK covers **all 462 OpenAPI operations** across all 29 domain tags plus system, legacy `/api/*`, and OAuth routes, enforced by an automated OpenAPI coverage test.

| Domain | Endpoints | Key Operations |
|---|---|---|
| analytics | 8 | Daily stats, messages, models, tokens, users, summary |
| audio | 6 | TTS (`[]byte`), streaming STT multipart upload, voices, config |
| auths | 21 | Signin, signup, OAuth token exchange, LDAP, API keys, profile |
| automations | 8 | CRUD, toggle, trigger runs, run history |
| calendars | 13 | Calendars CRUD, events search/range, RSVP |
| channels | 28 | Messaging, threads, reactions, webhooks, members |
| chats | 43 | CRUD, list, archive, share, clone, tag, search, folder, stats |
| configs | 20 | Server config, banners, connections, code execution, tool/terminal servers |
| evaluations | 16 | Feedback CRUD/export, leaderboard, model history, config |
| files | 12 + stream | Streaming multipart upload, raw/stream download, content update, search |
| folders | 7 | CRUD, parent hierarchy, expanded state |
| functions | 17 | Plugin functions, global/user valves, toggle, URL load, sync |
| groups | 10 | CRUD, user membership add/remove, export |
| images | 6 | Image generation, image edits, models, config |
| knowledge | 17 | Knowledge bases, batch file attach, search, reindex, access |
| memories | 7 | CRUD, semantic query, vector reset |
| models | 14 | Workspace models CRUD, tags, profile images, import/export/sync |
| notes | 9 | CRUD, pin, search, access grants |
| ollama | 43 | Proxy: chat, generate, embed, pull/push/copy, streaming GGUF upload |
| openai | 12 | OpenAI-compatible proxy, chat completions, speech (`[]byte`), responses |
| pipelines | 8 | Add, streaming upload, delete, valves |
| prompts | 17 | Prompt templates, version history, history diff, tags, access |
| retrieval | 16 | RAG: embeddings, file/batch/text/web/YouTube ingestion, collection query |
| skills | 9 | CRUD, access grants, toggle, export |
| tasks | 11 | Auto-title, emoji, tags, follow-up, image prompt, MOA completions |
| terminals | 8 | Terminal server listing & REST proxy |
| tools | 15 | Tool plugins, global/user valves, access grants, load from URL |
| users | 21 | CRUD, groups, permissions, settings, status, profile images, OAuth |
| utils | 6 + stream | Gravatar, code format/execute, Markdown, chat PDF, DB download/stream |
| system / untagged | 34 | Health, readiness, version/updates, changelog, `/api/v1/chat/completions`, `/api/v1/embeddings`, `/api/v1/messages`, active task stop, webhooks, cache, OAuth |

All 272 OpenAPI request and response schemas are re-exported directly on `package client` (see `client/types_gen.go`).

## Error Handling

Non-2xx responses return `*client.HTTPError`, which exposes the status code and raw response body:

```go
var httpErr *client.HTTPError
if errors.As(err, &httpErr) {
    fmt.Printf("HTTP %d: %s\n", httpErr.StatusCode, string(httpErr.Body))
}
```

HTTP `422` validation errors also unwrap via `errors.As` into `*client.HTTPValidationError` (supporting both string and integer array locations):

```go
var valErr *client.HTTPValidationError
if errors.As(err, &valErr) {
    for _, d := range valErr.Detail {
        fmt.Printf("Field %v: %s\n", d.Loc, d.Msg)
    }
}
```

Invalid or path-traversal segment inputs (e.g., `../`) are rejected client-side before any network call and match `errors.Is(err, client.ErrPathTraversal)`.

## Streaming

`StreamChatCompletion`, `StreamLegacyChatCompletion`, `StreamOpenAIChatCompletion`, `StreamOllamaChat`, and `StreamOllamaGenerate` handle both **Server-Sent Events (`data: ...` / `data: [DONE]`)** and **NDJSON** lines.

The `events` channel is always closed before `errs`, so ranging over `events` and then checking `<-errs` is completely race-free:

```go
events, errs := c.StreamChatCompletion(ctx, map[string]any{
    "model":    "gpt-4o-mini",
    "messages": []map[string]any{{"role": "user", "content": "Hello!"}},
    "stream":   true,
})

for event := range events {
    fmt.Printf("[%s] %s\n", event.Type, string(event.Data))
}
if err := <-errs; err != nil {
    log.Fatal(err)
}
```

See [examples/streaming/main.go](examples/streaming/main.go) for a complete runnable example with `SIGINT` cancellation.

## Examples

- [examples/basic/main.go](examples/basic/main.go) — Create a client, call public endpoints, and inspect `*client.HTTPError` / `*client.HTTPValidationError`.
- [examples/streaming/main.go](examples/streaming/main.go) — Stream chat completions with graceful shutdown on `Ctrl+C`.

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
