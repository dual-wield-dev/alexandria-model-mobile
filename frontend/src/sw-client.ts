import { SW_URL, UPDATE_EVENT } from "./constants";

let waitingWorker: ServiceWorker | null = null;

/** Register the service worker and surface updates without skipWaiting. */
export function registerServiceWorker(): void {
  if (!("serviceWorker" in navigator)) return;
  window.addEventListener("load", () => {
    void navigator.serviceWorker.register(SW_URL).then((reg) => {
      if (reg.waiting) {
        waitingWorker = reg.waiting;
        window.dispatchEvent(new Event(UPDATE_EVENT));
      }
      reg.addEventListener("updatefound", () => {
        const worker = reg.installing;
        if (!worker) return;
        worker.addEventListener("statechange", () => {
          if (worker.state === "installed" && navigator.serviceWorker.controller) {
            waitingWorker = worker;
            window.dispatchEvent(new Event(UPDATE_EVENT));
          }
        });
      });
    });
  });

  let refreshing = false;
  navigator.serviceWorker.addEventListener("controllerchange", () => {
    if (refreshing) return;
    refreshing = true;
    window.location.reload();
  });
}

/** Apply a waiting service worker after the user accepts the banner. */
export function applyServiceWorkerUpdate(): void {
  waitingWorker?.postMessage({ type: "SKIP_WAITING" });
}
