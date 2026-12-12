# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed
- CI: bumped `actions/checkout` v4 -> v7 and `actions/setup-go` v5 -> v7 in all jobs of `.github/workflows/ci.yml`.

### Fixed
- CI: added `check-latest: true` to every `actions/setup-go` step so each Go line (`1.26.x`, `1.27.x`) resolves to its newest patch release instead of a stale runner-cached one (Go 1.27.4 triggered reachable stdlib vulnerabilities in `govulncheck`, e.g. GO-2026-7052, fixed in 1.27.5).

## [0.2.0] - 2026-11-28

### Added
- Re-exported all 266 OpenAPI schema structs directly in `package client` (`client/types_gen.go`) via `cmd/gentypes` so external consumers only need to import `client`.
- Implemented all 30 previously missing OpenAPI routes (`client/system.go`, `ListChats`), achieving 100% coverage of all 462 OpenAPI operations (`ChatCompletion`, `GenerateLegacyChatCompletion`, `ChatCompleted`, `ChatAction`, `CreateEmbeddings`, `CreateLegacyEmbeddings`, `GenerateMessages`, `GenerateLegacyMessage`, `GetAllModels`, `GetAllModelsLegacy`, `GetBaseModelsLegacy`, `UnloadModelLegacy`, `ListActiveTasks`, `ListTasksByChatID`, `StopTasksByChatID`, `StopTask`, `GetCurrentUsage`, `GetAppLatestReleaseVersion`, `GetAppChangelog`, `GetManifest`, `GetOpenSearchXML`, `GetWebhookURL`, `UpdateWebhookURL`, `GetCacheFile`, and OAuth login/callback/authorize endpoints).
- Added `StreamLegacyChatCompletion` (`POST /api/chat/completions`) and `StreamOpenAIChatCompletion` (`POST /openai/chat/completions`), plus full Server-Sent Events (`data: ...`, `event: ...`, `data: [DONE]`) support alongside NDJSON in `StreamResponse`.
- Added `GetFileContentStream` and `DownloadDBStream` (`io.ReadCloser`) for unbounded large file downloads, and `Config.MaxResponseBytes` (64 MiB default) for buffered responses.
- Added `client.ErrPathTraversal`, `SECURITY.md`, `CONTRIBUTING.md`, `Makefile`, `scripts/update-spec.sh`, `.golangci.yml`, and `.github/dependabot.yml`.
- Added OpenAPI 462-operation coverage tests, reflection contract tests across all exported methods, security unit tests, and `cmd/gentypes` unit tests (`client` coverage increased from 37.6% to 97.1%).

### Changed
- Bumped minimum Go version in `go.mod` to `1.26` (tested across Go `1.26.x` and `1.27.x` in CI).
- Updated `UpdateProfile` to accept `*UpdateProfileForm` and return `(*UserProfileImageResponse, error)` matching the OpenAPI schema.
- Updated `GetLDAPConfig` to return `(map[string]any, error)` instead of discarding the response body.
- Updated `Speech` and `GenerateOpenAISpeech` to return `([]byte, error)` for binary audio payloads.
- Updated `GetPromptHistoryDiff` to accept `fromID` and `toID` query parameters, and `GetPromptHistory` to accept an optional `page` parameter.

### Fixed
- Fixed 14 endpoints that double- or triple-invoked `buildURL` before calling `doQuery`, `doRaw`, or `doMultipart`.
- Fixed `DownloadChatPDF` dropping its `ChatTitleMessagesForm` request payload.
- Fixed `GetCalendarEventsOptions` serializing `CalendarIDs` under numeric index keys instead of `calendar_ids`.
- Fixed `HTTPValidationError` to implement `error` and `Unwrap()`, support `errors.As(err, &valErr)` on HTTP 422 `*HTTPError` responses, and unmarshal integer array indices in `ValidationError.Loc`.
- Fixed default `Stream*` requests being aborted after 30 seconds by `http.Client.Timeout`, removed the concurrent `resp.Body.Close()` race in `StreamResponse`, and guaranteed `events` closes before `errCh`.
- Fixed `ci.yml` `gofmt -l .` step so unformatted Go files fail CI.

### Security
- Escaped single-segment path parameters with `url.PathEscape` and rejected empty or dot-segment traversal inputs (`.`, `..`, `\`) with `client.ErrPathTraversal`.
- Validated `BaseURL` scheme (`http`/`https`) and non-empty host in `client.New`, and stripped `Authorization` headers on cross-host or `https` → `http` downgrade redirects.
- Replaced in-memory `bytes.Buffer` multipart uploads with streaming `io.Pipe` uploads across `UploadFile`, `UploadModel`, `UploadModelWithURL`, `UploadPipeline`, and `TranscribeAudio`.
- Redacted `APIKey` in `Config` and `Client` `String()` / `GoString()` output and truncated oversized raw bodies in `HTTPError.Error()`.

## [0.1.2] - 2026-05-16

### Initial Release
- Initial Open WebUI Go SDK covering 29 domain tags, `cmd/gentypes` schema generator, streaming helpers, and runnable examples.
