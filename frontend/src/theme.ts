import { THEME_DARK, THEME_KEY, THEME_LIGHT } from "./constants";

export function currentTheme(): string {
  return localStorage.getItem(THEME_KEY) === THEME_LIGHT ? THEME_LIGHT : THEME_DARK;
}

export function applyTheme(theme: string): void {
  const root = document.documentElement;
  if (theme === THEME_LIGHT) {
    root.classList.remove("dark");
    root.classList.add("light");
  } else {
    root.classList.add("dark");
    root.classList.remove("light");
  }
  localStorage.setItem(THEME_KEY, theme === THEME_LIGHT ? THEME_LIGHT : THEME_DARK);
}

export function toggleTheme(): string {
  const next = currentTheme() === THEME_DARK ? THEME_LIGHT : THEME_DARK;
  applyTheme(next);
  return next;
}

export function bootTheme(): void {
  applyTheme(currentTheme());
}
