import { api, isNetworkError } from "../api";
import { API_TASKS, PRIORITIES, PRIORITY_MEDIUM } from "../constants";
import { cacheTasks, readCachedTasks } from "../idb";
import { mutateOrQueue } from "../outbox";
import type { Task } from "../types";
import { button, field, input, newClientID, parseTags, textarea } from "../ui";

export async function renderTasks(root: HTMLElement): Promise<void> {
  root.replaceChildren();
  const page = document.createElement("div");
  page.className = "flex h-full flex-col";

  const header = document.createElement("header");
  header.className = "amm-header";
  header.innerHTML = `<h1 class="text-xl font-semibold">Tasks</h1>`;

  const list = document.createElement("div");
  list.className = "min-h-0 flex-1 overflow-y-auto px-4 py-3 space-y-2";

  const form = buildTaskForm(async () => {
    await load();
  });

  page.append(header, list, form);
  root.append(page);

  async function load(): Promise<void> {
    const cached = await readCachedTasks();
    paint(list, cached, load);
    try {
      const data = await api<{ tasks: Task[] }>(API_TASKS);
      await cacheTasks(data.tasks);
      paint(list, data.tasks, load);
    } catch (err) {
      if (!isNetworkError(err) && cached.length === 0) {
        list.textContent = err instanceof Error ? err.message : "Failed to load tasks";
      }
    }
  }

  await load();
}

function paint(list: HTMLElement, tasks: Task[], reload: () => Promise<void>): void {
  list.replaceChildren();
  if (tasks.length === 0) {
    const empty = document.createElement("p");
    empty.className = "amm-muted";
    empty.textContent = "No tasks yet.";
    list.append(empty);
    return;
  }
  for (const task of tasks) {
    const card = document.createElement("article");
    card.className = "amm-card";
    const row = document.createElement("div");
    row.className = "flex items-start gap-3";
    const check = document.createElement("input");
    check.type = "checkbox";
    check.checked = task.completed;
    check.className = "mt-1 h-5 w-5";
    check.addEventListener("change", async () => {
      await mutateOrQueue("PATCH", `${API_TASKS}/${task.id}`, { completed: check.checked });
      await reload();
    });
    const body = document.createElement("div");
    body.className = "min-w-0 flex-1";
    const title = document.createElement("h2");
    title.className = task.completed ? "font-medium line-through text-slate-500" : "font-medium";
    title.textContent = task.title;
    const meta = document.createElement("p");
    meta.className = "text-xs amm-muted";
    meta.textContent = [task.priority, task.due_date ?? "", ...(task.tags || [])].filter(Boolean).join(" · ");
    body.append(title, meta);
    const del = button("Delete", "text-xs text-rose-400 light:text-rose-700", async () => {
      await mutateOrQueue("DELETE", `${API_TASKS}/${task.id}`, null);
      await reload();
    });
    row.append(check, body, del);
    card.append(row);
    list.append(card);
  }
}

function buildTaskForm(onSaved: () => Promise<void>): HTMLElement {
  const form = document.createElement("form");
  form.className = "amm-form";
  const title = input({ placeholder: "New task", required: "true" });
  const notes = textarea({ placeholder: "Notes (optional)" });
  const due = input({ type: "date" });
  const tags = input({ placeholder: "tags, comma separated" });
  const priority = document.createElement("select");
  priority.className = "amm-select";
  for (const p of PRIORITIES) {
    const opt = document.createElement("option");
    opt.value = p;
    opt.textContent = p;
    if (p === PRIORITY_MEDIUM) opt.selected = true;
    priority.append(opt);
  }
  const save = button("Add task", "w-full rounded-xl bg-sky-600 px-4 py-3 font-medium text-white", () => undefined);
  save.type = "submit";
  const extras = document.createElement("details");
  const summary = document.createElement("summary");
  summary.className = "cursor-pointer text-sm amm-muted";
  summary.textContent = "Notes, due date, priority, tags";
  const extraBody = document.createElement("div");
  extraBody.className = "mt-2 space-y-2";
  extraBody.append(notes, field("Due", due), field("Priority", priority), field("Tags", tags));
  extras.append(summary, extraBody);
  form.append(field("Title", title), extras, save);
  form.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    await mutateOrQueue("POST", API_TASKS, {
      client_id: newClientID(),
      title: title.value,
      body: notes.value,
      due_date: due.value || null,
      priority: priority.value,
      tags: parseTags(tags.value),
    });
    title.value = "";
    notes.value = "";
    tags.value = "";
    await onSaved();
  });
  return form;
}
