// Theme override store. "auto" follows the system; light/dark force a mode via
// the data-theme attribute (see app.html + app.css).

import { browser } from "$app/environment";

type Theme = "auto" | "light" | "dark";

function read(): Theme {
  if (!browser) return "auto";
  const t = localStorage.getItem("statly-theme");
  return t === "light" || t === "dark" ? t : "auto";
}

export const theme = $state<{ value: Theme }>({ value: read() });

export function setTheme(t: Theme) {
  theme.value = t;
  if (!browser) return;
  if (t === "auto") {
    localStorage.removeItem("statly-theme");
    delete document.documentElement.dataset.theme;
  } else {
    localStorage.setItem("statly-theme", t);
    document.documentElement.dataset.theme = t;
  }
}

export function cycleTheme() {
  const order: Theme[] = ["auto", "light", "dark"];
  const next = order[(order.indexOf(theme.value) + 1) % order.length];
  setTheme(next);
}
