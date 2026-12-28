import { COOKIE_CREDENTIALS } from "./constants";
import type { ApiError } from "./types";

export class HttpError extends Error {
  status: number;
  code: string;
  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

/** JSON fetch helper. Cookies are sent so the HTTP-only session works. */
export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  if (init.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  const res = await fetch(path, {
    ...init,
    headers,
    credentials: COOKIE_CREDENTIALS,
  });
  const text = await res.text();
  const data = text ? JSON.parse(text) : {};
  if (!res.ok) {
    const err = data as ApiError;
    throw new HttpError(res.status, err.error?.code ?? "error", err.error?.message ?? res.statusText);
  }
  return data as T;
}

export function isNetworkError(err: unknown): boolean {
  return err instanceof TypeError;
}
