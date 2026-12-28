# alexandria-model-mobile

Canonical **reference model app** for Alexandria's mobile-first stack. Teammate bots and engineers should study this repository and copy its patterns: a single Go monolith, an npm-free TypeScript + Tailwind v4 PWA, dual SQLite/Postgres persistence, and Cloudflare Tunnel deployment.

The sample domain is a **Tasks & Notes tracker** hosted at [https://amm.dualwield.dev](https://amm.dualwield.dev).

Documentation is a first-class deliverable. Start here, then read the guides in [`docs/`](docs/).

## What this repo demonstrates

- **3-layer Go architecture:** HTTP transport (`internal/http`), domain services (`internal/auth`, `internal/tasks`, `internal/notes`, …), DB-agnostic persistence (`internal/store`).
- **Dual-target layout:** `cmd/server` (HTTP + embedded PWA, port `8780`) and `cmd/app` (Wails 3 shell reusing the same `frontend/`).
- **100% npm-free frontend:** `make frontend` uses standalone **esbuild** and **Tailwind CSS v4** CLIs pinned into gitignored `.tools/`. There is no `package.json`.
- **Mobile-first offline PWA:** `100dvh` layout, dark-mode first, versioned service worker with a user-controlled update banner, IndexedDB read-through cache, and an idempotent mutation outbox keyed by `client_id`.
- **Auth:** email magic-code login (HTTP-only cookie) for humans; SHA-256 hashed Bearer API keys for the `agent` role.
- **Discovery:** `GET /healthz`, `GET /version`, `GET /api/openapi.json`, `GET /api/capabilities`.

## Quickstart

Requirements: Go 1.22+, `make`, `curl`, `tar`. Node/npm are **not** required.

```bash
make frontend          # downloads pinned CLIs into .tools/ and writes frontend/dist/
make run               # builds bin/amm-server and listens on :8780
```

Open http://localhost:8780. Request a login code; the default `EMAIL_SENDER=log` adapter prints the 6-digit code to the server log.

```bash
# optional: run the shared store contract against Postgres
TEST_POSTGRES_DSN='postgres://amm:amm@127.0.0.1:5432/amm_test?sslmode=disable' go test ./internal/store/postgres
```

Useful Make targets: `make tools`, `make frontend`, `make server`, `make test`, `make vet`, `make check-npm-free`.

## Architecture at a glance

```
Browser / Wails webview
        │
        ▼
 cmd/server  or  cmd/app          Layer 1  internal/http
        │                         thin handlers, auth middleware, OpenAPI
        ▼
 internal/auth|tasks|notes|email|config     Layer 2  domain + adapters
        │
        ▼
 internal/store  →  sqlite | postgres       Layer 3  persistence
```

`frontend/embed.go` embeds `frontend/dist/` into the Go binary. `cmd/app` without `-tags wails` starts the same HTTP server so `go build ./...` works in Linux CI without native Wails headers.

## Guides

| Document | Contents |
| --- | --- |
| [docs/architecture.md](docs/architecture.md) | 3-layer Go design, dual-target `cmd/server` + `cmd/app`, npm-free frontend pipeline |
| [docs/database.md](docs/database.md) | `store.Store`, SQLite vs Postgres, migrations, adding a backend |
| [docs/mobile-pwa.md](docs/mobile-pwa.md) | Viewport rules, theming, service worker updates, IndexedDB + outbox |
| [docs/deployment.md](docs/deployment.md) | Docker, Cloudflare Tunnel (`amm.dualwield.dev`), `SECRETS_DIR` |
| [docs/agent-guide.md](docs/agent-guide.md) | Checklist for bots cloning this repo |

## API discovery

Unauthenticated:

- `GET /healthz` — process + database ping
- `GET /version` — name and version
- `GET /api/openapi.json` — full route list with schemas and enums
- `GET /api/capabilities` — auth-aware capability map

Authenticated humans use the `amm_session` cookie. Agents send `Authorization: Bearer amm_…`.

## License

[Unlicense](LICENSE) — public domain.
