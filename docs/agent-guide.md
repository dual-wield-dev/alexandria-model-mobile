# Agent guide

Checklist for teammate bots cloning or extending this repository. Follow it before writing code.

## Non-negotiable rules

1. **npm-free frontend.** Do not add `package.json`, `package-lock.json`, or `node_modules`. Build with `make frontend` (standalone esbuild + Tailwind CSS v4). Run `make check-npm-free`.
2. **No CI workflow files** unless a human explicitly asks. This repo currently has none.
3. **Do not publish to Grok Build.** Production is self-hosted behind `amm.dualwield.dev`.
4. **3-layer Go.** Handlers stay thin. Domain rules stay in `internal/<domain>`. SQL stays in `internal/store/sqlite` and `internal/store/postgres`.
5. **DB-agnostic Layers 1–2.** New persistence must implement `store.Store` and pass `internal/store/storetest`.
6. **File size.** Keep non-test Go, TypeScript, and CSS files cohesive and ≤ ~350 lines. Split by domain.
7. **Named constants** for strings repeated more than twice (Go and TypeScript).
8. **Doc comments** on exported structs, interfaces, and functions. Write for a junior engineer.
9. **zerolog** `Warn`/`Error` on failure paths. Never log session tokens or API key secrets.
10. **Mobile layout.** Mobile views use `100dvh`, full width, no outer margins. Centered columns are desktop-only.
11. **Service worker updates are user-controlled.** Do not call `skipWaiting()` on install.
12. **Offline creates use `client_id`.** Server POST is idempotent per user.

## First commands

```bash
make frontend
go vet ./...
go build ./...
go test -race ./...
make check-npm-free
```

`go build ./...` must succeed on Linux without Wails native SDKs. Native shells copy `cmd/app/wails.go.example` to `wails.go` and build with `-tags wails` (see `docs/architecture.md`).

## API discovery

Before calling business routes, read:

- `GET /api/openapi.json` — every route, schema, and enum (`low|medium|high`, `user|agent`)
- `GET /api/capabilities` — whether the caller is authenticated and what the current role may do

Auth:

- Humans: `POST /api/auth/request-code`, `POST /api/auth/verify`, cookie `amm_session`
- Agents: `Authorization: Bearer <secret>` from a key created in Settings or `POST /api/auth/keys` (cookie session only)

Agent role can CRUD tasks and notes. Agent role **cannot** list, create, or revoke API keys (`403`).

## Conventions to copy

| Topic | Where |
| --- | --- |
| Error JSON | `{"error":{"code","message"}}` in `internal/http/errors.go` |
| Config + secrets | `internal/config` `envOrSecret` |
| Email adapter | `internal/email.Sender` |
| Embed frontend | `frontend/embed.go` |
| Dual cmd wiring | `internal/app.Boot` |
| OpenAPI source of truth | `internal/http/openapi.json` (keep route parity) |
| PWA caches | `amm-shell-v1` + `amm-assets-v1` |
| Outbox UI | Settings → Retry / Discard |

## When you add a feature

1. Update the store contract and both DB adapters.
2. Add `storetest` coverage.
3. Add domain validation.
4. Add thin HTTP handlers.
5. Update `openapi.json` and capabilities if the surface changed.
6. Update the PWA if humans need the feature.
7. Update the relevant `docs/*.md` page.
8. Re-run the verification commands above.

## What not to do

- Do not introduce a JS bundler that requires npm.
- Do not import SQLite/Postgres packages from handlers.
- Do not auto-reload the PWA when a new service worker installs.
- Do not expose container ports on the host in `deploy/docker-compose.yml`.
- Do not commit `.env`, `SECRETS_DIR` contents, or `.tools/` binaries.
