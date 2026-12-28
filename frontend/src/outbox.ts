import { api, isNetworkError } from "./api";
import { deleteOutbox, listOutbox, putOutbox } from "./idb";
import type { OutboxItem } from "./types";

function newID(): string {
  if (crypto.randomUUID) return crypto.randomUUID();
  return `${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

/** Queue a mutation for later replay. Creates must include client_id in body. */
export async function enqueue(method: string, path: string, body: unknown): Promise<OutboxItem> {
  const item: OutboxItem = {
    id: newID(),
    method,
    path,
    body,
    created_at: Date.now(),
    status: "pending",
  };
  await putOutbox(item);
  return item;
}

/** Try the network; on failure, persist the mutation in the outbox. */
export async function mutateOrQueue<T>(method: string, path: string, body: unknown): Promise<T | null> {
  try {
    return await api<T>(path, { method, body: body === undefined ? undefined : JSON.stringify(body) });
  } catch (err) {
    if (!isNetworkError(err) && navigator.onLine) {
      throw err;
    }
    await enqueue(method, path, body);
    return null;
  }
}

/** Replay pending outbox items. Failed items stay until Retry or Discard. */
export async function flushOutbox(): Promise<void> {
  const items = await listOutbox();
  for (const item of items) {
    if (item.status === "failed") continue;
    try {
      await api(item.path, {
        method: item.method,
        body: item.body === undefined || item.body === null ? undefined : JSON.stringify(item.body),
      });
      await deleteOutbox(item.id);
    } catch (err) {
      item.status = "failed";
      item.error = err instanceof Error ? err.message : "flush failed";
      await putOutbox(item);
    }
  }
}

export async function retryOutboxItem(id: string): Promise<void> {
  const items = await listOutbox();
  const item = items.find((i) => i.id === id);
  if (!item) return;
  item.status = "pending";
  item.error = undefined;
  await putOutbox(item);
  await flushOutbox();
}

export async function discardOutboxItem(id: string): Promise<void> {
  await deleteOutbox(id);
}

export function startOutboxLoop(): void {
  window.addEventListener("online", () => {
    void flushOutbox();
  });
  void flushOutbox();
}
