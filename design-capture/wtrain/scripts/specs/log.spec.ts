import { type BrowserContext, expect, type Page, test } from "@playwright/test";
import {
  api,
  failReads,
  holdReads,
  nextSession,
  serveFreshBinary,
  settled,
  shoot as shootRaw,
  type ShootOptions,
  signedInWithHistory,
} from "./lib";

// shoot, with the mouse parked off any control so no button shows its hover state.
async function shoot(page: Page, id: string, options?: ShootOptions): Promise<void> {
  await page.mouse.move(0, 0);
  await shootRaw(page, id, options);
}

// Starts a workout from Today's picker and waits for the Log screen of that exercise.
async function start(page: Page, name: string): Promise<string> {
  await page.goto("./");
  await page.getByRole("button", { name: "Choose another" }).click();
  await page
    .getByRole("dialog", { name: "Choose an exercise" })
    .getByRole("button", { name, exact: true })
    .click();
  await expect(page.getByRole("heading", { level: 1, name })).toBeVisible();
  await logSettled(page);
  return /workouts\/([^/?]+)\/log/.exec(page.url())![1]!;
}

// The Log screen is ready once its primary action (a Log set button or Finish) shows.
async function logSettled(page: Page): Promise<void> {
  await settled(page);
  await page
    .getByRole("button", { name: /^(Log set \d+|Finish )/ })
    .first()
    .waitFor();
  await page.waitForTimeout(300);
}

// Logs the current set at its prefilled value.
async function logNext(page: Page): Promise<void> {
  await page.getByRole("button", { name: /^Log set \d+ · / }).click();
}

// The workout read: the one every other Log read waits on (entry decides exercise and prefill).
const isWorkoutRead = (url: string) => /\/api\/v1\/workouts\/[^/?]+(\?|$)/.test(url);

// lib's captureGeneric, except that error and offline-uncached keep the workout read answered:
// when the workout read itself fails, the exercise and prefill queries stay disabled (pending), so
// the Log screen shows its skeleton for ever and never reaches the error or offline state.
async function captureLogGeneric(context: BrowserContext, path: string): Promise<void> {
  {
    const page = await context.newPage();
    await holdReads(page);
    await page.goto(path);
    await page.getByText("Loading…").first().waitFor({ state: "attached" });
    await page.waitForTimeout(800);
    await shoot(page, "log--loading");
    await page.close();
  }
  {
    const page = await context.newPage();
    await failReads(page, (url) => !isWorkoutRead(url));
    await page.goto(path);
    await page.getByRole("button", { name: "Try again" }).first().waitFor({ timeout: 40_000 });
    await page.waitForTimeout(300);
    await shoot(page, "log--error", {
      note: "every read but the workout answered 500: when the workout read fails too, the screen keeps its skeleton for ever (the exercise and prefill queries never enable)",
    });
    await page.close();
  }
  {
    const page = await context.newPage();
    await page.goto(path);
    await logSettled(page);
    await context.setOffline(true);
    await page.getByText(/^Offline — /).first().waitFor();
    await page.waitForTimeout(300);
    await shoot(page, "log--offline-cached");
    await context.setOffline(false);
    await page.close();
  }
  {
    const page = await context.newPage();
    const res = await page.request.get(`api/v1/workouts/${/workouts\/([^/]+)\/log/.exec(path)![1]}`);
    const workout = await res.text();
    await page.addInitScript(() => {
      Object.defineProperty(Navigator.prototype, "onLine", { get: () => false, configurable: true });
    });
    await page.route("**/api/v1/**", (route) =>
      isWorkoutRead(route.request().url()) && route.request().method() === "GET"
        ? route.fulfill({ status: 200, contentType: "application/json", body: workout })
        : route.abort("internetdisconnected"),
    );
    await page.goto(path);
    await page
      .getByText("You're offline and this hasn't been loaded before.")
      .first()
      .waitFor({ timeout: 20_000 });
    await page.waitForTimeout(300);
    await shoot(page, "log--offline-uncached", {
      note: "browser offline with every API call failing but the workout read, which the capture answers from the server: with no workout the screen keeps its skeleton for ever",
    });
    await page.close();
  }
}

const errorEnvelope = (status: number, code: string, key: string, message: string) => ({
  status,
  contentType: "application/json",
  body: JSON.stringify({
    error: { code, message_key: key, message, fields: [], request_id: "capture" },
  }),
});

test.describe("pull-up journey", () => {
  const wtrain = serveFreshBinary();

  test("log a session", async ({ page, context, request }) => {
    await signedInWithHistory(page, request, wtrain().owner);
    await page.goto("./");
    await page
      .getByRole("region", { name: "Next: Pull-up" })
      .getByRole("button", { name: "Start pull-up" })
      .click();
    await expect(page.getByRole("heading", { level: 1, name: "Pull-up" })).toBeVisible();
    await logSettled(page);
    const path = `./workouts/${/workouts\/([^/?]+)\/log/.exec(page.url())![1]}/log`;
    const sets = page.getByRole("list", { name: "Sets" });
    await shoot(page, "log--first-set");

    // Before the prefill answers: no target, the eyebrow reads Workout.
    {
      const held = await context.newPage();
      await held.route("**/api/v1/exercises/*/prefill*", () => {});
      await held.goto(path);
      await expect(held.getByRole("heading", { level: 1, name: "Pull-up" })).toBeVisible();
      await expect(held.getByText("Workout", { exact: true }).first()).toBeVisible();
      await held.waitForTimeout(800);
      await shoot(held, "log--before-prefill", {
        note: "the prefill request is never answered, so the screen keeps its skeleton below the header",
      });
      await held.close();
    }

    // The generic states before any set is logged.
    await captureLogGeneric(context, path);

    await logNext(page);
    await expect(sets.getByRole("listitem").nth(0)).toHaveText(/Saved/);
    await logNext(page);
    await expect(sets.getByRole("listitem").nth(1)).toHaveText(/Saved/);
    await expect(page.getByRole("timer", { name: "Rest after set 2" })).toBeVisible();
    await page.clock.runFor(14_000);
    await page.waitForTimeout(300);
    await shoot(page, "log--resting", { note: "browser clock advanced 14 s into the 2:00 rest" });

    await page.clock.fastForward(130_000);
    await expect(page.getByRole("timer", { name: "Rest after set 2" })).toContainText("Rest over");
    await page.waitForTimeout(300);
    await shoot(page, "log--rest-over", { note: "browser clock fast-forwarded past the 2:00 rest" });
    await page.getByRole("timer").getByRole("button", { name: "Skip" }).click();

    // Correcting set 1: tapped, its value back in the stepper, one rep more.
    await sets.getByRole("button", { name: /^Set 1/ }).click();
    await page.getByRole("button", { name: "One rep more" }).click();
    await expect(page.getByRole("button", { name: `Log set 1 · ${nextSession.per_set[0]! + 1} reps` })).toBeVisible();
    await page.waitForTimeout(300);
    await shoot(page, "log--correcting-set");
    await logNext(page);
    await expect(sets.getByRole("listitem").nth(0)).toHaveText(
      new RegExp(`Set 1\\s*${nextSession.per_set[0]! + 1}\\s*reps\\s*Saved`),
    );

    for (let i = 2; i < nextSession.per_set.length; i++) {
      await logNext(page);
      await expect(sets.getByRole("listitem").nth(i)).toHaveText(/Saved/);
    }
    await expect(page.getByRole("button", { name: "Add another set" })).toBeVisible();
    const timer = page.getByRole("timer");
    if (await timer.count()) await timer.getByRole("button", { name: "Skip" }).click();
    await page.waitForTimeout(300);
    await shoot(page, "log--last-set-done");

    await page.getByRole("button", { name: "Add exercise" }).click();
    const picker = page.getByRole("dialog", { name: "Choose an exercise" });
    await expect(picker).toBeVisible();
    await page.waitForTimeout(400);
    await shoot(page, "log--add-exercise-picker", { fullPage: false });

    await picker.getByRole("button", { name: "Bar dip" }).click();
    await expect(page.getByRole("heading", { level: 1, name: "Bar dip" })).toBeVisible();
    await expect(page.getByRole("radiogroup", { name: "Exercise" })).toBeVisible();
    await logSettled(page);
    await shoot(page, "log--multi-exercise");
  });
});

test.describe("timed", () => {
  const wtrain = serveFreshBinary();
  test("plank", async ({ page, request }) => {
    await signedInWithHistory(page, request, wtrain().owner);
    await start(page, "Plank");
    await expect(page.getByText("Workout · target 2:45")).toBeVisible();
    await shoot(page, "log--timed");
  });
});

test.describe("unilateral", () => {
  const wtrain = serveFreshBinary();
  test("pistol squat", async ({ page, request }) => {
    await signedInWithHistory(page, request, wtrain().owner);
    await start(page, "Pistol squat");
    await expect(page.getByRole("radio", { name: "Each side" })).toBeChecked();
    await shoot(page, "log--unilateral");
  });
});

test.describe("external load", () => {
  const wtrain = serveFreshBinary();
  test("barbell exercise", async ({ page, request }) => {
    await signedInWithHistory(page, request, wtrain().owner);
    await api(page, "post", "exercises", {
      name: "Back squat",
      laterality: "bilateral",
      measure: "reps",
      load_mode: "external",
      default_sets: 5,
      default_rest_s: 180,
    });
    await start(page, "Back squat");
    await expect(page.getByRole("spinbutton", { name: /^Load/ })).toBeVisible();
    for (let i = 0; i < 24; i++) {
      const before = await page.getByRole("spinbutton", { name: /^Load/ }).innerText();
      await page.getByRole("button", { name: "More load" }).click();
      await expect(page.getByRole("spinbutton", { name: /^Load/ })).not.toHaveText(before);
      if (/^60(\.0)?\s*kg$/.test(await page.getByRole("spinbutton", { name: /^Load/ }).innerText())) break;
    }
    await page.waitForTimeout(300);
    await shoot(page, "log--external-load", {
      note: "a Back squat exercise (load_mode external, no history) created through the API; load stepped up to 60 kg",
    });
  });
});

test.describe("sync banners", () => {
  const wtrain = serveFreshBinary();

  test("offline, syncing, failed", async ({ page, context, request }) => {
    await signedInWithHistory(page, request, wtrain().owner);
    await start(page, "Pull-up");
    const sets = page.getByRole("list", { name: "Sets" });
    const banner = page.getByRole("main");

    await context.setOffline(true);
    await logNext(page);
    await logNext(page);
    await expect(sets.getByRole("listitem").nth(1)).toHaveText(/Waiting to sync/);
    await expect(banner.getByText("Offline — 2 sets waiting to sync. Keep logging; nothing is lost.")).toBeVisible();
    await page.getByRole("timer").getByRole("button", { name: "Skip" }).click();
    await page.waitForTimeout(300);
    await shoot(page, "log--banner-offline");

    // Back online: the first replayed PUT is held, then refused with a 422.
    let release = () => {};
    const released = new Promise<void>((resolve) => (release = resolve));
    let attempts = 0;
    await page.route("**/api/v1/sets/*", async (route) => {
      if (route.request().method() !== "PUT" || ++attempts > 1) return route.fallback();
      await released;
      await route.fulfill(
        errorEnvelope(422, "validation_failed", "api.error.validation_failed", "The set is not valid."),
      );
    });
    await context.setOffline(false);
    await expect(banner.getByText("Syncing 2 sets…")).toBeVisible();
    await page.waitForTimeout(300);
    await shoot(page, "log--banner-syncing", { note: "the replayed PUT of set 1 is held unanswered" });

    release();
    await expect(banner.getByText("1 set couldn't be saved.")).toBeVisible();
    await expect(sets.getByRole("listitem").nth(0)).toHaveText(/Not saved/);
    await expect(sets.getByRole("listitem").nth(1)).toHaveText(/Saved/);
    await page.waitForTimeout(300);
    await shoot(page, "log--banner-failed", {
      note: "the replayed PUT of set 1 answered 422 validation_failed by the capture; set 2 synced",
    });
  });
});

test.describe("signed-out banner", () => {
  const wtrain = serveFreshBinary();

  test("signed out while sets wait", async ({ page, context, request }) => {
    await signedInWithHistory(page, request, wtrain().owner);
    await start(page, "Pull-up");
    const sets = page.getByRole("list", { name: "Sets" });
    const banner = page.getByRole("main");

    await context.setOffline(true);
    await logNext(page);
    await logNext(page);
    await expect(sets.getByRole("listitem").nth(1)).toHaveText(/Waiting to sync/);
    await page.getByRole("timer").getByRole("button", { name: "Skip" }).click();

    const unauthorized = errorEnvelope(401, "unauthorized", "api.error.unauthorized", "Log in to continue.");
    await page.route("**/api/v1/sets/*", (route) =>
      route.request().method() === "PUT" ? route.fulfill(unauthorized) : route.fallback(),
    );
    await page.route("**/api/v1/auth/me", (route) => route.fulfill(unauthorized));
    await context.setOffline(false);
    await expect(banner.getByText("Signed out — log in again to sync 2 sets. Nothing is lost.")).toBeVisible();
    await page.waitForTimeout(300);
    await shoot(page, "log--banner-signed-out", {
      note: "after going back online the replayed PUT and GET auth/me are answered 401 by the capture",
    });
  });
});
