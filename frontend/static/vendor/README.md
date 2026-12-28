# Vendored browser libraries

This directory is reserved for third-party browser libraries that must ship with the PWA.

Rules:

- Do **not** add `package.json`, `package-lock.json`, or `node_modules`.
- Drop already-built files here (for example `some-lib.min.js`) and load them from `index.html` or import them from TypeScript if they are ES modules.
- Prefer zero dependencies. The reference app currently vendors nothing.

The frontend build (`make frontend`) copies `frontend/static/` into `frontend/dist/`.
