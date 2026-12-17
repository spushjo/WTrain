import { expect, type Request, test } from "@playwright/test";
import { checkA11y } from "./support/axe";
import { history, seedHistory } from "./support/seed";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

// The fixture's hotel session: 22:30Z in Lisbon, while the profile is in Istanbul (F-019).
const lisbon = history.workouts.find(
  (w) => w.started_at === "2026-10-30T22:30:00.000Z",
)!;
const pullUp = lisbon.exercises[0]!;

test("view a workout in its own zone, edit it, add a set and delete it", async ({
  page,
  request,
}) => {
  const owner = await completeSetup(request, wtrain().owner);
  await seedHistory(page, owner);
  const writes: Request[] = [];
  page.on("request", (r) => {
    if (["PUT", "PATCH", "DELETE"].includes(r.method())) writes.push(r);
  });

  await page.goto(`./workouts/${lisbon.id}`);
  await expect(
    page.getByRole("heading", { level: 1, name: "Friday, October 30" }),
  ).toBeVisible();
  await expect(page.getByText("10:30 PM · Europe/Lisbon")).toBeVisible();
  const sets = page.getByRole("list", { name: "Pull-up sets" });
  await expect(sets.getByRole("listitem")).toHaveText(
    pullUp.sets.map((s, i) => new RegExp(`^Set ${i + 1}\\s*${s.reps} reps$`)),
  );
  await checkA11y(page);

  await page.getByRole("button", { name: "Edit" }).click();
  await expect(page.getByLabel("Start time")).toHaveValue("2026-10-30T22:30");
  await page.getByRole("textbox", { name: "Notes" }).fill("Felt strong");
  await page.getByRole("textbox", { name: "Bodyweight (kg)" }).fill("78.5");
  await page
    .getByRole("region", { name: "Pull-up" })
    .getByRole("button", { name: "Add set" })
    .click();
  await checkA11y(page);
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("78.5 kg")).toBeVisible();

  expect(writes.map((r) => r.method())).toEqual(["PUT", "PATCH"]);
  const [added, patched] = await Promise.all(writes.map((r) => r.response()));
  expect(added!.status(), "the added set is new").toBe(201);
  expect(writes[0]!.postDataJSON()).toMatchObject({
    workout_exercise_id: pullUp.id,
    position: pullUp.sets.length,
    reps: pullUp.sets.at(-1)!.reps,
    completed_at: null,
  });
  expect(patched!.status()).toBe(200);
  expect(writes[1]!.postDataJSON()).toEqual({
    notes: "Felt strong",
    bodyweight_g: 78_500,
  });

  await page.reload();
  await expect(
    page.getByText("Felt strong"),
    "stored, not just shown",
  ).toBeVisible();
  await expect(page.getByText("78.5 kg")).toBeVisible();
  await expect(
    sets.getByRole("listitem"),
    "the added set in position order",
  ).toHaveCount(pullUp.sets.length + 1);
  await expect(sets.getByRole("listitem").last()).toHaveText(
    new RegExp(`^Set ${pullUp.sets.length + 1}`),
  );

  await page.getByRole("button", { name: "Delete workout" }).click();
  const dialog = page.getByRole("dialog", { name: "Delete workout" });
  await expect(dialog).toContainText(
    "Delete this workout? Its sets are deleted too. This can't be undone.",
  );
  await checkA11y(page);
  await dialog.getByRole("button", { name: "Delete workout" }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Today" }),
  ).toBeVisible();
  const gone = await page.request.get(`api/v1/workouts/${lisbon.id}`);
  expect(gone.status(), "the deleted workout is not found").toBe(404);
});
