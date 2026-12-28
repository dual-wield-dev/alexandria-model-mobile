import { api } from "../api";
import { API_REQUEST_CODE, API_VERIFY, APP_NAME, ROUTE_TASKS } from "../constants";
import { button, field, input } from "../ui";

export function renderLogin(root: HTMLElement, onAuthed: () => void): void {
  root.replaceChildren();
  const wrap = document.createElement("div");
  wrap.className = "flex h-full flex-col justify-center px-5";

  const title = document.createElement("h1");
  title.className = "mb-2 text-3xl font-semibold";
  title.textContent = APP_NAME;
  const sub = document.createElement("p");
  sub.className = "mb-8 amm-muted";
  sub.textContent = "Tasks and notes. Sign in with an email code.";

  const email = input({ type: "email", autocomplete: "email", placeholder: "you@example.com" });
  const code = input({ type: "text", inputmode: "numeric", maxlength: "6", placeholder: "6-digit code" });
  const codeField = field("Code", code);
  codeField.classList.add("hidden");

  const status = document.createElement("p");
  status.className = "min-h-6 text-sm text-amber-300";

  const sendBtn = button("Send code", "mt-4 w-full rounded-xl bg-sky-600 px-4 py-3 font-medium text-white", async () => {
    status.textContent = "";
    try {
      await api(API_REQUEST_CODE, { method: "POST", body: JSON.stringify({ email: email.value }) });
      codeField.classList.remove("hidden");
      verifyBtn.classList.remove("hidden");
      status.textContent = "Check the server log for the development code.";
    } catch (err) {
      status.textContent = err instanceof Error ? err.message : "Could not send code";
    }
  });

  const verifyBtn = button("Verify", "mt-3 hidden w-full rounded-xl bg-emerald-600 px-4 py-3 font-medium text-white", async () => {
    status.textContent = "";
    try {
      await api(API_VERIFY, { method: "POST", body: JSON.stringify({ email: email.value, code: code.value }) });
      location.hash = ROUTE_TASKS;
      onAuthed();
    } catch (err) {
      status.textContent = err instanceof Error ? err.message : "Invalid code";
    }
  });

  wrap.append(title, sub, field("Email", email), sendBtn, codeField, verifyBtn, status);
  root.append(wrap);
}
