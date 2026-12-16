import { expect, test } from "@playwright/test";
import { history, seedHistory } from "./support/seed";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

test("seeds the history fixture through the API", async ({ page, request }) => {
  const owner = await completeSetup(request, wtrain().owner);
  await seedHistory(page, owner);

  const lastPullUp = history.workouts.findLast((w) =>
    w.exercises.some((e) => e.exercise === "pull-up"),
  )!;
  const fixtureSets = lastPullUp.exercises.find(
    (e) => e.exercise === "pull-up",
  )!.sets;
  const res = await page.request.get(`api/v1/workouts/${lastPullUp.id}`);
  expect(res.status(), "the fixture's last pull-up workout is stored").toBe(
    200,
  );
  const stored = (await res.json()).exercises.find(
    (e: { exercise_name: string }) => e.exercise_name === "Pull-up",
  );
  expect(
    stored.sets.map((s: { id: string; reps: number }) => [s.id, s.reps]),
    "its five sets, as the fixture holds them",
  ).toEqual(fixtureSets.map((s) => [s.id, s.reps]));
  expect(stored.sets).toHaveLength(5);
});
