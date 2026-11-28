# Contributing to `openwebui-go`

Thank you for contributing to `openwebui-go`!

## Prerequisites

- **Go 1.26+**
- Optional local analysis tools: `golangci-lint` (v2+) and `govulncheck`

## Common Commands

```bash
# Regenerate schema structs (internal/gen) and client type aliases (client/types_gen.go)
make generate

# Pull a fresh openapi.json from a running Open WebUI server and regenerate types
OPENWEBUI_URL=http://localhost:8080 make update-spec

# Run formatting, go vet, example builds, and race-enabled tests
make check

# Run static analysis and vulnerability checks
make lint
make vuln
```

## Guidelines

1. **Zero external dependencies:** Keep `go.mod` free of third-party runtime packages unless strictly discussed first.
2. **Generated files:** Never hand-edit `internal/gen/*_types.go` or `client/types_gen.go`. Update `cmd/gentypes/main.go` and run `make generate`.
3. **Public types:** Exported `*client.Client` methods must use public types in `package client` (including aliases from `client/types_gen.go`), never raw `gen.*` qualifiers.
4. **Testing:** Every new or updated endpoint should assert exact HTTP method, exact `r.URL.Path`, query parameters, auth header behavior (`do` vs `doPublic`), and `*client.HTTPError` handling.
