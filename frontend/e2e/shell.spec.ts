import {
  type APIRequestContext,
  expect,
  type Locator,
  type Page,
  test,
} from "@playwright/test";
import { checkA11y } from "./support/axe";
import { history, seedHistory } from "./support/seed";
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
  expect(await nav.boundingBox(), "a bar along the bottom edge").toEqual({
    x: 0,
    y: 844 - 66,
    width: 390,
    height: 66,
  });

  await page.goto("./settings/security");
  await expect(
    nav.getByRole("link", { name: "Settings" }),
    "Security belongs to Settings",
  ).toHaveAttribute("aria-current", "page");
  await expect(nav.locator('[aria-current="page"]')).toHaveCount(1);

  await page.setViewportSize({ width: 1280, height: 800 });
  expect(await nav.boundingBox(), "a 220 px bar under the header").toMatchObject(
    { x: 0, y: 60, width: 220 },
  );
  await checkA11y(page);
});

// 05, "Responsive rules": the last width of each layout and the first of the next.
const phone = { rounded: false, padding: "16px" };
const island = { rounded: true, padding: "20px" };
const layouts = [
  { width: 320, nav: [0, 320], reading: [0, 320], panel: phone },
  { width: 639, nav: [0, 639], reading: [0, 639], panel: phone },
  { width: 640, nav: [0, 640], reading: [0, 640], panel: island },
  { width: 924, nav: [0, 924], reading: [142, 640], panel: island },
  { width: 925, nav: [20.5, 220], reading: [264.5, 640], panel: island },
  { width: 1239, nav: [177.5, 220], reading: [421.5, 640], panel: island },
  {
    width: 1240,
    nav: [0, 220],
    reading: [270, 640],
    right: [930, 300],
    panel: island,
  },
  {
    width: 1600,
    nav: [160, 220],
    reading: [430, 640],
    right: [1130, 300],
    panel: island,
  },
];

test("layout changes at the three breakpoints", async ({ page, request }) => {
  await logIn(page, request);
  await seedHistory(page, await ready!);
  await page.goto("./");
  const nav = page.getByRole("navigation", { name: "Main" });
  const since = page.getByRole("region", { name: "Since last trained" });
  const changed = page.getByRole("region", { name: "What changed" });
  await expect(changed).toBeVisible();
  const box = async (part: Locator) => (await part.boundingBox())!;
  const sideways = () =>
    page.evaluate(
      () =>
        document.documentElement.scrollWidth -
        document.documentElement.clientWidth,
    );

  for (const { width, right, ...wanted } of layouts) {
    await page.setViewportSize({ width, height: 600 });
    const [bar, reading, other] = [
      await box(nav),
      await box(since),
      await box(changed),
    ];
    const panel = await since.evaluate((element) => {
      const style = getComputedStyle(element);
      return { rounded: style.borderTopLeftRadius !== "0px", padding: style.paddingLeft };
    });
    expect(
      {
        nav: [bar.x, bar.width],
        reading: [reading.x, reading.width],
        right: [other.x, other.width],
        panel,
      },
      `columns and surfaces at ${width} px`,
    ).toEqual({ ...wanted, right: right ?? wanted.reading });
    expect(
      bar.y === 60,
      `at ${width} px the navigation is ${width < 925 ? "the tab bar" : "the side bar"}`,
    ).toBe(width >= 925);
    expect(
      other.y > reading.y,
      `at ${width} px the right column ${right ? "stands beside" : "follows"} the reading column`,
    ).toBe(!right);
    expect(await sideways(), `Today scrolls sideways at ${width} px`).toBe(0);
  }

  await page
    .getByRole("region", { name: "Next: Pull-up" })
    .getByRole("button", { name: "Start pull-up" })
    .click();
  const log = page.getByRole("button", { name: /^Log set 1/ });
  await expect(log).toBeVisible();
  for (const [width, screen, sticks] of [
    [320, 400, true],
    [924, 400, true],
    [925, 600, false],
    // A large phone held sideways is as wide as a small desktop window.
    [932, 430, true],
  ] as const) {
    await page.setViewportSize({ width, height: screen });
    const { y, height } = await box(log);
    expect(
      y + height <= screen,
      `at ${width} x ${screen} px the action bar ${sticks ? "sticks to the bottom edge" : "sits in the flow"}`,
    ).toBe(sticks);
  }

  await page.setViewportSize({ width: 320, height: 400 });
  await page.evaluate(() => scrollTo(0, document.body.scrollHeight));
  await expect(
    page.getByRole("button", { name: "Finish" }),
    "on a phone the Log screen's page header stays at the top",
  ).toBeInViewport({ ratio: 1 });
  const session = page.url();
  const exercise = await page.request.get("api/v1/exercises");
  const [{ id }] = (await exercise.json()).items;
  for (const path of [
    session,
    "./history",
    "./exercises",
    "./exercises/new",
    `./exercises/${id}`,
    "./settings",
    "./settings/security",
    "./settings/data",
    "./no/such/page",
  ]) {
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await page.waitForLoadState("networkidle");
    expect(await sideways(), `${path} scrolls sideways at 320 px`).toBe(0);
  }

  await page.goto(session);
  await expect(log).toBeVisible();
  await page.context().clearCookies();
  await log.click();
  await expect(page.getByRole("link", { name: /^Signed out/ })).toBeVisible();
  expect(
    await sideways(),
    "the signed-out banner must wrap on a phone, not push the page sideways",
  ).toBe(0);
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

// I56-1: the network drops while a screen is open, and coming back to the app refreshes it.
test.describe("when a refresh fails", () => {
  const fresh = serveFreshBinary();
  // Without the worker's cache every read really fails, as on the first visit.
  test.use({ serviceWorkers: "block" });

  test("a screen keeps what it has loaded and says why it is old", async ({
    page,
    request,
  }) => {
    const owner = await completeSetup(request, fresh().owner);
    const ids = await seedHistory(page, owner);
    const workout = history.workouts.at(-1)!.id;
    const main = page.getByRole("main");
    const again = main.getByRole("button", { name: "Try again" });
    const offline = main.getByText(/^Offline — this may not be up to date/);
    const screens = [
      [`workouts/${workout}/log`, main.getByRole("list", { name: "Sets" })],
      [
        `workouts/${workout}`,
        main.getByRole("region", { name: "Compared with last time" }),
      ],
      ["exercises", main.getByRole("list", { name: "Exercises" })],
      ["settings", main.getByRole("group", { name: "Units" })],
      ["settings/security", main.getByRole("list", { name: "Sessions" })],
      ["history", main.getByRole("heading", { level: 2 }).first()],
      ["./", main.getByRole("region", { name: "Next: Pull-up" })],
    ] as const;
    const refresh = () =>
      page.evaluate(() => dispatchEvent(new Event("visibilitychange")));
    const refreshInVain = async () => {
      let refused = 0;
      let failed = 0;
      page.on("requestfailed", () => failed++);
      await page.route("**/api/v1/**", (route) => {
        refused++;
        return route.abort("internetdisconnected");
      });
      await refresh();
      await expect(offline, "the banner says the refresh failed").toBeVisible();
      await expect.poll(() => failed, "every read failed").toBe(refused);
    };

    for (const [path, content] of screens) {
      await page.goto(path);
      await expect(content, `${path} loads`).toBeVisible();
      await page.waitForLoadState("networkidle");
      await refreshInVain();
      await expect(again, `${path} must not turn into an error`).toHaveCount(0);
      await expect(content, `${path} keeps its content`).toBeVisible();
      page.removeAllListeners("requestfailed");
      await page.unrouteAll();
    }

    await page.goto(`exercises/${ids["pull-up"]}/edit`);
    const name = page.getByLabel("Name");
    await name.fill("Weighted pull-up");
    await refreshInVain();
    await expect(name, "a form keeps what was typed").toHaveValue(
      "Weighted pull-up",
    );
    await page.unrouteAll();
    // Longer than the longest wait before the next try (ADR-0007).
    await page.clock.runFor(30_000);
    await expect(offline, "the banner goes once the server answers").toHaveCount(
      0,
    );

    await page.goto("history");
    await expect(screens[5][1]).toBeVisible();
    await page.waitForLoadState("networkidle");
    await refreshInVain();
    const csrf = await page.request.get("api/v1/auth/me");
    const headers = { "X-CSRF-Token": (await csrf.json()).csrf_token };
    for (const { id } of history.workouts.slice(0, -1))
      await page.request.delete(`api/v1/workouts/${id}`, { headers });
    await page.unrouteAll();
    await page.clock.runFor(30_000);
    await expect(
      main.getByRole("heading", { level: 2 }),
      "the screen is fresh again by itself, not only without its banner",
    ).toHaveCount(1);

    await page.goto(`workouts/${workout}`);
    await expect(screens[1][1]).toBeVisible();
    const gone = await page.request.delete(`api/v1/workouts/${workout}`, {
      headers,
    });
    expect(gone.status()).toBe(204);
    await refresh();
    await expect(
      again,
      "a workout deleted on another device does not stay on screen",
    ).toBeVisible();

    await page.goto("exercises");
    await expect(screens[2][1]).toBeVisible();
    await page.context().clearCookies();
    await refresh();
    await expect(
      main.getByRole("link", { name: "Signed out — log in again. Nothing is lost." }),
      "an ended session asks to log in",
    ).toBeVisible();
    await expect(screens[2][1]).toBeVisible();
  });
});
