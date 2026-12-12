# PROJECT KNOWLEDGE BASE

**Updated:** 2026-12-12  
**Module:** `github.com/notfixingit3/openwebui-go`  
**Go Version:** `1.26+` (zero external dependencies)

## OVERVIEW

Complete, zero-dependency Go client SDK for the [Open WebUI](https://github.com/open-webui/open-webui) REST API. Covers all **462 OpenAPI operations** across **29 domain tags** plus untagged system/OAuth routes, generated from `openapi.json` (OpenAPI 3.1.0).

## STRUCTURE

```
openwebui-go/
├── client/                  # Public SDK package (import ".../openwebui-go/client")
│   ├── client.go            # Config, Client, unified HTTP pipeline, URL escaping, streaming multipart
│   ├── errors.go            # HTTPError, HTTPValidationError (422 errors.As), ErrPathTraversal
│   ├── streaming.go         # SSE + NDJSON event streaming (StreamResponse, StreamChatCompletion, Ollama)
│   ├── types_gen.go         # Generated public type aliases (type ChatForm = gen.ChatForm, ...)
│   ├── system.go            # Root/legacy /api/*, /oauth/*, /cache/*, /manifest.json, /opensearch.xml
│   ├── <domain>.go          # 29 domain endpoint files (chats.go, models.go, ollama.go, openai.go, ...)
│   └── *_test.go            # Unit, security, SSE, and 462-operation OpenAPI coverage tests
├── cmd/gentypes/            # OpenAPI 3.1 schema generator -> internal/gen/*_types.go + client/types_gen.go
├── internal/gen/            # Generated struct definitions for all 272 OpenAPI schemas (DO NOT EDIT)
├── examples/                # Runnable examples (examples/basic, examples/streaming)
├── scripts/update-spec.sh   # Pulls fresh openapi.json, regenerates types, verifies endpoint coverage
├── test/                    # External integration/mock-server test suite (package test_test)
├── openapi.json             # Tracked OpenAPI 3.1.0 source of truth (423 paths, 462 operations, 272 schemas)
├── .github/workflows/ci.yml # CI: actions/checkout@v7, actions/setup-go@v7, Go 1.26.x + 1.27.x matrix, golangci-lint, govulncheck
├── Makefile                 # Developer targets: generate, update-spec, fmt, vet, lint, vuln, test, check
└── .golangci.yml            # golangci-lint v2 configuration
```

## CONVENTIONS & INVARIANTS

- **Zero external dependencies:** Use Go stdlib (`net/http`, `encoding/json`, `mime/multipart`, `bufio`) only.
- **Public type visibility:** Never expose raw `gen.*` qualifiers in exported `*client.Client` signatures. `cmd/gentypes` generates public aliases in `client/types_gen.go` (skipping the 6 custom types defined in `client/errors.go` and `client/models.go`).
- **Single HTTP pipeline:** Route requests through `do`, `doPublic`, `doQuery`, `doQueryPublic`, `doSubpath`, `doBytes`, `doBytesPublic`, `doBytesSubpath`, `doStreamBody`, or `doMultipartUpload` in `client/client.go`. **Never** pre-call `c.buildURL(...)` before passing a path to `do*` helpers.
- **Security invariants:**
  - Single-segment path parameters (`{id}`, `{user_id}`, `{model_id}`, etc.) are escaped via `url.PathEscape` and reject empty/dot-segments (`.`, `..`, `\`) with `ErrPathTraversal`.
  - Multi-segment wildcard routes (`OpenAIProxy`, `ProxyTerminal`, `GetCacheFile`) must use `doSubpath` / `doBytesSubpath` which allow `/` while rejecting `.`, `..`, and `\`.
  - Multipart uploads (`UploadFile`, `UploadModel`, `UploadPipeline`, `TranscribeAudio`) stream via `io.Pipe` rather than buffering whole files in memory.
  - `Config` and `Client` redact `APIKey` in `String()` / `GoString()`.
- **Generated files:** Never manually edit `internal/gen/*_types.go` or `client/types_gen.go`. Edit `cmd/gentypes/main.go` and run `make generate`.
- **Git commits:** Never include `Co-authored-by:` trailers or any co-author attribution in commit messages.

## COMMANDS

```bash
go run ./cmd/gentypes          # Regenerate internal/gen/*_types.go + client/types_gen.go
./scripts/update-spec.sh       # Fetch updated openapi.json + regenerate + check coverage
go vet ./...                   # Static vet
go test -race ./...            # Full test suite with race detector
golangci-lint run ./...        # Lint (v2)
govulncheck ./...              # Vulnerability check
```
