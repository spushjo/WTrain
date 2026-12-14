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
