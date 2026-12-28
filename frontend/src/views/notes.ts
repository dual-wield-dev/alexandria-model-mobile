import { api, isNetworkError } from "../api";
import { API_NOTES } from "../constants";
import { cacheNotes, readCachedNotes } from "../idb";
import { mutateOrQueue } from "../outbox";
import type { Note } from "../types";
import { button, field, input, newClientID, parseTags, textarea } from "../ui";

export async function renderNotes(root: HTMLElement): Promise<void> {
  root.replaceChildren();
  const page = document.createElement("div");
  page.className = "flex h-full flex-col";

  const header = document.createElement("header");
  header.className = "amm-header";
  header.innerHTML = `<h1 class="text-xl font-semibold">Notes</h1>`;

  const list = document.createElement("div");
  list.className = "min-h-0 flex-1 overflow-y-auto px-4 py-3 space-y-2";
  const form = buildNoteForm(async () => load());
  page.append(header, list, form);
  root.append(page);

  async function load(): Promise<void> {
    const cached = await readCachedNotes();
    paint(list, cached, load);
    try {
      const data = await api<{ notes: Note[] }>(API_NOTES);
      await cacheNotes(data.notes);
      paint(list, data.notes, load);
    } catch (err) {
      if (!isNetworkError(err) && cached.length === 0) {
        list.textContent = err instanceof Error ? err.message : "Failed to load notes";
      }
    }
  }

  await load();
}

function paint(list: HTMLElement, notes: Note[], reload: () => Promise<void>): void {
  list.replaceChildren();
  if (notes.length === 0) {
    const empty = document.createElement("p");
    empty.className = "amm-muted";
    empty.textContent = "No notes yet.";
    list.append(empty);
    return;
  }
  for (const note of notes) {
    const card = document.createElement("article");
    card.className = "amm-card";
    const title = document.createElement("h2");
    title.className = "font-medium";
    title.textContent = `${note.pinned ? "📌 " : ""}${note.title}`;
    const content = document.createElement("p");
    content.className = "mt-1 whitespace-pre-wrap text-sm amm-muted";
    content.textContent = note.content;
    const actions = document.createElement("div");
    actions.className = "mt-2 flex gap-3";
    actions.append(
      button(note.pinned ? "Unpin" : "Pin", "text-xs text-sky-400 light:text-sky-700", async () => {
        await mutateOrQueue("PATCH", `${API_NOTES}/${note.id}`, { pinned: !note.pinned });
        await reload();
      }),
      button("Delete", "text-xs text-rose-400 light:text-rose-700", async () => {
        await mutateOrQueue("DELETE", `${API_NOTES}/${note.id}`, null);
        await reload();
      }),
    );
    card.append(title, content, actions);
    list.append(card);
  }
}

function buildNoteForm(onSaved: () => Promise<void>): HTMLElement {
  const form = document.createElement("form");
  form.className = "amm-form";
  const title = input({ placeholder: "Title", required: "true" });
  const content = textarea({ placeholder: "Write a note" });
  const tags = input({ placeholder: "tags, comma separated" });
  const save = button("Add note", "w-full rounded-xl bg-sky-600 px-4 py-3 font-medium text-white", () => undefined);
  save.type = "submit";
  form.append(field("Title", title), content, field("Tags", tags), save);
  form.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    await mutateOrQueue("POST", API_NOTES, {
      client_id: newClientID(),
      title: title.value,
      content: content.value,
      tags: parseTags(tags.value),
    });
    title.value = "";
    content.value = "";
    tags.value = "";
    await onSaved();
  });
  return form;
}
