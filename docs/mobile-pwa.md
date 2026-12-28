# Mobile PWA conventions

The frontend is a first-class mobile web app. Desktop is a progressive enhancement.

## Viewport and layout (strict)

On mobile viewports:

- The app fills the **exact visible screen**: `html, body, #app { height: 100dvh; }`.
- **No width cap**, no outer page margins, no decorative gutters.
- `overflow: hidden` and `overscroll-behavior: none` on the shell so the page does not bounce. Scrolling is allowed only inside intentional panes (task list, notes list, settings).
- Safe-area inset is applied to the bottom nav (`env(safe-area-inset-bottom)`).

Centered-column layout (`max-width: 42rem`) applies only at `min-width: 768px`. See `frontend/src/input.css`.

Use `100dvh`, not `100vh`, so mobile browser chrome does not clip the bottom nav.

## Dark-mode first

- `index.html` starts with `class="dark"` on `<html>`.
- Theme tokens live in CSS; light mode is `html.light`.
- Settings persists the choice in `localStorage` key `amm.theme` (`frontend/src/theme.ts`).
- Default when unset is **dark**.

## App structure

Hash routes:

- `#/login` — email + magic code
- `#/tasks` — list + create form
- `#/notes` — list + create form
- `#/settings` — theme, API keys, outbox Retry/Discard, logout

Bottom navigation is Tasks / Notes / Settings. The login screen is full-bleed without the nav.

Source files are split by domain under `frontend/src/` and bundled by esbuild into `frontend/dist/app.js`. There is no client-side framework and no npm.

## Service worker lifecycle

Files: `frontend/static/sw.js`, `frontend/static/manifest.webmanifest`.

Caches:

- `SHELL_CACHE = amm-shell-v1` — `/`, `index.html`, `app.js`, `app.css`, manifest, icon
- `ASSET_CACHE = amm-assets-v1` — runtime GET assets

Install caches the shell and **does not** call `skipWaiting()`. A newly installed worker stays in `waiting` while the current page keeps running.

The page listens for `updatefound` / `reg.waiting` and shows an **Update available** banner. Only when the user taps **Apply** does the client `postMessage({type:"SKIP_WAITING"})`. The worker then `skipWaiting()`, `controllerchange` fires, and the page reloads.

API routes (`/api/*`, `/healthz`, `/version`) are **not** intercepted; the outbox and IndexedDB handle offline data.

Bump `SHELL_CACHE` (for example `amm-shell-v2`) when the shell asset list or caching strategy changes.

## IndexedDB read-through cache

`frontend/src/idb.ts`, database `amm-offline`:

| Store | Contents |
| --- | --- |
| `tasks` | Last successful `GET /api/tasks` payload |
| `notes` | Last successful `GET /api/notes` payload |
| `outbox` | Pending/failed mutations |
| `meta` | `last_prune` timestamp |

Read path:

1. Paint cached tasks/notes immediately.
2. Fetch the network.
3. Replace the cache and repaint on success.
4. If the network fails, keep showing the cache.

Pruning:

- At most once every **24 hours** (`PRUNE_GATE_MS`).
- Delete cache rows older than **30 days** (`CACHE_MAX_AGE_MS`).

## Offline mutation outbox

`frontend/src/outbox.ts`.

When a create/update/delete cannot reach the network, the client stores `{method, path, body}` in the outbox. Creates always include a `client_id` (UUID). The server treats `POST` with a duplicate `(user, client_id)` as success and returns the existing row, so replay is safe.

Flush runs on startup and on the `online` event. A failed replay marks the item `failed` and leaves it in the outbox.

Settings lists outbox items. Failed items expose:

- **Retry** — mark pending and flush again
- **Discard** — drop the item without sending

Do not auto-drop failed mutations; the user decides.

## Installability

`manifest.webmanifest` uses `display: standalone`, dark theme colors, and icons in `frontend/static/icons/` (SVG + 192/512 PNG). `apple-mobile-web-app-capable` is set for iOS home-screen use.

## Local development tips

```bash
make frontend
PORT=8780 ./bin/amm-server   # after make server
```

Service workers require `localhost` or HTTPS. Production HTTPS is terminated by Cloudflare Tunnel (`docs/deployment.md`).
