import { expect, type Page, test } from "@playwright/test";
import {
  api,
  captureGeneric,
  failReads,
  history,
  holdReads,
  serveFreshBinary,
  settled,
  shoot,
  signedInWithHistory,
} from "./lib";

const byDate = (day: string) =>
  history.workouts.find((w) => (w.started_at as string).startsWith(day))!;

// The earliest workout: Pull-up's and Pistol squat's first sessions (both "First session").
const first = history.workouts.reduce((a, b) =>
  (a.started_at as string) < (b.started_at as string) ? a : b,
);
// The fixture's hotel session: 22:30Z in Lisbon while the profile is in Istanbul (F-019).
const lisbon = history.workouts.find((w) => w.time_zone !== "Europe/Istanbul")!;
// Dec 9: Pistol squat and Plank (160 s, "2:40").
const plank = byDate("2026-12-09");
// Dec 11: one exercise, no notes, no bodyweight.
const plain = byDate("2026-12-11");

interface SummaryItem {
  is_pr: boolean;
  delta: number | null;
  value: number | null;
}

// The newest reps-only workout whose summary carries a PR (and no first session).
async function prWorkout(page: Page): Promise<string> {
  const newest = [...history.workouts].sort((a, b) =>
    (b.started_at as string).localeCompare(a.started_at as string),
  );
  for (const w of newest) {
    // Keep Plank's workouts for the timed state, so the default reads in reps.
    if (w.id === lisbon.id || w.exercises.some((e) => e.exercise === "plank")) continue;
    const { body } = await api(page, "get", `workouts/${w.id}/summary`);
    const items = (body as { items: SummaryItem[] }).items;
    if (items.some((i) => i.is_pr) && items.every((i) => i.delta !== null))
      return w.id;
  }
  throw new Error("no workout with a PR");
}

async function openWorkout(page: Page, id: string): Promise<void> {
  await page.goto(`./workouts/${id}`);
  await expect(page.getByRole("heading", { level: 1 })).not.toHaveText("Workout");
  await settled(page);
  await expect(page.getByText("Compared with last time")).toBeVisible();
  await expect(page.locator(".skeleton")).toHaveCount(0);
}

test.describe("seeded", () => {
  const wtrain = serveFreshBinary();

  test("workout states", async ({ page, context, request }) => {
    await signedInWithHistory(page, request, wtrain().owner);
    const pr = await prWorkout(page);
    // The fixture records no bodyweight and notes only on the Lisbon session; the default state
    // shows both filled in.
    await api(page, "patch", `workouts/${pr}`, {
      notes: "Felt strong. Grip gave out on the last set.",
      bodyweight_g: 78_500,
    });

    await openWorkout(page, pr);
    await expect(page.getByText("New best").first()).toBeVisible();
    await expect(page.getByText("78.5 kg")).toBeVisible();
    await shoot(page, "workout--default", {
      note: "a fixture workout with a PR; its notes and bodyweight (78.5 kg) were set through PATCH workouts/<id>",
    });

    // Edit: steppers, Add set and the details form.
    await page.getByRole("button", { name: "Edit" }).click();
    await expect(page.getByRole("button", { name: "Add set" }).first()).toBeVisible();
    await expect(page.getByLabel("Start time")).toBeVisible();
    await page.waitForTimeout(300);
    await shoot(page, "workout--editing");
    await page.getByRole("button", { name: "Cancel" }).click();

    // Delete dialog.
    await page.getByRole("button", { name: "Delete workout" }).click();
    const dialog = page.getByRole("dialog", { name: "Delete workout" });
    await expect(dialog).toBeVisible();
    await page.waitForTimeout(400);
    await shoot(page, "workout--delete-dialog", { fullPage: false });
    await dialog.getByRole("button", { name: "Cancel" }).click();

    await openWorkout(page, first.id);
    await expect(page.getByText("First session").first()).toBeVisible();
    await shoot(page, "workout--first-session");

    await openWorkout(page, plank.id);
    await expect(page.getByText(/^2:40, /)).toBeVisible();
    await shoot(page, "workout--timed");

    await openWorkout(page, lisbon.id);
    await expect(page.getByText("10:30 PM · Europe/Lisbon")).toBeVisible();
    await shoot(page, "workout--zone-differs", {
      note: "the fixture's Lisbon session (profile zone Europe/Istanbul)",
    });

    await openWorkout(page, plain.id);
    await expect(page.getByText("No notes")).toBeVisible();
    await expect(page.getByText("Not recorded")).toBeVisible();
    await shoot(page, "workout--no-notes-bodyweight");

    // The summary panel's own loading and error states; the sets show regardless.
    {
      const held = await context.newPage();
      await holdReads(held, (url) => /\/summary(\?|$)/.test(url));
      await held.goto(`./workouts/${pr}`);
      await expect(held.getByRole("list", { name: / sets$/ }).first()).toBeVisible();
      await held.getByText("Loading…").first().waitFor({ state: "attached" });
      await held.waitForTimeout(800);
      await shoot(held, "workout--summary-loading", {
        note: "the summary request never answered",
      });
      await held.close();
    }
    {
      const failed = await context.newPage();
      await failReads(failed, (url) => /\/summary(\?|$)/.test(url));
      await failed.goto(`./workouts/${pr}`);
      await failed
        .getByRole("button", { name: "Try again" })
        .waitFor({ timeout: 40_000 });
      await failed.waitForTimeout(300);
      await shoot(failed, "workout--summary-error", {
        note: "the summary request answered 500",
      });
      await failed.close();
    }

    await captureGeneric(context, "workout", `./workouts/${pr}`, async (p) => {
      await settled(p);
      await expect(p.getByText("Compared with last time")).toBeVisible();
    });
  });
});
