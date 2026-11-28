# Security Policy

## Supported Versions

Only the latest minor release on `main` receives security updates.

| Version | Supported |
| ------- | --------- |
| `v0.2.x` / `main` | :white_check_mark: |
| `< v0.2.0` | :x: |

## Reporting a Vulnerability

Please **do not** open public GitHub issues for suspected security vulnerabilities.

Instead, report vulnerabilities privately via **GitHub Security Advisories** on the repository:
<https://github.com/notfixingit3/openwebui-go/security/advisories/new>

Include:
1. A description of the vulnerability and its potential impact.
2. Minimal Go reproduction code or steps to trigger the issue.
3. Affected SDK version(s) and Go toolchain version.

## SDK Security Controls

- **Zero third-party runtime dependencies:** Built exclusively on the Go standard library.
- **Path-traversal protection:** Single-segment URL path parameters are escaped with `url.PathEscape` and dot-segments (`.`, `..`, `\`) are rejected with `client.ErrPathTraversal` before any network call is made.
- **Scheme & redirect safety:** `client.New` enforces `http`/`https` schemes with a non-empty host, and the default `http.Client` strips `Authorization` headers across cross-host or `https` → `http` downgrade redirects.
- **Bounded memory reads & streaming uploads:** Buffered responses enforce `Config.MaxResponseBytes` (64 MiB default), multipart uploads stream via `io.Pipe`, and large downloads provide `io.ReadCloser` streaming variants (`GetFileContentStream`, `DownloadDBStream`).
- **Credential redaction:** `Config` and `*Client` implement `fmt.Stringer` and `fmt.GoStringer` with `APIKey` redacted so accidental `%v` / `%+v` / `%#v` formatting does not leak Bearer tokens.
- **Transport security recommendation:** Always use `https://` `BaseURL` endpoints in production when authenticating with Bearer tokens.
