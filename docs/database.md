# Database

Persistence is Layer 3. Domain and HTTP code depend on `store.Store`, never on SQLite or Postgres packages.

## The contract

`internal/store/store.go` composes small interfaces:

- `UserStore`
- `MagicCodeStore`
- `SessionStore`
- `APIKeyStore`
- `TaskStore`
- `NoteStore`
- `Ping` / `Close`

Shared models and enums live in `internal/store/models.go` (`RoleUser`, `RoleAgent`, `PriorityLow|Medium|High`). Sentinel errors live in `internal/store/errors.go` (`ErrNotFound`, `ErrConflict`).

Tags are stored as JSON text (SQLite) or `JSONB` (Postgres) and encoded with `store.EncodeTags` / `DecodeTags`.

IDs are hex strings generated in Go (`internal/ids`), so both backends share the same key type.

## SQLite (default)

Package: `internal/store/sqlite`  
Driver: pure-Go `modernc.org/sqlite` (no CGO).

`sqlite.Open(path)`:

1. Creates the parent directory.
2. Opens with `foreign_keys(1)`, `journal_mode(WAL)`, `busy_timeout(5000)`.
3. Sets `MaxOpenConns(1)` (SQLite writer safety).
4. Applies idempotent migrations from `internal/store/sqlite/migrations/*.sql`.

Default path: `./data/amm.db` (`SQLITE_PATH`).

## Postgres

Package: `internal/store/postgres`  
Driver: `github.com/jackc/pgx/v5/stdlib`.

`postgres.Open(dsn)` pings, then applies `internal/store/postgres/migrations/*.sql`. Select with:

```bash
DB_DRIVER=postgres
POSTGRES_DSN=postgres://user:pass@host:5432/amm?sslmode=disable
```

`DATABASE_URL` is accepted as an alias. Either value may come from `SECRETS_DIR`.

Boolean columns are native `BOOLEAN`. Timestamps are `TIMESTAMPTZ`. The Go models still use `time.Time` and `[]string` tags so Layers 1–2 stay identical.

## Migrations

Both adapters:

- Create `schema_migrations(version TEXT PRIMARY KEY)` if needed.
- Apply each `00N_*.sql` file once, in lexical order.
- Re-opening the database is safe (`CREATE TABLE IF NOT EXISTS` plus the version table).

To add a migration:

1. Add `internal/store/sqlite/migrations/002_….sql` **and** the Postgres equivalent.
2. Keep column names aligned with the Go models.
3. Extend `storetest` if the contract grew.
4. Run `go test ./internal/store/...` and, if available, Postgres with `TEST_POSTGRES_DSN`.

## Shared contract tests

`internal/store/storetest.Run(t, store)` exercises users, magic codes, sessions, API keys, tasks (including `client_id` lookup), and notes.

- SQLite runs by default (`internal/store/sqlite/sqlite_test.go`).
- Postgres runs only when `TEST_POSTGRES_DSN` is set (`internal/store/postgres/postgres_test.go`). The Postgres test truncates domain tables first so the contract is repeatable.

This suite is the proof that Layers 1 and 2 are DB-agnostic: if a new backend passes `storetest`, the HTTP server can use it without handler changes.

## Adding a domain store

Example: add `LabelStore`.

1. Add the model to `internal/store/models.go`.
2. Add `LabelStore` to `store.go` and embed it in `Store`.
3. Implement it in **both** `sqlite` and `postgres`.
4. Add contract cases in `storetest`.
5. Add a Layer 2 service and Layer 1 handlers.
6. Update `internal/http/openapi.json` and `GET /api/capabilities`.

Do not import `database/sql` from handlers or domain services.

## Adding a database backend

1. Create `internal/store/<name>/` implementing every `Store` method.
2. Add idempotent migrations.
3. Add a `storetest` runner.
4. Teach `internal/app.openStore` and `internal/config` about the new `DB_DRIVER` value.
5. Document the DSN in `docs/deployment.md`.

## Configuration cheat sheet

| Variable | Default | Meaning |
| --- | --- | --- |
| `DB_DRIVER` | `sqlite` | `sqlite` or `postgres` |
| `SQLITE_PATH` | `./data/amm.db` | SQLite file |
| `POSTGRES_DSN` | empty | Postgres DSN |
| `DATABASE_URL` | empty | Alias for `POSTGRES_DSN` |
| `TEST_POSTGRES_DSN` | empty | Enables Postgres contract tests |
