import { api, HttpError } from "./api";
import {
  API_ME,
  ROUTE_LOGIN,
  ROUTE_NOTES,
  ROUTE_SETTINGS,
  ROUTE_TASKS,
  UPDATE_EVENT,
} from "./constants";
import { pruneCacheIfDue } from "./idb";
import { startOutboxLoop } from "./outbox";
import { applyServiceWorkerUpdate, registerServiceWorker } from "./sw-client";
import { bootTheme } from "./theme";
import { renderLogin } from "./views/login";
import { renderNotes } from "./views/notes";
import { renderSettings } from "./views/settings";
import { renderTasks } from "./views/tasks";

const app = document.getElementById("app");
if (!app) throw new Error("missing #app");

bootTheme();
registerServiceWorker();
startOutboxLoop();
void pruneCacheIfDue();

let authed = false;

function shell(): { view: HTMLElement; nav: HTMLElement } {
  app!.replaceChildren();
  const frame = document.createElement("div");
  frame.className = "app-frame";
  const banner = document.createElement("div");
  banner.id = "update-banner";
  banner.className = "hidden shrink-0 bg-amber-500 px-4 py-2 text-sm text-slate-950";
  banner.append("Update available. ");
  const apply = document.createElement("button");
  apply.className = "font-semibold underline";
  apply.textContent = "Apply";
  apply.addEventListener("click", () => applyServiceWorkerUpdate());
  banner.append(apply);

  const view = document.createElement("main");
  view.className = "min-h-0 flex-1";
  const nav = document.createElement("nav");
  nav.className = "app-nav";
  nav.style.color = "var(--amm-text)";
  nav.append(navLink("Tasks", ROUTE_TASKS), navLink("Notes", ROUTE_NOTES), navLink("Settings", ROUTE_SETTINGS));
  frame.append(banner, view, nav);
  app!.append(frame);
  return { view, nav };
}

function navLink(label: string, hash: string): HTMLAnchorElement {
  const a = document.createElement("a");
  a.href = hash;
  a.textContent = label;
  a.className = "flex-1 py-3 text-center text-sm";
  return a;
}

async function route(): Promise<void> {
  const hash = location.hash || (authed ? ROUTE_TASKS : ROUTE_LOGIN);
  if (!authed && hash !== ROUTE_LOGIN) {
    location.hash = ROUTE_LOGIN;
    return;
  }
  if (!authed) {
    app!.replaceChildren();
    const view = document.createElement("div");
    view.className = "h-full";
    app!.append(view);
    renderLogin(view, () => {
      authed = true;
      void route();
    });
    return;
  }
  const { view } = shell();
  if (hash === ROUTE_NOTES) await renderNotes(view);
  else if (hash === ROUTE_SETTINGS) await renderSettings(view, () => {
    authed = false;
    void route();
  });
  else await renderTasks(view);
}

window.addEventListener(UPDATE_EVENT, () => {
  document.getElementById("update-banner")?.classList.remove("hidden");
});
window.addEventListener("hashchange", () => void route());

async function boot(): Promise<void> {
  try {
    await api(API_ME);
    authed = true;
  } catch (err) {
    authed = false;
    if (!(err instanceof HttpError) || err.status !== 401) {
      /* stay on login; cached shell still works */
    }
  }
  if (!location.hash) location.hash = authed ? ROUTE_TASKS : ROUTE_LOGIN;
  await route();
}

void boot();
