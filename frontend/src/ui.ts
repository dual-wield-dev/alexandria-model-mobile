export function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  attrs: Record<string, string> = {},
  children: (Node | string)[] = [],
): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (k === "class") node.className = v;
    else if (k.startsWith("on") && k.length > 2) {
      node.addEventListener(k.slice(2).toLowerCase(), () => undefined);
    } else {
      node.setAttribute(k, v);
    }
  }
  for (const child of children) {
    node.append(child);
  }
  return node;
}

export function button(label: string, className: string, onClick: () => void): HTMLButtonElement {
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = className;
  btn.textContent = label;
  btn.addEventListener("click", onClick);
  return btn;
}

export function field(label: string, input: HTMLElement): HTMLLabelElement {
  const wrap = document.createElement("label");
  wrap.className = "block space-y-1";
  const span = document.createElement("span");
  span.className = "text-sm amm-muted";
  span.textContent = label;
  wrap.append(span, input);
  return wrap;
}

export function input(attrs: Record<string, string> = {}): HTMLInputElement {
  const node = document.createElement("input");
  node.className = "amm-input";
  for (const [k, v] of Object.entries(attrs)) node.setAttribute(k, v);
  return node;
}

export function textarea(attrs: Record<string, string> = {}): HTMLTextAreaElement {
  const node = document.createElement("textarea");
  node.className = "amm-textarea";
  for (const [k, v] of Object.entries(attrs)) node.setAttribute(k, v);
  return node;
}

export function parseTags(raw: string): string[] {
  return raw
    .split(",")
    .map((t) => t.trim())
    .filter(Boolean);
}

export function newClientID(): string {
  if (crypto.randomUUID) return crypto.randomUUID();
  return `c-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}
