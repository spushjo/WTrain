import { expect, test } from "@playwright/test";
import { checkA11y } from "./support/axe";
import { serveFreshBinary } from "./support/server";

const wtrain = serveFreshBinary();
// The browser's zone is what step 2 preselects.
test.use({ timezoneId: "America/Chicago" });

test("first run ends on the Get started checklist", async ({
  page,
  request,
}) => {
  const { owner } = wtrain();
  const newPassword = "a long sentence of my own";
  await page.goto("./login");
  await page.getByLabel("Username").fill(owner.username);
  await page.getByLabel("Password").fill(owner.password);
  await page.getByRole("button", { name: "Log in" }).click();

  await expect(page, "a generated password must lead to setup").toHaveURL(
    new URL("./setup", wtrain().url).href,
  );
  await expect(
    page.getByRole("heading", { level: 1, name: "Choose your own password" }),
  ).toBeVisible();
  await expect(page.getByText("Step 1 of 2")).toBeVisible();
  await checkA11y(page);

  await page.goto("./settings");
  await expect(
    page,
    "every route but login and setup must lead to setup",
  ).toHaveURL(new URL("./setup", wtrain().url).href);

  await page.getByLabel("Current password").fill(owner.password);
  await page.getByLabel("New password", { exact: true }).fill("eleven char");
  await page.getByLabel("Confirm new password").fill("eleven char");
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(
    page.getByLabel("New password", { exact: true }),
  ).toHaveAccessibleDescription(/Use at least 12 characters\.$/);
  await checkA11y(page);

  await page.getByLabel("New password", { exact: true }).fill(newPassword);
  await page.getByLabel("Confirm new password").fill(newPassword);
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Where and how you train" }),
  ).toBeVisible();
  await expect(page.getByText("Step 2 of 2")).toBeVisible();
  await expect(
    page.getByLabel("Time zone"),
    "the zone must be preselected from the browser",
  ).toHaveValue("America/Chicago");
  await checkA11y(page);

  await page.getByLabel("Time zone").fill("Istanbul");
  await page.getByRole("option", { name: "Europe/Istanbul" }).click();
  await page.getByRole("radio", { name: "Metric (kg)" }).click();
  await page.getByRole("button", { name: "Start using WTrain" }).click();
  await expect(page, "finishing setup must open Today").toHaveURL(wtrain().url);
  await expect(
    page.getByRole("heading", { level: 1, name: "Today" }),
  ).toBeVisible();
  await expect(
    page.getByRole("region", { name: "Get started" }),
    "without workouts, Today opens on the checklist",
  ).toBeVisible();

  const profile = await (await page.request.get("api/v1/profile")).json();
  expect(profile, "the stored profile").toMatchObject({
    time_zone: "Europe/Istanbul",
    unit_system: "metric",
  });
  expect(profile.setup_completed_at, "setup_completed_at").toMatch(
    /^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z$/,
  );
  const oldLogin = await request.post("api/v1/auth/login", { data: owner });
  expect(oldLogin.status(), "the generated password must stop working").toBe(
    401,
  );

  await page.goto("./settings");
  await expect(
    page.getByRole("heading", { level: 1, name: "Settings" }),
  ).toBeVisible();
  await page.getByRole("radio", { name: "Imperial (lb)" }).click();
  await expect(page.getByRole("status")).toHaveText("Saved.");
  await checkA11y(page);
  const settings = await (await page.request.get("api/v1/profile")).json();
  expect(settings.unit_system, "units after Settings").toBe("imperial");

  // Back on Today the checklist still waits for the first exercise and workout.
  await page.getByRole("link", { name: "Today" }).click();
  const checklist = page.getByRole("region", { name: "Get started" });
  const add = checklist.getByRole("link", { name: "Add an exercise" });
  await expect(add).toHaveAccessibleDescription("To do");
  await expect(
    checklist.getByRole("button", { name: "Log your first workout" }),
    "nothing to log until an exercise exists",
  ).toBeDisabled();
  await expect(
    page.getByRole("region", { name: "Workouts per week" }),
    "the checklist replaces the analytics panels",
  ).toHaveCount(0);
  await checkA11y(page);
  await add.click();
  await expect(page).toHaveURL(new URL("./exercises/new", wtrain().url).href);
});
