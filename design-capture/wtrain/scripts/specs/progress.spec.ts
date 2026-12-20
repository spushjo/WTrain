import { randomUUID } from "node:crypto";
import { expect, type Page, test } from "@playwright/test";
import {
  api,
  captureGeneric,
  holdReads,
  serveFreshBinary,
  settled,
  shoot,
  signedInWithHistory,
} from "./lib";

// Waits for an exercise's progress screen to show the named exercise, settled.
async function openProgress(page: Page, id: string, name: string) {
  await page.goto(`./exercises/${id}`);
  await expect(page.getByRole("heading", { level: 1, name })).toBeVisible();
  await settled(page);
}

// Writes one workout of `reps` work sets of the exercise on the given day (15:30 UTC), as the app
// would: the workout, its exercise entry, then each set.
async function logWorkout(page: Page, exerciseId: string, day: string, reps: number[]) {
  const workoutId = randomUUID();
  const entryId = randomUUID();
  const start = Date.parse(`${day}T15:30:00.000Z`);
  const iso = (ms: number) => new Date(ms).toISOString();
  await api(page, "put", `workouts/${workoutId}`, {
    started_at: iso(start),
    time_zone: "Europe/Istanbul",
    ended_at: iso(start + 20 * 60_000),
    bodyweight_g: null,
    notes: "",
  });
  await api(page, "put", `workout-exercises/${entryId}`, {
    workout_id: workoutId,
    exercise_id: exerciseId,
    position: 0,
    rest_target_s: null,
    notes: "",
  });
  for (const [i, n] of reps.entries())
    await api(page, "put", `sets/${randomUUID()}`, {
      workout_exercise_id: entryId,
      position: i,
      kind: "work",
      reps: n,
      duration_ms: null,
      load_g: null,
      side: "none",
      rir: null,
      completed_at: iso(start + (i + 1) * 150_000),
    });
}

test.describe("exercise progress", () => {
  const wtrain = serveFreshBinary();

  test("progress states", async ({ page, context, request }) => {
    const ids = await signedInWithHistory(page, request, wtrain().owner);

    await openProgress(page, ids["pull-up"], "Pull-up");
    await shoot(page, "exercise--default");

    await page.getByRole("button", { name: "Show as table" }).click();
    await expect(page.getByRole("button", { name: "Show as chart" })).toBeVisible();
    await page.locator(":focus").evaluate((el) => (el as HTMLElement).blur());
    await page.waitForTimeout(300);
    await shoot(page, "exercise--table-view");
    await page.getByRole("button", { name: "Show as chart" }).click();

    // Keyboard focus on a dot draws the chart's own tooltip; a mid-chart new best.
    await page.reload();
    await settled(page);
    const dots = page.locator(".chart__plot").filter({ visible: true }).locator("circle.chart__dot--pr");
    const count = await dots.count();
    await dots.nth(Math.floor(count / 2)).focus();
    await expect(page.locator(".chart__tooltip")).toBeVisible();
    await page.waitForTimeout(300);
    await shoot(page, "exercise--dot-tooltip");

    await openProgress(page, ids.plank, "Plank");
    await shoot(page, "exercise--timed");

    await openProgress(page, ids["pistol-squat"], "Pistol squat");
    await shoot(page, "exercise--unilateral");

    // Only the analytics request is held: the header falls back to "Exercise progress".
    {
      const held = await context.newPage();
      await holdReads(held, (url) => /\/analytics\/exercises\//.test(url));
      await held.goto(`./exercises/${ids["pull-up"]}`);
      await expect(held.getByRole("heading", { level: 1, name: "Exercise progress" })).toBeVisible();
      await held.getByText("Loading…").first().waitFor({ state: "attached" });
      await held.waitForTimeout(800);
      await shoot(held, "exercise--loading-title");
      await held.close();
    }

    await captureGeneric(context, "exercise", `./exercises/${ids["pull-up"]}`);

    // Fewer than 6 sessions: a new exercise with three workouts in late November and December.
    const ringRow = (
      (await api(page, "post", "exercises", {
        name: "Ring row",
        laterality: "bilateral",
        measure: "reps",
        load_mode: "bodyweight",
        default_sets: 3,
        default_rest_s: 90,
      })).body as { id: string }
    ).id;
    await logWorkout(page, ringRow, "2026-11-27", [8, 8, 7]);
    await logWorkout(page, ringRow, "2026-12-03", [9, 8, 8]);
    await logWorkout(page, ringRow, "2026-12-09", [10, 9, 8]);
    await openProgress(page, ringRow, "Ring row");
    await expect(page.getByText("Not enough data")).toBeVisible();
    await shoot(page, "exercise--trend-not-shown", {
      note: "an extra exercise (Ring row) with three workouts added through the API on top of the fixture",
    });

    // Never trained.
    const hollowHold = (
      (await api(page, "post", "exercises", {
        name: "Hollow hold",
        laterality: "bilateral",
        measure: "time",
        load_mode: "bodyweight",
        default_sets: 3,
        default_rest_s: 60,
      })).body as { id: string }
    ).id;
    await openProgress(page, hollowHold, "Hollow hold");
    await expect(page.getByText("No sessions yet")).toBeVisible();
    await shoot(page, "exercise--no-sessions", {
      note: "an extra exercise (Hollow hold) created through the API, never logged",
    });
  });
});
