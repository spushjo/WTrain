// Shared helpers for the capture specs. Each spec reaches a state, then calls shoot(), which saves
// one full-page PNG per theme for the running project (viewport) and records the entry's result in
// results/<id>--<viewport>.json. scripts/finish.py turns the PNGs into WebP and merges the results
// into coverage.json.
import { mkdirSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import {
  type APIRequestContext,
  type BrowserContext,
  type Page,
  test,
} from "@playwright/test";
import { type Owner } from "../../../../frontend/e2e/support/server";
import { completeSetup } from "../../../../frontend/e2e/support/setup";
import { seedHistory } from "../../../../frontend/e2e/support/seed";

export { serveFreshBinary } from "../../../../frontend/e2e/support/server";
export {
  asOf,
  history,
  nextSession,
  seedHistory,
} from "../../../../frontend/e2e/support/seed";
export { completeSetup } from "../../../../frontend/e2e/support/setup";

export const OUT = resolve(import.meta.dirname, "../..");
const SCREENS = resolve(OUT, "screens");
const RESULTS = resolve(OUT, "scripts/results");
mkdirSync(SCREENS, { recursive: true });
mkdirSync(RESULTS, { recursive: true });

const THEMES = ["light", "dark"] as const;

function viewport(): string {
  return test.info().project.name;
}

export interface ShootOptions {
  // Clip to the viewport instead of the full page (dialogs, sticky headings).
  fullPage?: boolean;
  note?: string;
}

// Saves <id>--<viewport>--<theme>.png for both themes and records the entry as captured.
export async function shoot(
  page: Page,
  id: string,
  options: ShootOptions = {},
): Promise<void> {
  const files: string[] = [];
  // The BEM blocks on the page, for components.md ("screens it appears on").
  const blocks = await page.evaluate(() => {
    const found = new Set<string>();
    for (const el of document.querySelectorAll("[class]"))
      for (const c of el.classList) found.add(c.split("__")[0].split("--")[0]);
    return [...found].sort();
  });
  for (const theme of THEMES) {
    await setTheme(page, theme);
    const name = `${id}--${viewport()}--${theme}`;
    await screenshotTall(page, resolve(SCREENS, `${name}.png`), options.fullPage ?? true);
    files.push(`screens/${name}.webp`);
  }
  await setTheme(page, "light");
  writeResult(id, { status: "captured", files, blocks, note: options.note ?? "" });
}

// A full-page shot taken by growing the viewport to the page's height, so fixed elements (the
// bottom navigation, the action bar, the side navigation's height) sit where a user would see them
// at the end of the page instead of being painted once mid-page.
export async function screenshotTall(
  page: Page,
  path: string,
  tall: boolean,
): Promise<void> {
  const original = page.viewportSize()!;
  if (tall) {
    for (let i = 0; i < 3; i++) {
      const h = await page.evaluate(() =>
        Math.max(document.documentElement.scrollHeight, document.body.scrollHeight),
      );
      const now = page.viewportSize()!;
      if (h <= now.height) break;
      await page.setViewportSize({ width: original.width, height: Math.min(h, 12000) });
      await page.waitForTimeout(200);
    }
  }
  await page.evaluate(() => window.scrollTo(0, 0));
  await page.screenshot({ path, animations: "disabled", caret: "hide", scale: "device" });
  if (tall) await page.setViewportSize(original);
}

export function notReproducible(id: string, reason: string): void {
  writeResult(id, { status: "not-reproducible", files: [], reason });
}

function writeResult(id: string, result: object): void {
  writeFileSync(
    resolve(RESULTS, `${id}--${viewport()}.json`),
    JSON.stringify({ id, viewport: viewport(), ...result }, null, 2),
  );
}

// The owner's theme is `system`; the attribute and the emulated preference agree either way.
export async function setTheme(
  page: Page,
  theme: "light" | "dark",
): Promise<void> {
  await page.emulateMedia({ colorScheme: theme });
  await page.evaluate((t) => {
    document.documentElement.dataset.theme = t;
    localStorage.setItem("wtrain.theme", t);
  }, theme);
  // Transitions are 150 ms; let any re-render settle.
  await page.waitForTimeout(250);
}

// A fresh owner past setup with the history fixture, the browser signed in and its clock at as_of.
export async function signedInWithHistory(
  page: Page,
  request: APIRequestContext,
  owner: Owner,
): Promise<Record<string, string>> {
  const fresh = await completeSetup(request, owner);
  return seedHistory(page, fresh);
}

// A fresh owner past setup with an empty database, the browser signed in and its clock at as_of.
export async function signedInEmpty(
  page: Page,
  request: APIRequestContext,
  owner: Owner,
): Promise<{ csrf: string }> {
  const fresh = await completeSetup(request, owner);
  const login = await page.request.post("api/v1/auth/login", { data: fresh });
  if (login.status() !== 200) throw new Error(`login ${login.status()}`);
  const csrf = (await login.json()).csrf_token as string;
  const { asOf } = await import("../../../../frontend/e2e/support/seed");
  await page.clock.install({ time: new Date(asOf) });
  return { csrf };
}

// The CSRF token of the page's signed-in session, for API writes made by a spec.
export async function csrfOf(page: Page): Promise<string> {
  const me = await page.request.get("api/v1/auth/me");
  return (await me.json()).csrf_token as string;
}

export async function api(
  page: Page,
  method: "get" | "post" | "put" | "patch" | "delete",
  path: string,
  data?: object,
): Promise<{ status: number; body: unknown }> {
  const headers = { "X-CSRF-Token": await csrfOf(page) };
  const res = await page.request[method](`api/v1/${path}`, { headers, data });
  const text = await res.text();
  let body: unknown = text;
  try {
    body = JSON.parse(text);
  } catch {
    /* not JSON */
  }
  if (res.status() >= 400)
    throw new Error(`${method} ${path}: ${res.status()} ${text}`);
  return { status: res.status(), body };
}

const isRead = (url: string, method: string) =>
  method === "GET" && /\/api\/v1\//.test(url) && !/\/api\/v1\/auth\/me/.test(url);

// Every API read (but auth/me) waits forever: the loading skeletons.
export async function holdReads(
  page: Page,
  match: (url: string) => boolean = () => true,
): Promise<void> {
  await page.route("**/api/v1/**", async (route) => {
    const r = route.request();
    if (isRead(r.url(), r.method()) && match(r.url())) return; // never answered
    return route.fallback();
  });
}

// Every API read (but auth/me) answers 500 without an envelope: the error state.
export async function failReads(
  page: Page,
  match: (url: string) => boolean = () => true,
): Promise<void> {
  await page.route("**/api/v1/**", async (route) => {
    const r = route.request();
    if (isRead(r.url(), r.method()) && match(r.url()))
      return route.fulfill({
        status: 500,
        contentType: "application/json",
        body: JSON.stringify({
          error: {
            code: "internal",
            message_key: "api.error.internal",
            message: "Something went wrong on the server.",
            fields: [],
            request_id: "capture",
          },
        }),
      });
    return route.fallback();
  });
}

// Every API call gets no answer and the browser believes it is offline; the router guard falls back
// to the kept Me (localStorage wtrain.me), so the page opens in its offline state.
export async function offlineEverything(page: Page): Promise<void> {
  await page.addInitScript(() => {
    Object.defineProperty(Navigator.prototype, "onLine", {
      get: () => false,
      configurable: true,
    });
  });
  await page.route("**/api/v1/**", (route) =>
    route.abort("internetdisconnected"),
  );
}

// Rewrites the JSON body of matching GET answers.
export async function rewriteJson(
  page: Page | BrowserContext,
  pattern: string | RegExp,
  edit: (body: any) => any,
): Promise<void> {
  await page.route(pattern, async (route) => {
    if (route.request().method() !== "GET") return route.fallback();
    const res = await route.fetch();
    const body = await res.json();
    await route.fulfill({ response: res, json: edit(body) });
  });
}

// Waits for the page's h1 and for no skeleton to remain.
export async function settled(page: Page): Promise<void> {
  await page.getByRole("heading", { level: 1 }).first().waitFor();
  await page
    .locator(".skeleton")
    .first()
    .waitFor({ state: "detached", timeout: 15_000 })
    .catch(() => {});
  await page.waitForTimeout(300);
}

// The four states of every data screen (05, "Screens"): loading, error, offline with cached data and
// offline without. `path` is relative to the base path; `ready` waits for the loaded screen. Each
// state opens in a fresh page of the same (signed-in) context, so routes never leak between them.
export async function captureGeneric(
  context: BrowserContext,
  route: string,
  path: string,
  ready: (page: Page) => Promise<void> = settled,
): Promise<void> {
  // Loading: reads never answer; the skeleton shows after its 300 ms delay.
  {
    const page = await context.newPage();
    await holdReads(page);
    await page.goto(path);
    await page.getByText("Loading…").first().waitFor({ state: "attached" });
    await page.waitForTimeout(800);
    await shoot(page, `${route}--loading`);
    await page.close();
  }
  // Error: reads answer 500 (TanStack Query retries three times first).
  {
    const page = await context.newPage();
    await failReads(page);
    await page.goto(path);
    await page
      .getByRole("button", { name: "Try again" })
      .first()
      .waitFor({ timeout: 40_000 });
    await page.waitForTimeout(300);
    await shoot(page, `${route}--error`);
    await page.close();
  }
  // Offline with cached data: the screen loads, then the network goes.
  {
    const page = await context.newPage();
    await page.goto(path);
    await ready(page);
    await context.setOffline(true);
    await page.getByText(/^Offline — /).first().waitFor();
    await page.waitForTimeout(300);
    await shoot(page, `${route}--offline-cached`);
    await context.setOffline(false);
    await page.close();
  }
  // Offline without cached data: no read gets an answer; Me comes from localStorage.
  {
    const page = await context.newPage();
    await offlineEverything(page);
    await page.goto(path);
    await page
      .getByText("You're offline and this hasn't been loaded before.")
      .first()
      .waitFor({ timeout: 20_000 });
    await page.waitForTimeout(300);
    await shoot(page, `${route}--offline-uncached`);
    await page.close();
  }
}
