import { expect, test } from "@playwright/test";
import { serveFreshBinary, shoot } from "./lib";

const wtrain = serveFreshBinary();
// The browser's zone is what step 2 preselects (as frontend/e2e/first-run.spec.ts does).
test.use({ timezoneId: "America/Chicago" });

// Moves focus off the field that has it, so no focus ring or open picker lingers in a shot.
async function blur(page: import("@playwright/test").Page) {
  await page.locator(":focus").evaluate((el) => (el as HTMLElement).blur(), undefined, { timeout: 1_000 }).catch(() => {});
}

test("setup steps", async ({ page }) => {
  const { owner } = wtrain();
  const newPassword = "a long sentence of my own";
  await page.goto("./login");
  await page.getByLabel("Username").fill(owner.username);
  await page.getByLabel("Password").fill(owner.password);
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Choose your own password" }),
  ).toBeVisible();
  await expect(page.getByText("Step 1 of 2")).toBeVisible();
  await page.waitForTimeout(300);
  await shoot(page, "setup--step1-password");

  // Confirm differs from the new password: the client-side mismatch.
  await page.getByLabel("Current password").fill(owner.password);
  await page.getByLabel("New password", { exact: true }).fill(newPassword);
  await page.getByLabel("Confirm new password").fill(`${newPassword} too`);
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page.getByText("The new passwords don't match.")).toBeVisible();
  await blur(page);
  await page.waitForTimeout(300);
  await shoot(page, "setup--step1-mismatch");

  // A wrong current password: the server's invalid_credentials on the current field.
  await page.getByLabel("Current password").fill("not the generated one");
  await page.getByLabel("Confirm new password").fill(newPassword);
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page.getByText("That isn't your current password.")).toBeVisible();
  await blur(page);
  await page.waitForTimeout(300);
  await shoot(page, "setup--step1-wrong-current");

  await page.getByLabel("Current password").fill(owner.password);
  await page.getByLabel("New password", { exact: true }).fill(newPassword);
  await page.getByLabel("Confirm new password").fill(newPassword);
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Where and how you train" }),
  ).toBeVisible();
  await expect(page.getByText("Step 2 of 2")).toBeVisible();
  await expect(page.getByLabel("Time zone")).toHaveValue("America/Chicago");
  await blur(page);
  await page.waitForTimeout(300);
  await shoot(page, "setup--step2-profile");

  // The zone combobox open with a search.
  await page.getByLabel("Time zone").click();
  await page.getByLabel("Time zone").fill("Europe/");
  await expect(page.getByRole("option", { name: "Europe/Istanbul" })).toBeVisible();
  await page.waitForTimeout(300);
  await shoot(page, "setup--step2-zone-search", { fullPage: false });

  // A search that matches nothing.
  await page.getByLabel("Time zone").fill("Atlantis");
  await expect(page.getByText("No time zone matches.")).toBeVisible();
  await page.waitForTimeout(300);
  await shoot(page, "setup--step2-no-zone-match", { fullPage: false });
});
