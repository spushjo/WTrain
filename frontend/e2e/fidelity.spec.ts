import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { expect, type Page, test } from "@playwright/test";
import { type ComputedLook, computedLook } from "./support/computedStyle";
import { type IconMetrics, iconMetrics } from "./support/iconMetrics";
import { seedHistory } from "./support/seed";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

type Width = 390 | 1280;
type Theme = "light" | "dark";
type Prop = keyof ComputedLook;

interface Check {
  pages: string[];
  selector: string;
  /** A measured look; one that ends in ":hover" or ":focus" is compared in that state. */
  look: string;
  width?: Width;
  /** Property to the deviation that explains it ("D1", "D1 dark") or to a "content: …" reason. */
  except?: Partial<Record<Prop, string>>;
}
interface DesignMap {
  blocks: Record<string, { checks?: Check[] }>;
  /** An icon follows a DTF icon, or takes only its weight and size from a DTF icon or control. */
  icons: Record<string, { follows?: string; derived_from?: string }>;
}
type Specimen = { base: ComputedLook } & Partial<
  Record<`${Width}-${Theme}`, Partial<ComputedLook>>
>;

const docs = resolve(import.meta.dirname, "../../docs");
const read = <T>(name: string) =>
  JSON.parse(readFileSync(resolve(docs, "design", name), "utf8")) as T;
const { blocks, icons } = read<DesignMap>("dtf-map.json");
const { specimens, icons: dtfIcons } = read<{
  specimens: Record<string, Specimen>;
  icons: Record<string, IconMetrics>;
}>("dtf-measurements.json");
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

/** The differences between the open page, a mockup or its screen, and DTF. */
async function compare(
  page: Page,
  name: string,
  width: Width,
  theme: Theme,
  wantedChecks = checks,
): Promise<string[]> {
  const differences: string[] = [];
  for (const check of wantedChecks) {
    if (!check.pages.includes(name)) continue;
    if (check.width !== undefined && check.width !== width) continue;
    const at = `${name}, ${check.block}, ${check.selector}`;
    const found = await page.locator(check.selector).all();
    if (found.length === 0) differences.push(`${at}: not on the page`);
    const specimen = specimens[check.look];
    const wanted = { ...specimen.base, ...specimen[`${width}-${theme}`] };
    for (const element of found) {
      if (/:(hover|focus)$/.test(check.look)) await element.hover();
      if (check.look.endsWith(":focus")) await element.click();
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
    await page.mouse.move(0, 0);
  }
  return [...new Set(differences)];
}

for (const width of [390, 1280] as const) {
  for (const theme of ["light", "dark"] as const) {
    test(`mockups match the DTF measurements at ${width} px, ${theme}`, async ({
      page,
    }) => {
      await page.setViewportSize({ width, height: 900 });
      await page.emulateMedia({ reducedMotion: "reduce" }); // dialogs at rest
      const differences: string[] = [];
      for (const name of new Set(checks.flatMap(({ pages }) => pages))) {
        const file = pathToFileURL(resolve(docs, `mockups/${name}.html`));
        await page.goto(`${file.href}?theme=${theme}`);
        differences.push(...(await compare(page, name, width, theme)));
      }
      expect(
        differences,
        "a mockup differs from the DTF component it follows, and dtf-map.json lists no deviation",
      ).toEqual([]);
    });
  }
}

// What F-057 has restyled so far. Its last part drops this filter.
const restyled = checks.filter(({ block }) =>
  ["app-shell", "nav-bar", "page-header", "connection-banner"].includes(block),
);

test("screens match the DTF measurements", async ({
  page,
  context,
  request,
}) => {
  await seedHistory(page, await completeSetup(request, wtrain().owner));
  await page.goto("./");
  await page.getByRole("button", { name: "Start pull-up" }).click();
  await expect(page.getByRole("button", { name: /^Log set 1/ })).toBeVisible();
  const log = page.url();
  // The app's screen for a mockup page. Each part of F-057 adds the screens it restyles.
  const screens: Record<string, string> = {
    dashboard: "./",
    history: "./history",
    settings: "./settings",
    "log-session": log,
    "log-session-offline": log,
  };

  const differences: string[] = [];
  for (const width of [390, 1280] as const) {
    for (const theme of ["light", "dark"] as const) {
      await page.setViewportSize({ width, height: 900 });
      await page.emulateMedia({ colorScheme: theme, reducedMotion: "reduce" });
      for (const [name, path] of Object.entries(screens)) {
        await page.goto(path);
        await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
        const offline = name.endsWith("-offline");
        await context.setOffline(offline);
        if (offline)
          await expect(
            page.getByRole("main").getByText(/^Offline/),
          ).toBeVisible();
        for (const line of await compare(page, name, width, theme, restyled))
          differences.push(`${width} px, ${theme}: ${line}`);
        await context.setOffline(false);
      }
    }
  }
  expect(
    differences,
    "a screen differs from the DTF component its mockup follows",
  ).toEqual([]);
});

test("icons have the weight and size of the DTF icons they are drawn after", async ({
  page,
}) => {
  const sprite = readFileSync(resolve(docs, "mockups/icons.svg"), "utf8");
  const symbols = sprite.match(/<symbol[^]*?<\/symbol>/g) ?? [];
  const drawn: Record<string, IconMetrics> = {};
  for (const symbol of symbols)
    drawn[/id="icon-([^"]+)"/.exec(symbol)![1]] = await page.evaluate(
      iconMetrics,
      symbol,
    );
  expect(
    Object.keys(drawn),
    "icons.svg and dtf-map.json name the same icons",
  ).toEqual(Object.keys(icons));

  const longest = ([left, top, right, bottom]: IconMetrics["ink"]) =>
    Math.max(right - left, bottom - top);
  const differences: string[] = [];
  for (const [name, { follows, derived_from }] of Object.entries(icons)) {
    const { ink, stroke } = drawn[name];
    const source = follows ?? derived_from!;
    // A control is measured in px and drawn here on the 24 px grid.
    const theirs = source.includes("/")
      ? { size: (specimens[source].base.height / 24) * 100, stroke }
      : {
          size: longest(dtfIcons[source].ink),
          stroke: dtfIcons[source].stroke,
        };
    // 4 % of the grid is one unit on 24 px; 0.5 % tells a stroke of 1.8 from one of 2.
    if (Math.abs(longest(ink) - theirs.size) > 4)
      differences.push(
        `${name}: size ${longest(ink)} %, ${source} ${theirs.size} %`,
      );
    if (Math.abs(stroke - theirs.stroke) > 0.5)
      differences.push(
        `${name}: stroke ${stroke} %, ${source} ${theirs.stroke} %`,
      );
    if (
      follows &&
      ink.some((edge, i) => Math.abs(edge - dtfIcons[follows].ink[i]) > 4)
    )
      differences.push(
        `${name}: ink ${ink} %, ${follows} ${dtfIcons[follows].ink} %`,
      );
  }
  expect(
    differences,
    "an icon is heavier, lighter or smaller than DTF's",
  ).toEqual([]);
});
