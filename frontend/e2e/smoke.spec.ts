import { expect, test } from "@playwright/test";
import { HealthSchema } from "../src/shared/api/generated/zod";
import { checkA11y } from "./support/axe";
import { serveFreshBinary } from "./support/server";

const wtrain = serveFreshBinary();

test("serves the shell at the base path", async ({ page }) => {
  await page.goto("./");
  await expect(
    page.getByRole("heading", { level: 1, name: "Log in to WTrain" }),
    "the Vue app did not render its translated login heading: the binary serves the placeholder, the assets failed to load or en-US.json was not loaded",
  ).toBeVisible();
  await expect(page, "the title names the page (I7-7)").toHaveTitle(
    "Log in to WTrain · WTrain",
  );
  await checkA11y(page);
});

test("runs under the server's Content-Security-Policy", async ({ page }) => {
  const refused: string[] = [];
  page.on("console", (message) => {
    if (message.text().includes("Content Security Policy"))
      refused.push(message.text());
  });
  await page.emulateMedia({ colorScheme: "dark" });
  const response = await page.goto("./login");
  expect(
    response?.headers()["content-security-policy"],
    "index.html must carry 06's policy with a nonce",
  ).toMatch(/script-src 'self' 'nonce-[A-Z2-7]+'/);
  await expect(
    page.locator("html"),
    "the inline theme script must run with the policy's nonce",
  ).toHaveAttribute("data-theme", "dark");
  await expect(
    page.getByRole("heading", { level: 1, name: "Log in to WTrain" }),
  ).toBeVisible();
  await page.getByLabel("Username").fill(wtrain().owner.username);
  await page.getByLabel("Password").fill(wtrain().owner.password);
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(page.getByRole("heading", { level: 1 })).not.toHaveText(
    "Log in to WTrain",
  );
  expect(refused, "the browser refused something the app loads").toEqual([]);
});

test("styles the shell with the design tokens and self-hosted fonts", async ({
  page,
}) => {
  await page.goto("./");
  const pageBackground = () =>
    page.evaluate(
      () => getComputedStyle(document.documentElement).backgroundColor,
    );
  // --wt-bg in 05-ux-and-design.md, "Colour": #f2f2f2 light, #161617 dark.
  expect(await pageBackground(), "light page background is not --wt-bg").toBe(
    "rgb(242, 242, 242)",
  );
  await page.evaluate(() => (document.documentElement.dataset.theme = "dark"));
  expect(await pageBackground(), "dark page background is not --wt-bg").toBe(
    "rgb(22, 22, 23)",
  );
  const loadedFonts = await page.evaluate(async () => {
    await document.fonts.ready;
    return [...document.fonts]
      .filter((font) => font.status === "loaded")
      .map((font) => `${font.family} ${font.weight}`);
  });
  expect(
    loadedFonts,
    "the page title's Roboto 500 was not served under the base path",
  ).toContain("Roboto 500");

  const moving = () =>
    page.evaluate(
      () =>
        [...document.querySelectorAll("body *")].filter(
          (element) => getComputedStyle(element).transitionDuration !== "0s",
        ).length,
    );
  expect(await moving(), "the login page has transitions").toBeGreaterThan(0);
  await page.emulateMedia({ reducedMotion: "reduce" });
  expect(
    await moving(),
    "an element still moves for an owner who asked for reduced motion",
  ).toBe(0);
});

test("answers the health check under the base path", async ({ request }) => {
  const response = await request.get("healthz");
  expect(response.status(), "GET {base}healthz").toBe(200);
  expect(await response.json()).toMatchObject({ status: "ok", database: "ok" });
});

test("the health body matches the schema generated from Go", async ({
  request,
}) => {
  const body = await (await request.get("healthz")).json();
  const parsed = HealthSchema.safeParse(body);
  expect(
    parsed.error?.issues ?? [],
    "the binary's health body drifted from the generated Zod schema",
  ).toEqual([]);
});

test("serves the OpenAPI document listing the registry routes", async ({
  request,
}) => {
  await request.post("api/v1/auth/login", { data: wtrain().owner });
  const response = await request.get("api/v1/openapi.json");
  expect(response.status(), "GET {base}api/v1/openapi.json").toBe(200);
  const doc = await response.json();
  expect(doc.openapi, "the document must be OpenAPI 3.1").toMatch(/^3\.1\./);
  expect(doc.paths).toHaveProperty(["/healthz", "get"]);
  expect(doc.paths).toHaveProperty(["/api/v1/openapi.json", "get"]);
});

test("returns 404 outside the base path", async ({ request }) => {
  const response = await request.get("/other/");
  expect(
    response.status(),
    "GET /other/ is outside the base path and must be 404",
  ).toBe(404);
});
