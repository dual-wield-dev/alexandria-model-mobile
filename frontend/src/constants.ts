/** Named constants shared across the PWA. Keep in sync with Go store enums. */

export const APP_NAME = "Alexandria";
export const COOKIE_CREDENTIALS: RequestCredentials = "include";

export const ROLE_USER = "user";
export const ROLE_AGENT = "agent";

export const PRIORITY_LOW = "low";
export const PRIORITY_MEDIUM = "medium";
export const PRIORITY_HIGH = "high";
export const PRIORITIES = [PRIORITY_LOW, PRIORITY_MEDIUM, PRIORITY_HIGH] as const;

export const THEME_KEY = "amm.theme";
export const THEME_DARK = "dark";
export const THEME_LIGHT = "light";

export const IDB_NAME = "amm-offline";
export const IDB_VERSION = 1;
export const STORE_TASKS = "tasks";
export const STORE_NOTES = "notes";
export const STORE_OUTBOX = "outbox";
export const STORE_META = "meta";

export const CACHE_MAX_AGE_MS = 30 * 24 * 60 * 60 * 1000;
export const PRUNE_GATE_MS = 24 * 60 * 60 * 1000;
export const META_LAST_PRUNE = "last_prune";

export const ROUTE_LOGIN = "#/login";
export const ROUTE_TASKS = "#/tasks";
export const ROUTE_NOTES = "#/notes";
export const ROUTE_SETTINGS = "#/settings";

export const API_ME = "/api/auth/me";
export const API_REQUEST_CODE = "/api/auth/request-code";
export const API_VERIFY = "/api/auth/verify";
export const API_LOGOUT = "/api/auth/logout";
export const API_KEYS = "/api/auth/keys";
export const API_TASKS = "/api/tasks";
export const API_NOTES = "/api/notes";
export const API_CAPABILITIES = "/api/capabilities";

export const SW_URL = "/sw.js";
export const UPDATE_EVENT = "amm:update-available";
