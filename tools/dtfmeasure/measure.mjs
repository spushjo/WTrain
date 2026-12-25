// Measures the rendered DTF design system into docs/design/dtf-tokens.json and dtf-measurements.json.
// Usage: node tools/dtfmeasure/measure.mjs [version]. Needs the artifact's project/ folder in bin/dtf-ref/.
import { copyFileSync, existsSync, readFileSync, writeFileSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { computedLook } from "../../frontend/e2e/support/computedStyle.ts";
import { iconMetrics } from "../../frontend/e2e/support/iconMetrics.ts";

const here = dirname(fileURLToPath(import.meta.url));
const root = join(here, "../..");
const ref = join(root, "bin/dtf-ref");
const design = join(root, "docs/design");
const { chromium } = createRequire(join(root, "frontend/package.json"))("@playwright/test");

if (!existsSync(join(ref, "project/components/bundle.js"))) {
  console.error("bin/dtf-ref/project is missing: download the DTF artifact there first (docs/redesign/dtf/1-design-spec.md)");
  process.exit(1);
}
const tokensFile = join(design, "dtf-tokens.json");
const version = process.argv[2] ?? JSON.parse(readFileSync(tokensFile, "utf8")).artifact_version;
for (const file of ["gallery.html", "gallery.js"]) copyFileSync(join(here, file), join(ref, file));

const TAB_ICONS = { active: ".dtf-tab-bar__item_active svg", item: ".dtf-tab-bar__item:not(.dtf-tab-bar__item_active) svg" };
// The parts worth measuring inside a specimen; "root" is the component's own element.
const PARTS = {
  Button: { icon: "svg" },
  Alert: { icon: ".dtf-alert__icon", text: ".dtf-alert__text", action: ".dtf-alert__action" },
  Checkbox: { control: ".dtf-choice__control", caption: ".dtf-choice__caption" },
  Radio: { control: ".dtf-choice__control", caption: ".dtf-choice__caption" },
  Field: { frame: ".dtf-field__frame", input: ".dtf-field__input", message: ".dtf-field__message" },
  Textarea: { frame: ".dtf-field__frame", input: "textarea" },
  Select: { frame: ".dtf-field__frame", value: ".dtf-select__value", icon: ".dtf-field__icon" },
  Tabs: { active: ".dtf-tabs__tab_active", tab: ".dtf-tabs__tab:not(.dtf-tabs__tab_active)" },
  Navbar: { title: ".dtf-navbar__title" },
  Sidebar: { item: ".dtf-nav-item", icon: ".dtf-nav-item__icon", label: ".dtf-nav-item__label" },
  NavItem: { icon: ".dtf-nav-item__icon", label: ".dtf-nav-item__label" },
  NewsWidget: { item: ".dtf-news__item", title: ".dtf-news__title", more: ".dtf-news__more" },
  PostCard: {
    header: ".dtf-post__header", name: ".dtf-author__name", time: ".dtf-author__time time",
    title: ".dtf-post-title", text: ".dtf-block-text", count: ".dtf-footer-button__label",
  },
  PopularComments: { title: ".dtf-popular__title", item: ".dtf-popular__item", text: ".dtf-popular__text" },
  SkeletonContent: { bar: ".dtf-skeleton-bar" },
  TabBar: { bar: ".dtf-tab-bar", ...TAB_ICONS },
  Header: { bar: ".dtf-header", layout: ".dtf-header__layout" },
  Menu: { surface: ".dtf-popover__surface", selected: ".dtf-menu-item_selected", item: ".dtf-menu-item:not(.dtf-menu-item_selected)", tick: ".dtf-menu-item__tick" },
};
const STATEFUL = /^(Button\/(primary|secondary|minimal|transparent|negative)\/(m|xl)|Field\/default|Checkbox\/(off|on)|LinkButton\/default|NavItem\/default)$/;
const COMBOS = [["1280", "light"], ["1280", "dark"], ["390", "light"], ["390", "dark"]];

const url = (theme, screen) => `${pathToFileURL(join(ref, "gallery.html"))}?theme=${theme}${screen ? `&screen=${screen}` : ""}`;
const collected = {};
const record = (id, combo, look) => ((collected[id] ??= {})[combo] = look);

const names = [...new Set(readFileSync(join(ref, "project/components/bundle.css"), "utf8").match(/--(?:theme|layout)-[a-z0-9-]+(?=\s*:)/g))].sort();
const tokens = Object.fromEntries(names.map((name) => [name, {}]));

const browser = await chromium.launch();

// The DTF icons that WTrain's own icons are drawn after, named in dtf-map.json.
const icons = {};
{
  const page = await browser.newPage();
  await page.goto(url("light"));
  const wanted = Object.values(JSON.parse(readFileSync(join(design, "dtf-map.json"), "utf8")).icons)
    .map((entry) => entry.follows ?? entry.derived_from)
    .filter((name) => !name.includes("/"));
  for (const name of [...new Set(wanted)].sort()) {
    const symbol = await page.locator(`#sprite-${name}`).evaluate((element) => new XMLSerializer().serializeToString(element));
    icons[name] = await page.evaluate(iconMetrics, symbol);
  }
  await page.close();
}
for (const [width, theme] of COMBOS) {
  const combo = `${width}-${theme}`;
  const page = await browser.newPage({ viewport: { width: Number(width), height: 900 } });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto(url(theme));
  await page.waitForFunction(() => document.querySelectorAll("[data-ref]").length > 0);
  await page.evaluate(() => document.fonts.ready);
  await page.addStyleTag({ content: "*,*::before,*::after{transition:none!important;animation:none!important}" });

  if (width === "1280") {
    const values = await page.evaluate((list) => {
      const style = getComputedStyle(document.documentElement);
      return list.map((name) => style.getPropertyValue(name).replace(/\s+/g, " ").trim());
    }, names);
    names.forEach((name, i) => (tokens[name][theme] = values[i]));
  }

  for (const id of await page.$$eval("[data-ref]", (all) => all.map((e) => e.dataset.ref))) {
    const specimen = page.locator(`[data-ref="${id}"]`);
    if (await specimen.locator("[data-error]").count()) throw new Error(`${id} did not render`);
    const own = specimen.locator(":scope > *").first();
    record(id, combo, await own.evaluate(computedLook));
    for (const [part, selector] of Object.entries(PARTS[id.split("/")[0]] ?? {})) {
      const target = specimen.locator(selector).first();
      if (await target.count()) record(`${id}#${part}`, combo, await target.evaluate(computedLook));
    }
    if (!STATEFUL.test(id)) continue;
    const part = { Field: ["frame", ".dtf-field__frame"], Checkbox: ["control", ".dtf-choice__control"] }[id.split("/")[0]];
    const shown = part ? specimen.locator(part[1]) : own;
    const name = part ? `${id}#${part[0]}` : id;
    await own.hover();
    record(`${name}:hover`, combo, await shown.evaluate(computedLook));
    if (id.startsWith("Button")) {
      await page.mouse.down();
      record(`${name}:active`, combo, await shown.evaluate(computedLook));
      await page.mouse.up();
    }
    if (id.startsWith("Field")) {
      await specimen.locator("input").focus();
      record(`${name}:focus`, combo, await shown.evaluate(computedLook));
    }
    await page.evaluate(() => document.activeElement?.blur());
    await page.mouse.move(0, 0);
  }

  await page.goto(url(theme, "modal"));
  await page.addStyleTag({ content: "*,*::before,*::after{animation:none!important}" });
  for (const [part, selector] of [["overlay", ".dtf-modal"], ["window", ".dtf-modal__window"], ["header", ".dtf-modal__header"], ["title", ".dtf-modal__title"], ["content", ".dtf-modal__content"], ["close", ".dtf-modal__close"]])
    record(`Modal/default#${part}`, combo, await page.locator(selector).first().evaluate(computedLook));

  await page.goto(url(theme, "page"));
  if (width === "390") {
    for (const [part, selector] of Object.entries({ strip: ".dtf-bar_bottom", bar: ".dtf-tab-bar", ...TAB_ICONS }))
      record(`TabBar/page#${part}`, combo, await page.locator(selector).first().evaluate(computedLook));
  }
  await page.close();
}
await browser.close();

// Each specimen keeps its 1280 px light look whole; the other three list only what differs from it.
const specimens = {};
for (const [id, combos] of Object.entries(collected)) {
  const base = combos["1280-light"] ?? combos["390-light"];
  const entry = { base };
  for (const combo of COMBOS.map((pair) => pair.join("-"))) {
    if (!combos[combo]) continue;
    const diff = Object.fromEntries(Object.entries(combos[combo]).filter(([key, value]) => value !== base[key]));
    if (Object.keys(diff).length) entry[combo] = diff;
  }
  specimens[id] = entry;
}
// One entry per line, so that a diff names the look or token that moved.
const write = (file, groups) => {
  const parts = Object.entries(groups).map(([key, entries]) => {
    const lines = Object.entries(entries).map(([name, value]) => `  ${JSON.stringify(name)}: ${JSON.stringify(value)}`);
    return ` "${key}": {\n${lines.join(",\n")}\n }`;
  });
  writeFileSync(file, `{\n "artifact_version": ${JSON.stringify(version)},\n${parts.join(",\n")}\n}\n`);
};
write(tokensFile, { tokens });
write(join(design, "dtf-measurements.json"), { icons, specimens });
console.log(`measured ${Object.keys(specimens).length} looks and ${names.length} tokens`);
