import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { applyTheme } from "./theme";

// The browser parts applyTheme touches, as plain objects: the unit project runs in Node.
function fakeBrowser(prefersDark: boolean) {
  const listeners = new Set<() => void>();
  const media = {
    matches: prefersDark,
    addEventListener: (_: "change", listener: () => void) =>
      listeners.add(listener),
    removeEventListener: (_: "change", listener: () => void) =>
      listeners.delete(listener),
  };
  const root = { dataset: {} as Record<string, string> };
  const stored = new Map<string, string>();
  vi.stubGlobal("document", { documentElement: root });
  vi.stubGlobal("matchMedia", (query: string) => {
    expect(query, "the media query").toBe("(prefers-color-scheme: dark)");
    return media;
  });
  vi.stubGlobal("localStorage", {
    getItem: (key: string) => stored.get(key) ?? null,
    setItem: (key: string, value: string) => stored.set(key, value),
  });
  return {
    root,
    stored,
    preferDark(dark: boolean) {
      media.matches = dark;
      for (const listener of [...listeners]) listener();
    },
  };
}

describe("applyTheme", () => {
  let browser: ReturnType<typeof fakeBrowser>;
  beforeEach(() => {
    browser = fakeBrowser(true);
  });
  afterEach(() => {
    applyTheme("light");
    vi.unstubAllGlobals();
  });

  it("system theme follows prefers-color-scheme", () => {
    applyTheme("system");
    expect(browser.root.dataset.theme, "a dark OS preference").toBe("dark");
    expect(
      browser.stored.get("wtrain.theme"),
      "index.html reads the choice from localStorage before first paint",
    ).toBe("system");

    browser.preferDark(false);
    expect(
      browser.root.dataset.theme,
      "a change of the OS preference must switch the theme live",
    ).toBe("light");
  });

  it("an explicit theme stops following the OS preference", () => {
    applyTheme("system");
    applyTheme("light");
    browser.preferDark(true);
    expect(browser.root.dataset.theme, "the owner chose Light").toBe("light");
    expect(browser.stored.get("wtrain.theme")).toBe("light");
  });
});
