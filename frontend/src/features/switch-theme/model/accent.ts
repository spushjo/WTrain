export const accents = ["classic", "contrast", "ember"] as const;
export type Accent = (typeof accents)[number];

// index.html reads this key before first paint, so the page never flashes another preset.
const storageKey = "wtrain.accent";

export function isAccent(value: unknown): value is Accent {
  return accents.includes(value as Accent);
}

// Sets data-accent on <html> and remembers the choice (05, "Themes").
export function applyAccent(accent: Accent): void {
  localStorage.setItem(storageKey, accent);
  document.documentElement.dataset.accent = accent;
}

export function storedAccent(): Accent {
  const stored = localStorage.getItem(storageKey);
  return isAccent(stored) ? stored : "classic";
}
