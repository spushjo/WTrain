import { expect, test } from "@playwright/test";
import {
  api,
  captureGeneric,
  rewriteJson,
  serveFreshBinary,
  settled,
  shoot,
  signedInEmpty,
  signedInWithHistory,
} from "./lib";

test.describe("seeded", () => {
  const wtrain = serveFreshBinary();

  test("today with history", async ({ page, context, request }) => {
    const ids = await signedInWithHistory(page, request, wtrain().owner);
    await page.goto("./");
    await expect(page.getByRole("heading", { name: "Next: Pull-up" })).toBeVisible();
    await settled(page);
    await shoot(page, "today--default");

    await page.getByRole("button", { name: "Show as table" }).click();
    await expect(page.getByRole("button", { name: "Show as chart" })).toBeVisible();
    await shoot(page, "today--weekly-table");
    await page.getByRole("button", { name: "Show as chart" }).click();

    await page.getByRole("button", { name: "Choose another" }).click();
    await expect(page.getByRole("dialog", { name: "Choose an exercise" })).toBeVisible();
    await page.waitForTimeout(300);
    await shoot(page, "today--picker-open", { fullPage: false });
    await page.keyboard.press("Escape");

    // The hero for a timed exercise: the dashboard's suggestion swapped for Plank.
    const plank = await context.newPage();
    await rewriteJson(plank, "**/api/v1/analytics/dashboard*", (body) => ({
      ...body,
      next_session: {
        ...body.next_session,
        exercise_id: ids.plank,
        name: "Plank",
        days_since_last: 4,
        last_value: 160,
        target_total: 165,
        per_set: [55, 55, 55],
        reason_key: "ns.reason.last_plus_one",
      },
    }));
    await plank.goto("./");
    await expect(plank.getByRole("heading", { name: "Next: Plank" })).toBeVisible();
    await settled(plank);
    await shoot(plank, "today--hero-timed", {
      note: "dashboard answer edited to suggest Plank (target 2:45 in 3 sets); everything else is the fixture",
    });
    await plank.close();

    // No suggestion although exercises exist.
    const pick = await context.newPage();
    await rewriteJson(pick, "**/api/v1/analytics/dashboard*", (body) => ({
      ...body,
      next_session: null,
    }));
    await pick.goto("./");
    await expect(pick.getByRole("heading", { name: "Pick an exercise to start" })).toBeVisible();
    await settled(pick);
    await shoot(pick, "today--pick-exercise", { note: "dashboard answer edited: next_session null" });
    await pick.close();

    // No insight qualifies: What changed is not rendered.
    const quiet = await context.newPage();
    await rewriteJson(quiet, "**/api/v1/analytics/dashboard*", (body) => ({
      ...body,
      insights: [],
    }));
    await quiet.goto("./");
    await expect(quiet.getByRole("heading", { name: "Next: Pull-up" })).toBeVisible();
    await settled(quiet);
    await shoot(quiet, "today--no-insights", { note: "dashboard answer edited: insights []" });
    await quiet.close();

    await captureGeneric(context, "today", "./");

  });
});

test.describe("active workout", () => {
  const wtrain = serveFreshBinary();

  test("resume hero", async ({ page, request }) => {
    await signedInWithHistory(page, request, wtrain().owner);
    // The server counts a workout as active for 12 hours of its own clock, so this runs on real
    // time, as frontend/e2e/log-offline.spec.ts does; the suggestion may move on, so pick by name.
    await page.clock.setSystemTime(new Date());
    await page.goto("./");
    await page.getByRole("button", { name: "Choose another" }).click();
    await page.getByRole("dialog", { name: "Choose an exercise" }).getByRole("button", { name: "Pull-up" }).click();
    await expect(page.getByRole("heading", { level: 1, name: "Pull-up" })).toBeVisible();
    await page.goto("./");
    await expect(page.getByRole("heading", { name: "Workout in progress" })).toBeVisible();
    await settled(page);
    await shoot(page, "today--active-workout", { note: "browser clock on real time (the server ages active workouts by its own clock), so dates follow the capture day" });
  });
});

test.describe("all exercises archived", () => {
  const wtrain = serveFreshBinary();

  test("hero without exercises", async ({ page, request }) => {
    const ids = await signedInWithHistory(page, request, wtrain().owner);
    for (const id of Object.values(ids))
      await api(page, "patch", `exercises/${id}`, { archived: true });
    await page.goto("./");
    await expect(page.getByText("Add an exercise to start logging.")).toBeVisible();
    await settled(page);
    await shoot(page, "today--no-exercises", {
      note: "the fixture's workouts with every exercise archived",
    });
  });
});

test.describe("first run", () => {
  const wtrain = serveFreshBinary();

  test("checklist", async ({ page, request }) => {
    await signedInEmpty(page, request, wtrain().owner);
    await page.goto("./");
    await expect(page.getByRole("heading", { name: "Get started" })).toBeVisible();
    await settled(page);
    await shoot(page, "today--first-run-empty");

    await api(page, "post", "exercises", {
      name: "Pull-up",
      laterality: "bilateral",
      measure: "reps",
      load_mode: "bodyweight",
      default_sets: 5,
      default_rest_s: 120,
    });
    await page.reload();
    await expect(page.getByText("Done")).toBeVisible();
    await settled(page);
    await shoot(page, "today--first-run-has-exercise");
  });
});
