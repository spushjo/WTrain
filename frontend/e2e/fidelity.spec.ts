import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { expect, test } from "@playwright/test";
import { type ComputedLook, computedLook } from "./support/computedStyle";

type Width = 390 | 1280;
type Theme = "light" | "dark";
type Prop = keyof ComputedLook;

interface Check {
  pages: string[];
  selector: string;
  look: string;
  width?: Width;
  /** Property to the deviation that explains it ("D1", "D1 dark") or to a "content: …" reason. */
  except?: Partial<Record<Prop, string>>;
}
interface DesignMap {
  blocks: Record<string, { checks?: Check[] }>;
}
type Specimen = { base: ComputedLook } & Partial<
  Record<`${Width}-${Theme}`, Partial<ComputedLook>>
>;

const docs = resolve(import.meta.dirname, "../../docs");
const read = <T>(name: string) =>
  JSON.parse(readFileSync(resolve(docs, "design", name), "utf8")) as T;
const { blocks } = read<DesignMap>("dtf-map.json");
const { specimens } = read<{ specimens: Record<string, Specimen> }>(
  "dtf-measurements.json",
);
const checks = Object.entries(blocks).flatMap(([block, entry]) =>
  (entry.checks ?? []).map((check) => ({ block, ...check })),
);

const isExcepted = (check: Check, prop: Prop, theme: Theme) => {
  const [reason, onlyIn] = check.except?.[prop]?.split(" ") ?? [];
  return (
    reason !== undefined &&
    (reason === "content:" || onlyIn === undefined || onlyIn === theme)
  );
};

/** Sizes may differ by 1 px, colours by nothing. */
const matches = (prop: Prop, got: string, wanted: string) => {
  if (!["height", "padding", "gap", "radius", "type", "opacity"].includes(prop))
    return got === wanted;
  const [a, b] = [got, wanted].map((text) => text.split(/[ /]/).map(Number));
  const tolerance = prop === "type" || prop === "opacity" ? 0.05 : 1;
  return (
    a.length === b.length && a.every((n, i) => Math.abs(n - b[i]) <= tolerance)
  );
};

for (const width of [390, 1280] as const) {
  for (const theme of ["light", "dark"] as const) {
    test(`mockups match the DTF measurements at ${width} px, ${theme}`, async ({
      page,
    }) => {
      await page.setViewportSize({ width, height: 900 });
      const differences: string[] = [];
      for (const name of new Set(checks.flatMap(({ pages }) => pages))) {
        const file = pathToFileURL(resolve(docs, `mockups/${name}.html`));
        await page.goto(`${file.href}?theme=${theme}`);
        for (const check of checks) {
          if (!check.pages.includes(name)) continue;
          if (check.width !== undefined && check.width !== width) continue;
          const at = `${name}, ${check.block}, ${check.selector}`;
          const found = await page.locator(check.selector).all();
          if (found.length === 0) differences.push(`${at}: not on the page`);
          const specimen = specimens[check.look];
          const wanted = { ...specimen.base, ...specimen[`${width}-${theme}`] };
          for (const element of found) {
            const got = await element.evaluate(computedLook);
            for (const prop of Object.keys(wanted) as Prop[]) {
              const [mine, theirs] = [String(got[prop]), String(wanted[prop])];
              if (isExcepted(check, prop, theme)) continue;
              if (!matches(prop, mine, theirs))
                differences.push(
                  `${at}: ${prop} is ${mine}, ${check.look} has ${theirs}`,
                );
            }
          }
        }
      }
      expect(
        [...new Set(differences)],
        "a mockup differs from the DTF component it follows, and dtf-map.json lists no deviation",
      ).toEqual([]);
    });
  }
}
