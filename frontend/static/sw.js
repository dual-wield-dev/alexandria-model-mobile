/* Alexandria Mobile Model service worker.
 * SHELL_CACHE holds the versioned app shell. ASSET_CACHE holds runtime assets.
 * Updates wait for the user: this worker never calls skipWaiting() on install.
 */
const SHELL_CACHE = "amm-shell-v1";
const ASSET_CACHE = "amm-assets-v1";
const SHELL_URLS = ["/", "/index.html", "/app.js", "/app.css", "/manifest.webmanifest", "/icons/icon.svg"];

self.addEventListener("install", (event) => {
  event.waitUntil(
    caches.open(SHELL_CACHE).then((cache) => cache.addAll(SHELL_URLS)).then(() => {
      /* Intentionally no skipWaiting(); the page shows an Update available banner. */
    }),
  );
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches.keys().then((keys) =>
      Promise.all(
        keys
          .filter((key) => key !== SHELL_CACHE && key !== ASSET_CACHE)
          .map((key) => caches.delete(key)),
      ),
    ).then(() => self.clients.claim()),
  );
});

self.addEventListener("message", (event) => {
  if (event.data && event.data.type === "SKIP_WAITING") {
    self.skipWaiting();
  }
});

self.addEventListener("fetch", (event) => {
  const req = event.request;
  if (req.method !== "GET") return;
  const url = new URL(req.url);
  if (url.origin !== self.location.origin) return;
  if (url.pathname.startsWith("/api/") || url.pathname === "/healthz" || url.pathname === "/version") {
    return;
  }
  event.respondWith(cacheFirst(req));
});

async function cacheFirst(req) {
  const cached = await caches.match(req);
  if (cached) return cached;
  try {
    const res = await fetch(req);
    const cache = await caches.open(ASSET_CACHE);
    cache.put(req, res.clone());
    return res;
  } catch (err) {
    const fallback = await caches.match("/index.html");
    if (fallback) return fallback;
    throw err;
  }
}
