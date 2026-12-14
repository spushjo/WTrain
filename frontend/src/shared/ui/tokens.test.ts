import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

const tokensCss = readFileSync(
  new URL("./tokens.css", import.meta.url),
  "utf8",
);

// 05-ux-and-design.md, "Colour": text tokens need 4.5:1, control and focus 3:1 (WCAG 1.4.3, 1.4.11).
const textTokens = [
  "ink",
  "muted",
  "accent",
  "accent-strong",
  "positive",
  "caution",
  "negative",
];
const nonTextTokens = ["control", "focus"];
const backgrounds = ["surface", "bg"];
const themes = {
  light: /\[data-theme="light"\]\s*\{([^}]*)\}/,
  dark: /\[data-theme="dark"\]\s*\{([^}]*)\}/,
};

function palette(theme: keyof typeof themes): Map<string, string> {
  const block = themes[theme].exec(tokensCss)?.[1];
  if (!block) throw new Error(`tokens.css has no ${theme} theme block`);
  const hexes = new Map<string, string>();
  for (const [, name, hex] of block.matchAll(
    /--wt-([a-z-]+):\s*(#[0-9a-f]{3,6});/g,
  )) {
    hexes.set(name, hex);
  }
  return hexes;
}

function luminance(hex: string): number {
  const digits =
    hex.length === 4
      ? [...hex.slice(1)].map((d) => d + d)
      : [hex.slice(1, 3), hex.slice(3, 5), hex.slice(5, 7)];
  const [r, g, b] = digits.map((d) => {
    const c = parseInt(d, 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: string, b: string): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
}

function failingPairs(tokens: string[], minimum: number): string[] {
  const failures: string[] = [];
  for (const theme of ["light", "dark"] as const) {
    const colours = palette(theme);
    for (const token of tokens) {
      for (const background of backgrounds) {
        const fg = colours.get(token);
        const bg = colours.get(background);
        if (!fg || !bg) {
          failures.push(
            `${theme}: --wt-${token} or --wt-${background} is missing`,
          );
          continue;
        }
        const ratio = contrast(fg, bg);
        if (ratio < minimum) {
          failures.push(
            `${theme}: ${token} on ${background} is ${ratio.toFixed(2)}:1, needs ${minimum}:1`,
          );
        }
      }
    }
  }
  return failures;
}

describe("design tokens", () => {
  it("every text token meets 4.5:1 on surface and bg in both themes", () => {
    expect(
      failingPairs(textTokens, 4.5),
      "text tokens below WCAG AA contrast",
    ).toEqual([]);
  });

  it("control borders and the focus ring meet 3:1 on surface and bg in both themes", () => {
    expect(
      failingPairs(nonTextTokens, 3),
      "non-text tokens below WCAG 1.4.11 contrast",
    ).toEqual([]);
  });

  it("is byte-identical to the mockups' tokens.css", () => {
    const mockup = readFileSync(
      new URL(
        "../../../../docs/mockups/src/styles/tokens.css",
        import.meta.url,
      ),
    );
    const app = readFileSync(new URL("./tokens.css", import.meta.url));
    expect(
      app.equals(mockup),
      "src/shared/ui/tokens.css has drifted from docs/mockups/src/styles/tokens.css",
    ).toBe(true);
  });
});
