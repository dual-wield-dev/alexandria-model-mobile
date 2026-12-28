import { api } from "../api";
import { API_KEYS, API_LOGOUT, API_ME, ROUTE_LOGIN, THEME_DARK } from "../constants";
import { listOutbox } from "../idb";
import { discardOutboxItem, retryOutboxItem } from "../outbox";
import { currentTheme, toggleTheme } from "../theme";
import type { APIKey, User } from "../types";
import { button, field, input } from "../ui";

export async function renderSettings(root: HTMLElement, onLogout: () => void): Promise<void> {
  root.replaceChildren();
  const page = document.createElement("div");
  page.className = "flex h-full flex-col overflow-y-auto px-4 py-4 space-y-6";

  const heading = document.createElement("h1");
  heading.className = "text-xl font-semibold";
  heading.textContent = "Settings";
  page.append(heading);

  try {
    const me = await api<{ user: User; role: string }>(API_ME);
    const who = document.createElement("p");
    who.className = "text-sm amm-muted";
    who.textContent = `${me.user.email} · ${me.role}`;
    page.append(who);
  } catch {
    /* offline */
  }

  const themeBtn = button(
    currentTheme() === THEME_DARK ? "Switch to light mode" : "Switch to dark mode",
    "w-full rounded-xl border px-4 py-3 amm-card",
    () => {
      const next = toggleTheme();
      themeBtn.textContent = next === THEME_DARK ? "Switch to light mode" : "Switch to dark mode";
    },
  );
  page.append(themeBtn);

  page.append(await keysSection());
  page.append(await outboxSection());

  page.append(
    button("Log out", "w-full rounded-xl bg-rose-700 px-4 py-3 font-medium text-white", async () => {
      try {
        await api(API_LOGOUT, { method: "POST" });
      } catch {
        /* ignore */
      }
      location.hash = ROUTE_LOGIN;
      onLogout();
    }),
  );
  root.append(page);
}

async function keysSection(): Promise<HTMLElement> {
  const section = document.createElement("section");
  section.className = "space-y-3";
  const h = document.createElement("h2");
  h.className = "font-medium";
  h.textContent = "Agent API keys";
  section.append(h);

  const name = input({ placeholder: "Key name" });
  const secretBox = document.createElement("p");
  secretBox.className = "break-all text-xs text-amber-300 light:text-amber-800";
  const list = document.createElement("div");
  list.className = "space-y-2";

  async function refresh(): Promise<void> {
    list.replaceChildren();
    try {
      const data = await api<{ keys: APIKey[] }>(API_KEYS);
      for (const key of data.keys) {
        const row = document.createElement("div");
        row.className = "flex items-center justify-between amm-card text-sm";
        const label = document.createElement("span");
        label.textContent = `${key.name} (${key.prefix}…) ${key.revoked_at ? "revoked" : ""}`;
        row.append(label);
        if (!key.revoked_at) {
          row.append(
            button("Revoke", "text-rose-400", async () => {
              await api(`${API_KEYS}/${key.id}`, { method: "DELETE" });
              await refresh();
            }),
          );
        }
        list.append(row);
      }
    } catch (err) {
      list.textContent = err instanceof Error ? err.message : "Could not load keys";
    }
  }

  section.append(
    field("New key", name),
    button("Create key", "w-full rounded-xl bg-sky-600 px-4 py-3 text-white", async () => {
      const created = await api<{ secret: string }>(API_KEYS, {
        method: "POST",
        body: JSON.stringify({ name: name.value }),
      });
      secretBox.textContent = `Copy now: ${created.secret}`;
      name.value = "";
      await refresh();
    }),
    secretBox,
    list,
  );
  await refresh();
  return section;
}

async function outboxSection(): Promise<HTMLElement> {
  const section = document.createElement("section");
  section.className = "space-y-3";
  const h = document.createElement("h2");
  h.className = "font-medium";
  h.textContent = "Offline outbox";
  section.append(h);
  const items = await listOutbox();
  if (items.length === 0) {
    const empty = document.createElement("p");
    empty.className = "text-sm amm-muted";
    empty.textContent = "No queued mutations.";
    section.append(empty);
    return section;
  }
  for (const item of items) {
    const row = document.createElement("div");
    row.className = "amm-card text-sm";
    row.textContent = `${item.method} ${item.path} · ${item.status}${item.error ? " · " + item.error : ""}`;
    if (item.status === "failed") {
      const actions = document.createElement("div");
      actions.className = "mt-2 flex gap-3";
      actions.append(
        button("Retry", "text-sky-400", async () => {
          await retryOutboxItem(item.id);
          location.reload();
        }),
        button("Discard", "text-rose-400", async () => {
          await discardOutboxItem(item.id);
          location.reload();
        }),
      );
      row.append(actions);
    }
    section.append(row);
  }
  return section;
}
