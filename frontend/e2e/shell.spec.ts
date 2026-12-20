import {
  type APIRequestContext,
  expect,
  type Page,
  test,
} from "@playwright/test";
import { checkA11y } from "./support/axe";
import { type Owner, serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

// The tests share the file's owner, whose setup may run only once.
let ready: Promise<Owner> | undefined;
async function logIn(page: Page, request: APIRequestContext) {
  ready ??= completeSetup(request, wtrain().owner);
  const login = await page.request.post("api/v1/auth/login", {
    data: await ready,
  });
  expect(login.status(), "log in").toBe(200);
}

function theme(page: Page) {
  return page.locator("html");
}

test("the navigation is a bottom bar on a phone and a side bar on a desktop", async ({
  page,
  request,
}) => {
  await logIn(page, request);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("./");
  const nav = page.getByRole("navigation", { name: "Main" });
  await expect(nav.getByRole("link")).toHaveText([
    "Today",
    "History",
    "Exercises",
    "Settings",
  ]);
  await expect(nav.getByRole("link", { name: "Today" })).toHaveAttribute(
    "aria-current",
    "page",
  );
  // A floating pill: 16 px in from each side, 8 px above the bottom edge, 50 px tall (--size-tabbar).
  expect(await nav.boundingBox(), "a pill floating at the bottom edge").toEqual({
    x: 16,
    y: 844 - 8 - 50,
    width: 390 - 32,
    height: 50,
  });

  await page.goto("./settings/security");
  await expect(
    nav.getByRole("link", { name: "Settings" }),
    "Security belongs to Settings",
  ).toHaveAttribute("aria-current", "page");
  await expect(nav.locator('[aria-current="page"]')).toHaveCount(1);

  await page.setViewportSize({ width: 1280, height: 800 });
  // From 925 px the destinations are a list in the shell's 220 px first column, inset 10 px.
  expect(await nav.boundingBox(), "a list along the left edge").toMatchObject({
    x: 10,
    width: 210,
  });
  await checkA11y(page);
});

test("a system theme is dark before the app runs and follows the OS live", async ({
  page,
}) => {
  await page.emulateMedia({ colorScheme: "dark" });
  await page.route("**/assets/*.js", (route) => route.abort());
  await page.goto("./login");
  await expect(
    theme(page),
    "index.html must set the theme before the app's script loads",
  ).toHaveAttribute("data-theme", "dark");

  await page.unroute("**/assets/*.js");
  await page.reload();
  await expect(page.getByRole("button", { name: "Log in" })).toBeVisible();
  await page.emulateMedia({ colorScheme: "light" });
  await expect(
    theme(page),
    "a change of the OS preference must switch the theme",
  ).toHaveAttribute("data-theme", "light");
});

test("picking Light in Settings stores it and switches at once", async ({
  page,
  request,
}) => {
  await page.emulateMedia({ colorScheme: "dark" });
  await logIn(page, request);
  await page.goto("./settings");
  await expect(theme(page)).toHaveAttribute("data-theme", "dark");

  await page.getByRole("radio", { name: "Light" }).click();
  await expect(theme(page)).toHaveAttribute("data-theme", "light");
  await expect(page.getByRole("status")).toHaveText("Saved.");
  const profile = await (await page.request.get("api/v1/profile")).json();
  expect(profile.theme, "the stored theme").toBe("light");
  await checkA11y(page);

  await page.reload();
  await expect(
    theme(page),
    "the stored choice must outlast a reload",
  ).toHaveAttribute("data-theme", "light");
});

test("a route change moves focus to the h1 and announces the title", async ({
  page,
  request,
}) => {
  await logIn(page, request);
  await page.goto("./");
  await page
    .getByRole("navigation", { name: "Main" })
    .getByRole("link", { name: "History" })
    .click();

  await expect(
    page.getByRole("heading", { level: 1, name: "History" }),
  ).toBeFocused();
  await expect(page.locator('[aria-live="polite"]')).toHaveText("History");
  await expect(page).toHaveTitle("History · WTrain");
});

test("an unknown path shows Page not found with a way back", async ({
  page,
  request,
}) => {
  await logIn(page, request);
  await page.goto("./no/such/page");
  await expect(
    page.getByRole("heading", { level: 1, name: "Page not found" }),
  ).toBeVisible();
  await expect(
    page.getByText("There's nothing at this address."),
  ).toBeVisible();
  await checkA11y(page);

  await page.getByRole("link", { name: "Go to Today" }).click();
  await expect(page).toHaveURL(wtrain().url);
  await expect(
    page.getByRole("heading", { level: 1, name: "Today" }),
  ).toBeVisible();
});

// F-032: installable, with a worker scoped to the installation's base path (ADR-0007).
test("is installable: a web manifest and a service worker at the base path", async ({
  page,
}) => {
  await page.goto("./login");
  const href = await page
    .locator('link[rel="manifest"]')
    .evaluate((link: HTMLLinkElement) => link.href);
  const response = await page.request.get(href);
  expect(response.headers()["content-type"]).toBe("application/manifest+json");
  const manifest = await response.json();
  const accent = await page.evaluate(() =>
    getComputedStyle(document.documentElement)
      .getPropertyValue("--wt-accent")
      .trim(),
  );
  expect(manifest.name).toBe("WTrain");
  expect(
    manifest.theme_color,
    "the theme colour is the light theme's --wt-accent",
  ).toBe(accent);
  expect(manifest.icons.map((i: { sizes: string }) => i.sizes)).toEqual([
    "192x192",
    "512x512",
  ]);
  for (const icon of manifest.icons) {
    const image = await page.request.get(new URL(icon.src, href).href);
    expect(image.status(), `icon ${icon.src}`).toBe(200);
    expect(image.headers()["content-type"]).toBe("image/png");
  }
  expect(
    await page.evaluate(
      async () => (await navigator.serviceWorker.ready).scope,
    ),
    "the worker's scope is the base path, so another installation on the host is not its",
  ).toBe(wtrain().url);
});
