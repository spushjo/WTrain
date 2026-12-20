import { expect, test } from "@playwright/test";
import { serveFreshBinary, shoot } from "./lib";

const wtrain = serveFreshBinary();

test("login states", async ({ page, context }) => {
  await page.goto("./login");
  const title = page.getByRole("heading", { level: 1, name: "Log in to WTrain" });
  await expect(title).toBeVisible();
  await shoot(page, "login--idle");

  await page.getByLabel("Username").fill(wtrain().owner.username);
  await page.getByLabel("Password", { exact: true }).fill("correct horse battery");
  await page.getByRole("button", { name: "Show" }).click();
  await expect(page.getByRole("button", { name: "Hide" })).toBeVisible();
  await shoot(page, "login--password-shown");
  await page.getByRole("button", { name: "Hide" }).click();

  // Wrong password: the inline error above the fields.
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(page.getByText("That username and password don't match.")).toBeVisible();
  await page.locator(":focus").evaluate((el) => (el as HTMLElement).blur());
  await shoot(page, "login--invalid-credentials");

  // Throttled: 429 with Retry-After.
  await page.route("**/api/v1/auth/login", (route) =>
    route.fulfill({
      status: 429,
      headers: { "Retry-After": "42" },
      contentType: "application/json",
      body: JSON.stringify({
        error: { code: "rate_limited", message_key: "api.error.rate_limited", message: "Too many attempts.", fields: [], request_id: "capture" },
      }),
    }),
  );
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(page.getByText("Too many attempts. Try again in 42 seconds.")).toBeVisible();
  await page.locator(":focus").evaluate((el) => (el as HTMLElement).blur());
  await shoot(page, "login--throttled");
  await page.unroute("**/api/v1/auth/login");

  // Submitting: the login call never answers.
  await page.route("**/api/v1/auth/login", () => {});
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(page.getByLabel("Username")).toBeDisabled();
  await shoot(page, "login--submitting");
  await page.unroute("**/api/v1/auth/login");

  // Offline from the start.
  const offline = await context.newPage();
  await offline.addInitScript(() =>
    Object.defineProperty(Navigator.prototype, "onLine", { get: () => false, configurable: true }),
  );
  await offline.goto("./login");
  await expect(offline.getByText("You're offline. Connect to the internet to log in.")).toBeVisible();
  await shoot(offline, "login--offline");
});
