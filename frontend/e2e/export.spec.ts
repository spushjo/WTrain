import { readFileSync } from "node:fs";
import { expect, type Page, test } from "@playwright/test";
import { FullExportSchema } from "../src/shared/api/generated/zod";
import { checkA11y } from "./support/axe";
import { seedHistory } from "./support/seed";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

const counts: {
  exercises: number;
  workouts: number;
  workout_exercises: number;
  set_entries: number;
} = JSON.parse(
  readFileSync(
    new URL("../../tools/reference/expected/reference.json", import.meta.url),
    "utf8",
  ),
).fixture.counts;

async function download(page: Page, name: string) {
  const [file] = await Promise.all([
    page.waitForEvent("download"),
    page.getByRole("link", { name }).click(),
  ]);
  const path = await file.path();
  return { name: file.suggestedFilename(), text: readFileSync(path, "utf8") };
}

// F-026: Settings → Data, then both exports of the seeded history.
test("downloads both exports", async ({ page, request }) => {
  test.setTimeout(90_000);
  const owner = await completeSetup(request, wtrain().owner);
  await seedHistory(page, owner);
  await page.goto("./settings");
  await page.getByRole("link", { name: "Download your data" }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Data" }),
  ).toBeVisible();
  await checkA11y(page);

  const csv = await download(page, "Download all sets (CSV)");
  expect(csv.name, "the CSV is named by today's date").toMatch(
    /^wtrain-sets-\d{8}\.csv$/,
  );
  const lines = csv.text.split("\n").filter((line) => line !== "");
  expect(lines[0], "the header of 02-export.md").toBe(
    "workout_id,started_at_utc,time_zone,local_date,local_time,exercise,exercise_id,position,kind,reps,duration_s,load_kg,side,rir,completed_at_utc,workout_notes",
  );
  expect(
    lines.length - 1,
    "one data line per set (fixture.counts.set_entries)",
  ).toBe(counts.set_entries);

  const json = await download(page, "Download everything (JSON)");
  expect(json.name, "the JSON is named by today's date").toMatch(
    /^wtrain-export-\d{8}\.json$/,
  );
  const parsed = FullExportSchema.safeParse(JSON.parse(json.text));
  expect(parsed.error, "the file validates against FullExport").toBeFalsy();
  const full = parsed.data!;
  const entries = full.workouts.flatMap((w) => w.exercises);
  expect(
    [
      full.exercises.length,
      full.workouts.length,
      entries.length,
      entries.flatMap((e) => e.sets).length,
    ],
    "every exercise, workout, workout exercise and set (fixture.counts)",
  ).toEqual([
    counts.exercises,
    counts.workouts,
    counts.workout_exercises,
    counts.set_entries,
  ]);
});
