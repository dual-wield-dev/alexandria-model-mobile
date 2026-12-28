import {
  CACHE_MAX_AGE_MS,
  IDB_NAME,
  IDB_VERSION,
  META_LAST_PRUNE,
  PRUNE_GATE_MS,
  STORE_META,
  STORE_NOTES,
  STORE_OUTBOX,
  STORE_TASKS,
} from "./constants";
import type { Note, OutboxItem, Task } from "./types";

interface CacheRow<T> {
  id: string;
  cached_at: number;
  value: T;
}

function openDB(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(IDB_NAME, IDB_VERSION);
    req.onupgradeneeded = () => {
      const db = req.result;
      if (!db.objectStoreNames.contains(STORE_TASKS)) db.createObjectStore(STORE_TASKS, { keyPath: "id" });
      if (!db.objectStoreNames.contains(STORE_NOTES)) db.createObjectStore(STORE_NOTES, { keyPath: "id" });
      if (!db.objectStoreNames.contains(STORE_OUTBOX)) db.createObjectStore(STORE_OUTBOX, { keyPath: "id" });
      if (!db.objectStoreNames.contains(STORE_META)) db.createObjectStore(STORE_META);
    };
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  });
}

function txDone(tx: IDBTransaction): Promise<void> {
  return new Promise((resolve, reject) => {
    tx.oncomplete = () => resolve();
    tx.onerror = () => reject(tx.error);
    tx.onabort = () => reject(tx.error);
  });
}

async function putCache<T extends { id: string }>(storeName: string, items: T[]): Promise<void> {
  const db = await openDB();
  const tx = db.transaction(storeName, "readwrite");
  const store = tx.objectStore(storeName);
  const now = Date.now();
  store.clear();
  for (const item of items) {
    const row: CacheRow<T> = { id: item.id, cached_at: now, value: item };
    store.put(row);
  }
  await txDone(tx);
  db.close();
}

async function getCache<T>(storeName: string): Promise<T[]> {
  const db = await openDB();
  const tx = db.transaction(storeName, "readonly");
  const req = tx.objectStore(storeName).getAll();
  const rows = await new Promise<CacheRow<T>[]>((resolve, reject) => {
    req.onsuccess = () => resolve(req.result as CacheRow<T>[]);
    req.onerror = () => reject(req.error);
  });
  db.close();
  return rows.map((r) => r.value);
}

export async function cacheTasks(tasks: Task[]): Promise<void> {
  await putCache(STORE_TASKS, tasks);
}

export async function readCachedTasks(): Promise<Task[]> {
  return getCache<Task>(STORE_TASKS);
}

export async function cacheNotes(notes: Note[]): Promise<void> {
  await putCache(STORE_NOTES, notes);
}

export async function readCachedNotes(): Promise<Note[]> {
  return getCache<Note>(STORE_NOTES);
}

export async function putOutbox(item: OutboxItem): Promise<void> {
  const db = await openDB();
  const tx = db.transaction(STORE_OUTBOX, "readwrite");
  tx.objectStore(STORE_OUTBOX).put(item);
  await txDone(tx);
  db.close();
}

export async function listOutbox(): Promise<OutboxItem[]> {
  const db = await openDB();
  const tx = db.transaction(STORE_OUTBOX, "readonly");
  const req = tx.objectStore(STORE_OUTBOX).getAll();
  const rows = await new Promise<OutboxItem[]>((resolve, reject) => {
    req.onsuccess = () => resolve(req.result as OutboxItem[]);
    req.onerror = () => reject(req.error);
  });
  db.close();
  return rows.sort((a, b) => a.created_at - b.created_at);
}

export async function deleteOutbox(id: string): Promise<void> {
  const db = await openDB();
  const tx = db.transaction(STORE_OUTBOX, "readwrite");
  tx.objectStore(STORE_OUTBOX).delete(id);
  await txDone(tx);
  db.close();
}

/** Drop cache rows older than 30 days, at most once every 24 hours. */
export async function pruneCacheIfDue(): Promise<void> {
  const db = await openDB();
  const metaTx = db.transaction(STORE_META, "readonly");
  const lastReq = metaTx.objectStore(STORE_META).get(META_LAST_PRUNE);
  const last = await new Promise<number>((resolve) => {
    lastReq.onsuccess = () => resolve((lastReq.result as number) || 0);
    lastReq.onerror = () => resolve(0);
  });
  db.close();
  if (Date.now() - last < PRUNE_GATE_MS) return;

  const cutoff = Date.now() - CACHE_MAX_AGE_MS;
  for (const name of [STORE_TASKS, STORE_NOTES]) {
    const db2 = await openDB();
    const tx = db2.transaction(name, "readwrite");
    const store = tx.objectStore(name);
    const req = store.getAll();
    const rows = await new Promise<CacheRow<unknown>[]>((resolve, reject) => {
      req.onsuccess = () => resolve(req.result as CacheRow<unknown>[]);
      req.onerror = () => reject(req.error);
    });
    for (const row of rows) {
      if (row.cached_at < cutoff) store.delete(row.id);
    }
    await txDone(tx);
    db2.close();
  }

  const db3 = await openDB();
  const write = db3.transaction(STORE_META, "readwrite");
  write.objectStore(STORE_META).put(Date.now(), META_LAST_PRUNE);
  await txDone(write);
  db3.close();
}
