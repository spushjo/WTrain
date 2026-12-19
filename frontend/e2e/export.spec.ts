import { readFileSync } from "node:fs";
import { DatabaseSync } from "node:sqlite";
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
  return { name: file.suggestedFilename(), path };
}

// F-026 and F-050: Settings → Data, then both exports and a backup of the seeded history.
test("downloads both exports and a backup", async ({ page, request }) => {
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
  const lines = readFileSync(csv.path, "utf8")
    .split("\n")
    .filter((line) => line !== "");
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
  const parsed = FullExportSchema.safeParse(
    JSON.parse(readFileSync(json.path, "utf8")),
  );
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

  const backup = await download(page, "Download a backup (SQLite)");
  expect(backup.name, "the backup is named by the UTC instant").toMatch(
    /^wtrain-backup-\d{8}T\d{6}\.db$/,
  );
  const db = new DatabaseSync(backup.path, { readOnly: true });
  try {
    expect(
      db.prepare("PRAGMA integrity_check").get(),
      "the backup passes SQLite's integrity check",
    ).toEqual({ integrity_check: "ok" });
    expect(
      db.prepare("SELECT COUNT(*) AS n FROM workout").get(),
      "the backup holds every workout (fixture.counts)",
    ).toEqual({ n: counts.workouts });
  } finally {
    db.close();
  }
});
