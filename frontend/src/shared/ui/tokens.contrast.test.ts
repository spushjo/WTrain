import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

const read = (path: string) => readFileSync(new URL(path, import.meta.url), "utf8");
const tokensCss = read("./tokens.css");
const pairs: unknown = JSON.parse(
  read("../../../../docs/design/contrast-pairs.json"),
);

// F-005, ADR-0023: every drawn foreground and background pair of docs/design/contrast-pairs.json
// reaches its minimum (4.5:1 for text, 3:1 for controls, focus and icons) in all six combinations
// of theme and accent preset, computed here from tokens.css rather than copied from the file.

type Rgba = { r: number; g: number; b: number; a: number };
interface Pair {
  theme: string;
  fg: string;
  bg: string;
  ratio: number;
  min: number;
}

// Each combination is the light block, then the dark block, then the preset block that applies.
const layers: Record<string, string[]> = {
  light: [':root,\n[data-theme="light"]'],
  dark: [':root,\n[data-theme="light"]', '[data-theme="dark"]'],
  "contrast-light": [
    ':root,\n[data-theme="light"]',
    '[data-accent="contrast"]:not([data-theme="dark"])',
  ],
  "contrast-dark": [
    ':root,\n[data-theme="light"]',
    '[data-theme="dark"]',
    '[data-theme="dark"][data-accent="contrast"]',
  ],
  "ember-light": [
    ':root,\n[data-theme="light"]',
    '[data-accent="ember"]:not([data-theme="dark"])',
  ],
  "ember-dark": [
    ':root,\n[data-theme="light"]',
    '[data-theme="dark"]',
    '[data-theme="dark"][data-accent="ember"]',
  ],
};

function declarations(selector: string): Map<string, string> {
  const start = tokensCss.indexOf(`${selector} {`);
  if (start < 0) throw new Error(`tokens.css has no rule for ${selector}`);
  const body = tokensCss.slice(
    tokensCss.indexOf("{", start) + 1,
    tokensCss.indexOf("}", start),
  );
  const out = new Map<string, string>();
  for (const m of body.matchAll(/(--wt-[a-z0-9-]+):\s*([^;]+);/g)) {
    out.set(m[1]!, m[2]!.trim());
  }
  return out;
}

function tokensOf(combination: string): Map<string, string> {
  const merged = new Map<string, string>();
  for (const selector of layers[combination]!) {
    for (const [name, value] of declarations(selector)) merged.set(name, value);
  }
  return merged;
}

function parse(value: string): Rgba {
  const hex = /^#([0-9a-f]{3,8})$/i.exec(value)?.[1];
  if (hex) {
    const full = hex.length <= 4 ? [...hex].map((c) => c + c).join("") : hex;
    const n = (i: number) => parseInt(full.slice(i, i + 2), 16);
    return { r: n(0), g: n(2), b: n(4), a: full.length === 8 ? n(6) / 255 : 1 };
  }
  const rgb = /^rgba?\(([^)]+)\)$/.exec(value)?.[1];
  if (rgb) {
    const [r, g, b, a] = rgb.split(",").map((part) => Number(part.trim()));
    return { r: r!, g: g!, b: b!, a: a ?? 1 };
  }
  throw new Error(`not a colour: ${value}`);
}

// A translucent colour is drawn over the background it sits on.
function over(top: Rgba, bottom: Rgba): Rgba {
  const mix = (t: number, b: number) => t * top.a + b * (1 - top.a);
  return {
    r: mix(top.r, bottom.r),
    g: mix(top.g, bottom.g),
    b: mix(top.b, bottom.b),
    a: 1,
  };
}

function luminance({ r, g, b }: Rgba): number {
  const channel = (c: number) => {
    const s = c / 255;
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * channel(r) + 0.7152 * channel(g) + 0.0722 * channel(b);
}

function ratio(fg: Rgba, bg: Rgba): number {
  const a = luminance(over(fg, bg));
  const b = luminance(bg);
  return (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);
}

const all = pairs as Pair[];

describe("contrast pairs (docs/design/contrast-pairs.json)", () => {
  it("lists 288 pairs, 48 for each of the six theme and preset combinations", () => {
    expect(all).toHaveLength(288);
    for (const combination of Object.keys(layers)) {
      expect(all.filter((p) => p.theme === combination)).toHaveLength(48);
    }
  });

  for (const combination of Object.keys(layers)) {
    it(`${combination}: every pair reaches its minimum`, () => {
      const tokens = tokensOf(combination);
      // A token may alias another (`var(--wt-accent)`); follow it to a colour.
      const resolve = (name: string): string => {
        const value = tokens.get(name);
        if (!value)
          throw new Error(`${combination}: tokens.css has no ${name}`);
        const alias = /^var\((--[a-z0-9-]+)\)$/.exec(value)?.[1];
        return alias ? resolve(alias) : value;
      };
      const colour = (name: string) => parse(resolve(`--${name}`));
      const failing = all
        .filter((p) => p.theme === combination)
        .map((p) => ({ ...p, got: ratio(colour(p.fg), colour(p.bg)) }))
        // Rounded to two places, as the pairs file states ratios (4.50 is 4.50).
        .filter((p) => Math.round(p.got * 100) / 100 < p.min)
        .map(
          (p) =>
            `${p.fg} on ${p.bg} is ${p.got.toFixed(2)}:1, needs ${p.min}:1`,
        );
      expect(failing).toEqual([]);
    });
  }
});
