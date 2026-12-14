import { expect, test } from "@playwright/test";
import { checkA11y } from "./support/axe";

test("serves the shell at the base path", async ({ page }) => {
  await page.goto("./");
  await expect(page).toHaveTitle("WTrain");
  await expect(
    page.getByRole("heading", { level: 1, name: "WTrain" }),
    "the Vue app did not render its heading: the binary serves the placeholder or the assets failed to load",
  ).toBeVisible();
  await checkA11y(page);
});

test("styles the shell with the design tokens and self-hosted fonts", async ({
  page,
}) => {
  await page.goto("./");
  const pageBackground = () =>
    page.evaluate(
      () => getComputedStyle(document.documentElement).backgroundColor,
    );
  // --wt-bg in 05-ux-and-design.md, "Colour": #f2f3f5 light, #0d0f11 dark.
  expect(await pageBackground(), "light page background is not --wt-bg").toBe(
    "rgb(242, 243, 245)",
  );
  await page.evaluate(() => (document.documentElement.dataset.theme = "dark"));
  expect(await pageBackground(), "dark page background is not --wt-bg").toBe(
    "rgb(13, 15, 17)",
  );
  const loadedFonts = await page.evaluate(async () => {
    await document.fonts.ready;
    return [...document.fonts]
      .filter((font) => font.status === "loaded")
      .map((font) => `${font.family} ${font.weight}`);
  });
  expect(
    loadedFonts,
    "the page title's Barlow Condensed 600 was not served under the base path",
  ).toContain("Barlow Condensed 600");
});

test("answers the health check under the base path", async ({ request }) => {
  const response = await request.get("healthz");
  expect(response.status(), "GET {base}healthz").toBe(200);
  expect(await response.json()).toMatchObject({ status: "ok", database: "ok" });
});

test("returns 404 outside the base path", async ({ request }) => {
  const response = await request.get("/other/");
  expect(
    response.status(),
    "GET /other/ is outside the base path and must be 404",
  ).toBe(404);
});
