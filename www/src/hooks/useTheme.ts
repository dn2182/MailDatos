import { useSyncExternalStore, useCallback } from "react";

type Theme = "light" | "dark";
const KEY = "md_theme";

function resolve(): Theme {
  const stored = localStorage.getItem(KEY);
  if (stored === "light" || stored === "dark") return stored;
  return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

function apply(theme: Theme) {
  document.documentElement.classList.toggle("dark", theme === "dark");
}

// Apply immediately on module load so there is no flash of the wrong theme.
apply(resolve());

let listeners: Array<() => void> = [];
function subscribe(l: () => void) {
  listeners.push(l);
  return () => {
    listeners = listeners.filter((x) => x !== l);
  };
}

export function useTheme() {
  const theme = useSyncExternalStore(subscribe, resolve);

  const toggle = useCallback(() => {
    const next: Theme = resolve() === "dark" ? "light" : "dark";
    localStorage.setItem(KEY, next);
    apply(next);
    listeners.forEach((l) => l());
  }, []);

  return { theme, toggle };
}
