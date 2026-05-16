# PROJECT KNOWLEDGE BASE

**Generated:** 2026-05-15
**Commit:** 3016608
**Branch:** main

## OVERVIEW

Go client/SDK module for the [Open WebUI](https://github.com/open-webui/open-webui) REST API. Greenfield — no Go code exists yet. The sole source of truth is `openapi.json` (449KB, OpenAPI 3.1.0).

## STRUCTURE

```
openwebui-go/
├── openapi.json   # 462 endpoints, 272 schemas, 29 domain tags
├── README.md      # 2-line placeholder
└── LICENSE        # MIT, (c) 2026 Tom Mackie III
```

**No `go.mod`, `cmd/`, `pkg/`, `internal/`, or `*.go` files exist yet.**

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| API surface definition | `openapi.json` | 423 paths, 462 endpoints, 272 component schemas |
| Auth scheme | `openapi.json` → `securitySchemes.HTTPBearer` | All endpoints except ~23 public ones require Bearer token |
| Domain tag list | `openapi.json` → `paths.*.*.tags` | 29 tags: analytics, audio, auths, automations, calendars, channels, chats, configs, evaluations, files, folders, functions, groups, images, knowledge, memories, models, notes, ollama, openai, pipelines, prompts, retrieval, skills, tasks, terminals, tools, users, utils |
| Schema definitions | `openapi.json` → `components.schemas` | 272 schemas (request forms, response models, config structs) |
| Git remote | `git@github.com:notfixingit3/openwebui-go.git` | Single commit, main branch |

## API DOMAIN MAP

| Tag | Endpoints | Key Operations |
|-----|-----------|----------------|
| ollama | 43 | Proxy: chat, generate, embeddings, pull/push/copy models, OpenAI-compatible routes |
| chats | 42 | CRUD, archive, share, clone, tag, search, pinned, folder, stats |
| channels | 28 | Messaging, threads, reactions, webhooks, members |
| auths | 21 | signin, signup, OAuth, LDAP, API keys, password/profile update |
| users | 21 | CRUD, groups, permissions, settings, profile images, OAuth sessions |
| configs | 20 | Server config, banners, connections, code execution, terminal/tool servers |
| functions | 17 | Plugin functions, valves, toggle, sync |
| knowledge | 17 | Knowledge bases, files, search, reindex, access control |
| prompts | 17 | Prompt templates, history, versioning, tags, access |
| retrieval | 16 | RAG: embeddings, process file/text/web/youtube, query collections |
| evaluations | 16 | Feedback, leaderboard, config |
| tools | 15 | Tool plugins, valves, access, load from URL |
| models | 14 | CRUD, tags, profile images, base models, import/export/sync |
| openai | 12 | OpenAI-compatible proxy, chat completions, audio, responses |
| files | 12 | Upload, content retrieval, processing, search |
| tasks | 11 | Auto-title, emoji, tags, follow-up, MOA completions |
| groups | 10 | CRUD, user membership, export |
| skills | 9 | CRUD, access, toggle, export |
| notes | 9 | CRUD, pin, search, access |
| pipelines | 8 | Add, upload, valves |
| automations | 8 | CRUD, toggle, runs |
| analytics | 8 | Daily stats, messages, models, tokens, users, summary |
| terminals | 8 | Terminal server proxy (CRUD-style REST) |
| calendars | 13 | CRUD, events, RSVP |
| images | 6 | Generation, edit, config |
| audio | 6 | TTS, STT, voices, config |
| memories | 7 | CRUD, query, reset |
| folders | 7 | CRUD, parent, expanded state |
| utils | 6 | DB download, code execute/format, markdown, PDF, gravatar |
| (untagged) | 35 | Health, version, webhook, OAuth callbacks, manifest, chat completions proxy |

## CONVENTIONS

- **No Go conventions established yet** — project is at commit zero
- **Go toolchain available**: go1.26.2 linux/amd64
- **API versioning**: All v1 endpoints under `/api/v1/`, legacy under `/api/`
- **Auth**: Bearer token (`Authorization: Bearer <key>`) on ~439/462 endpoints
- **OpenAPI spec version**: 3.1.0 (uses `nullable`, `$ref` in requestBody)

## ANTI-PATTERNS (THIS PROJECT)

- **DO NOT** put `main.go` at project root — use `cmd/<binary>/main.go`
- **DO NOT** create a flat `handlers` package for 462 endpoints — split by domain tag (29+ packages)
- **DO NOT** make all packages public — use `internal/` for server implementation; `pkg/` only for client SDK
- **DO NOT** generate full server stubs from OpenAPI — generate types + server interface only, implement handlers manually
- **DO NOT** create multi-module repo — single `go.mod` is correct even at this scale
- **DO NOT** skip `openapi.json` in git — it must be tracked for reproducible code generation

## UNIQUE STYLES

- Project defined entirely by an upstream OpenAPI spec (not hand-designed API)
- Dual proxy architecture: Ollama (`/ollama/*`) + OpenAI (`/openai/*`) forwarding alongside native CRUD endpoints
- Plugin ecosystem: functions, tools, skills, pipelines all share a "valves" configuration pattern

## COMMANDS

```bash
# TBD — no go.mod yet. After scaffolding:
go mod init github.com/notfixingit3/openwebui-go
go mod tidy
go build ./...
go test ./...
```

## NOTES

- `openapi.json` is currently **untracked** in git — must be `git add`ed before code generation
- No `.gitignore` exists — create before first `go build` (exclude binary, `*.exe`, IDE dirs)
- Repository: `git@github.com:notfixingit3/openwebui-go.git`, author: Tom Mackie III
- Upstream project: https://github.com/open-webui/open-webui (Python/FastAPI)
