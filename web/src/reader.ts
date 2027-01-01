// Runs in the head on both the public site and the editor, before first paint.
const storageKey = "pages.theme";
const systemTheme = matchMedia("(prefers-color-scheme: dark)");
const root = document.documentElement;
let preference: string | null = null;

function applyTheme() {
  const scheme =
    preference === "dark" || preference === "light"
      ? preference
      : systemTheme.matches
        ? "dark"
        : "light";
  root.style.colorScheme = scheme;
  root.dataset.theme = scheme;
}

function restoreTheme() {
  try {
    preference = localStorage.getItem(storageKey);
  } catch {
    // Keep the in-memory choice when browser storage is disabled.
  }
  applyTheme();
}

restoreTheme();
systemTheme.addEventListener("change", applyTheme);
window.addEventListener("pageshow", restoreTheme);
window.addEventListener("storage", (event) => {
  if (event.key === storageKey || event.key === null) restoreTheme();
});

document.addEventListener("click", (event) => {
  if (!(event.target instanceof Element) || !event.target.closest("#theme"))
    return;
  preference = root.dataset.theme === "dark" ? "light" : "dark";
  applyTheme();
  try {
    localStorage.setItem(storageKey, preference);
  } catch {
    // Switching still works for this document.
  }
});

document.addEventListener("DOMContentLoaded", () => {
  document
    .querySelector("#print")
    ?.addEventListener("click", () => window.print());
  document.querySelector("#tools")?.removeAttribute("hidden");
});

// The server reads the site cookie before rendering. Notify other reader tabs
// after a language selection, without interrupting an editor's unsaved work.
if (!location.pathname.startsWith("/manage") && "BroadcastChannel" in window) {
  const changes = new BroadcastChannel("pages.language");
  const url = new URL(location.href);
  if (url.searchParams.get("language") === root.lang) {
    changes.postMessage(root.lang);
  }
  changes.onmessage = ({ data }) => {
    if (data === root.lang) return;
    url.searchParams.delete("language");
    location.replace(url.href);
  };
}

document.addEventListener("change", (event) => {
  const field = event.target;
  if (field instanceof HTMLSelectElement && field.id === "reader-language") {
    field.form?.requestSubmit();
  }
});
