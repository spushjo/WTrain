// Captures every story in frontend/storybook-static (make build-storybook) in light and dark.
//   node design-capture/wtrain/scripts/storybook.mjs [filter]
// Each story renders once per theme in its own .sb-theme frame (frontend/.storybook/preview.ts);
// the frame of each theme is saved as storybook/<story-id>--<theme>.png, with data-theme on <html>
// set to the same theme for anything teleported out of the frame. A story pinned to one theme
// (parameters.theme, the dialogs) is shown with that frame's and <html>'s data-theme switched.
// Writes scripts/results/storybook.json with the outcome per story.
import { spawn } from "node:child_process";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright";

const here = dirname(fileURLToPath(import.meta.url));
const out = resolve(here, "..");
const staticDir = resolve(here, "../../../frontend/storybook-static");
const filter = process.argv[2] ?? "";
const port = 6107;
mkdirSync(resolve(out, "storybook"), { recursive: true });
mkdirSync(resolve(here, "results"), { recursive: true });

const index = JSON.parse(readFileSync(resolve(staticDir, "index.json"), "utf8"));
const stories = Object.values(index.entries).filter(
  (e) => e.type === "story" && e.id.includes(filter),
);

const server = spawn("python3", ["-m", "http.server", String(port), "--bind", "127.0.0.1"], {
  cwd: staticDir,
  stdio: "ignore",
});
await new Promise((r) => setTimeout(r, 1000));

const browser = await chromium.launch({
  executablePath: process.env.PW_CHROMIUM ?? "/opt/pw-browsers/chromium",
});
const context = await browser.newContext({
  viewport: { width: 1280, height: 800 },
  deviceScaleFactor: 2,
  reducedMotion: "reduce",
});
const results = [];
for (const story of stories) {
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(String(e)));
  try {
    await page.goto(
      `http://127.0.0.1:${port}/iframe.html?id=${story.id}&viewMode=story`,
    );
    await page.locator(".sb-theme").first().waitFor({ timeout: 20_000 });
    // Play functions run after the first render; give them and fonts time.
    await page.evaluate(() => document.fonts.ready);
    await page.waitForTimeout(story.tags.includes("play-fn") ? 2500 : 600);
    const frames = await page.locator(".sb-theme").count();
    const files = [];
    for (const theme of ["light", "dark"]) {
      await page.evaluate(
        ([t, single]) => {
          document.documentElement.dataset.theme = t;
          if (single)
            for (const f of document.querySelectorAll(".sb-theme"))
              f.setAttribute("data-theme", t);
        },
        [theme, frames === 1],
      );
      await page.waitForTimeout(250);
      const path = resolve(out, "storybook", `${story.id}--${theme}.png`);
      const dialog = page.locator("[role=dialog], [role=alertdialog]");
      if (frames === 1 || (await dialog.count()) > 0) {
        await page.screenshot({ path, fullPage: true, animations: "disabled", caret: "hide" });
      } else {
        await page
          .locator(`.sb-theme[data-theme="${theme}"]`)
          .screenshot({ path, animations: "disabled", caret: "hide" });
      }
      files.push(`storybook/${story.id}--${theme}.webp`);
    }
    results.push({ id: story.id, title: story.title, name: story.name, status: "captured", files, frames, errors });
    console.log("ok  ", story.id);
  } catch (e) {
    results.push({ id: story.id, title: story.title, name: story.name, status: "failed", files: [], reason: String(e).slice(0, 300), errors });
    console.log("FAIL", story.id, String(e).slice(0, 200));
  }
  await page.close();
}
await browser.close();
server.kill();

const resultsPath = resolve(here, "results/storybook.json");
let merged = results;
if (filter) {
  const prev = (() => {
    try {
      return JSON.parse(readFileSync(resultsPath, "utf8"));
    } catch {
      return [];
    }
  })();
  const fresh = new Set(results.map((r) => r.id));
  merged = [...prev.filter((r) => !fresh.has(r.id)), ...results];
}
merged.sort((a, b) => a.id.localeCompare(b.id));
writeFileSync(resultsPath, JSON.stringify(merged, null, 2));
console.log(`${results.filter((r) => r.status === "captured").length}/${results.length} captured`);
