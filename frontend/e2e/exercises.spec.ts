import { expect, type Page, test } from "@playwright/test";
import { checkA11y } from "./support/axe";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

async function create(page: Page, name: string, laterality?: string) {
  await page.getByLabel("Name").fill(name);
  if (laterality) await page.getByRole("radio", { name: laterality }).click();
  await page.getByRole("button", { name: "Create exercise" }).click();
}

// One set of the exercise, written as the Log screen does.
async function logSet(page: Page, exercise: string) {
  const me = await (await page.request.get("api/v1/auth/me")).json();
  const [workout, entry, set] = [1, 2, 3].map(
    (n) => `019a0f3f-0000-7000-8000-00000000000${n}`,
  );
  const at = new Date().toISOString();
  const writes = {
    [`workouts/${workout}`]: { started_at: at, time_zone: "UTC" },
    [`workout-exercises/${entry}`]: {
      workout_id: workout,
      exercise_id: exercise,
      position: 0,
    },
    [`sets/${set}`]: {
      workout_exercise_id: entry,
      position: 0,
      kind: "work",
      reps: 8,
      side: "none",
      completed_at: at,
    },
  };
  for (const [path, data] of Object.entries(writes)) {
    const answer = await page.request.put(`api/v1/${path}`, {
      headers: { "X-CSRF-Token": me.csrf_token },
      data,
    });
    expect(answer.status(), `${path}: ${await answer.text()}`).toBe(201);
  }
}

test("create, rename and archive exercises", async ({ page, request }) => {
  const owner = await completeSetup(request, wtrain().owner);
  await page.goto("./login");
  await page.getByLabel("Username").fill(owner.username);
  await page.getByLabel("Password").fill(owner.password);
  await page.getByRole("button", { name: "Log in" }).click();
  await page.getByRole("link", { name: "Exercises" }).click();

  const empty = page.getByText("No exercises yet.");
  await expect(empty, "the empty catalogue says so").toBeVisible();
  await checkA11y(page);
  await empty.locator("..").getByRole("link", { name: "New exercise" }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: "New exercise" }),
  ).toBeVisible();
  await checkA11y(page);
  await create(page, "Pull-up");

  const list = page.getByRole("list", { name: "Exercises" });
  await expect(list.getByRole("listitem")).toHaveCount(1);
  await expect(list.getByText("Both sides together · reps")).toBeVisible();

  await page.getByRole("link", { name: "New exercise" }).click();
  await create(page, "Bar dip", "One side at a time");
  await expect(list.getByRole("listitem")).toHaveCount(2);

  await page.getByRole("link", { name: "New exercise" }).click();
  await create(page, "  pull-UP ");
  await expect(
    page.getByLabel("Name"),
    "the same name in another case and spacing is taken (I-04)",
  ).toHaveAccessibleDescription("You already have an exercise called pull-UP.");
  await checkA11y(page);
  await page.getByRole("link", { name: "Cancel" }).click();

  await list.getByRole("link", { name: "Edit Bar dip" }).click();
  await expect(page.getByLabel("Name")).toHaveValue("Bar dip");
  await page.getByLabel("Name").fill("Ring dip");
  await page.getByRole("button", { name: "15 seconds less" }).click();
  await page.getByRole("button", { name: "15 seconds less" }).click();
  await expect(
    page.getByRole("spinbutton", { name: "Rest between sets" }),
  ).toHaveText(/1:30/);
  await page.getByRole("button", { name: "Save" }).click();
  await expect(list.getByText("Ring dip")).toBeVisible();
  await list.getByRole("link", { name: "Edit Ring dip" }).click();
  await expect(
    page.getByRole("spinbutton", { name: "Rest between sets" }),
    "the new rest was stored",
  ).toHaveAttribute("aria-valuenow", "90");

  await page.getByRole("button", { name: "Archive" }).click();
  await expect(list.getByRole("listitem")).toHaveCount(1);
  await expect(list.getByText("Ring dip"), "archived is hidden").toHaveCount(0);
  await page.getByRole("checkbox", { name: "Show archived" }).check();
  const ringDip = list.getByRole("listitem").filter({ hasText: "Ring dip" });
  await expect(ringDip.getByText("Archived")).toBeVisible();
  await checkA11y(page);

  // I56-5: a logged set fixes what the exercise counts, and the form says so before Save does.
  await list.getByRole("link", { name: "Edit Pull-up" }).click();
  const counts = page.getByRole("radiogroup", { name: "What do you count?" });
  await expect(counts.getByRole("radio", { name: "Time" })).toBeEnabled();
  await logSet(page, /exercises\/([^/]+)\/edit/.exec(page.url())![1]!);
  await page.reload();
  for (const name of ["How is it done?", "What do you count?"]) {
    const group = page.getByRole("radiogroup", { name });
    await expect(group).toHaveAccessibleDescription(
      "Can't change once you have logged sets.",
    );
    for (const option of await group.getByRole("radio").all())
      await expect(option, `${name} is locked`).toBeDisabled();
  }
  await expect(counts.getByRole("radio", { name: "Reps" })).toBeChecked();
  await checkA11y(page);
  await page.getByRole("radio", { name: "External weight" }).click();
  await page.getByRole("button", { name: "Save" }).click();
  await expect(list, "the rest of the form still saves").toBeVisible();
});
