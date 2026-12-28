# Deployment

Alexandria Mobile Model is cloud-agnostic: a container on a private Docker network, published to the internet only through a **Cloudflare Tunnel**. The reference hostname is `amm.dualwield.dev`.

This app is self-hosted. It is not published through Grok Build.

## Image

The multi-stage `Dockerfile`:

1. **frontend** — Debian + `make frontend` (standalone esbuild + Tailwind; no npm install).
2. **build** — `golang:1.22` compiles `cmd/server` with the generated `frontend/dist` embedded.
3. **runtime** — distroless static image, non-root, `PORT=8780`, SQLite at `/data/amm.db`.

```bash
docker build -t amm:local .
```

## Compose topology

`deploy/docker-compose.yml`:

- Service `amm` — the app. **No host ports.** `expose: 8780` only.
- Service `cloudflared` — Cloudflare Tunnel connector.
- Network `tunnel` — shared private bridge (`amm-tunnel`).
- Volume `amm-data` — SQLite files.
- `SECRETS_DIR` mounted read-only at `/run/secrets/amm`.

cloudflared routes:

```
https://amm.dualwield.dev  →  http://amm:8780
```

Configure that public hostname on the tunnel (Cloudflare Zero Trust dashboard or `cloudflared tunnel route dns`). The origin is plain HTTP on the Docker network; TLS stops at Cloudflare. Set `PUBLIC_URL=https://amm.dualwield.dev` and `COOKIE_SECURE=true` so session cookies are marked Secure.

## Secrets (`SECRETS_DIR`)

Do not put real secrets in `docker-compose.yml` or git.

1. Copy `deploy/.env.example` to `deploy/.env` (gitignored) for non-secret compose variables.
2. Create a secrets directory, for example `deploy/secrets/`.
3. Write one file per secret, named after the variable:

```
deploy/secrets/AUTH_PEPPER
deploy/secrets/TUNNEL_TOKEN
deploy/secrets/POSTGRES_DSN    # only if DB_DRIVER=postgres
```

4. Point compose at it: `SECRETS_DIR=./secrets` (relative to `deploy/`).

The Go process uses `envOrSecret`: environment wins; otherwise it reads `SECRETS_DIR/AUTH_PEPPER` (and similar). `AUTH_PEPPER` must be a long random string in production. The development default is logged as a warning.

`TUNNEL_TOKEN` can be supplied as a compose env var for local experiments; production should prefer a secret file or the platform secret store. Never commit tokens.

## Bring-up

```bash
cd deploy
cp .env.example .env
mkdir -p secrets
openssl rand -hex 32 > secrets/AUTH_PEPPER
# write the Cloudflare tunnel token to secrets/TUNNEL_TOKEN or TUNNEL_TOKEN in .env
docker compose up -d --build
```

Verify from the host (the app has no published port; exec into the network or use the public hostname):

```bash
docker compose exec amm /app/amm-server   # already running as entrypoint
curl -fsS https://amm.dualwield.dev/healthz
curl -fsS https://amm.dualwield.dev/version
curl -fsS https://amm.dualwield.dev/api/openapi.json
```

## Postgres option

Run Postgres on the same `tunnel` (or a dedicated data) network, set `DB_DRIVER=postgres`, and put the DSN in `SECRETS_DIR/POSTGRES_DSN`. The app applies Postgres migrations on boot.

## Email

The reference image uses `EMAIL_SENDER=log`. Before real users, implement `email.Sender` with SMTP or a transactional API and inject credentials through `SECRETS_DIR`. Do not log login codes in production.

## Health and upgrades

- Liveness: `GET /healthz`
- Version: `GET /version`
- Rebuild the image and `docker compose up -d` to upgrade. SQLite data remains on `amm-data`.
- Bump the service worker `SHELL_CACHE` when shipping frontend shell changes so clients see the update banner.

## Local (no Docker)

```bash
make run
# http://localhost:8780
```

Use this for development. Production should keep the origin off the public internet and expose only the tunnel hostname.
