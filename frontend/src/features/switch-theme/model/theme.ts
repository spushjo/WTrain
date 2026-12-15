export const themes = ["system", "light", "dark"] as const;
export type Theme = (typeof themes)[number];

// index.html reads this key before first paint, so the page never flashes the other theme.
const storageKey = "wtrain.theme";
let stopFollowing: (() => void) | undefined;

export function isTheme(value: unknown): value is Theme {
  return themes.includes(value as Theme);
}

// Sets data-theme on <html> and remembers the choice; `system` follows the OS preference live.
export function applyTheme(theme: Theme): void {
  localStorage.setItem(storageKey, theme);
  stopFollowing?.();
  stopFollowing = undefined;
  const root = document.documentElement;
  if (theme !== "system") {
    root.dataset.theme = theme;
    return;
  }
  const media = matchMedia("(prefers-color-scheme: dark)");
  const follow = () => {
    root.dataset.theme = media.matches ? "dark" : "light";
  };
  follow();
  media.addEventListener("change", follow);
  stopFollowing = () => media.removeEventListener("change", follow);
}

export function storedTheme(): Theme {
  const stored = localStorage.getItem(storageKey);
  return isTheme(stored) ? stored : "system";
}
