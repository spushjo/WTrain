#!/usr/bin/env node
// Renders icon.svg to the manifest's 192 and 512 px PNGs in public/icons/ (R3-14). Usage: node tools/icons/render.mjs
import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";

const at = (path) => new URL(path, import.meta.url);
const font = readFileSync(
  at(
    "../../node_modules/@fontsource/barlow-condensed/files/barlow-condensed-latin-600-normal.woff2",
  ),
).toString("base64");
const page = `<!doctype html><style>
${readFileSync(at("../../src/shared/ui/tokens.css"), "utf8")}
@font-face { font-family: "Barlow Condensed"; font-weight: 600; src: url(data:font/woff2;base64,${font}); }
body { margin: 0; } svg { display: block; width: 100vw; height: 100vh; }
</style>${readFileSync(at("icon.svg"), "utf8")}`;

const browser = await chromium.launch();
for (const size of [192, 512]) {
  const tab = await browser.newPage({
    viewport: { width: size, height: size },
  });
  await tab.setContent(page);
  await tab.evaluate(() => document.fonts.ready);
  await tab.screenshot({
    path: fileURLToPath(at(`../../public/icons/icon-${size}.png`)),
  });
}
await browser.close();
