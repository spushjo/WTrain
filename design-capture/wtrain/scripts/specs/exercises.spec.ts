import { expect, type Page, test } from "@playwright/test";
import {
  api,
  captureGeneric,
  serveFreshBinary,
  settled,
  shoot,
  signedInEmpty,
  signedInWithHistory,
} from "./lib";

async function openForm(page: Page, path: string, name: string): Promise<void> {
  await page.goto(path);
  await expect(page.getByLabel("Name")).toHaveValue(name);
  await settled(page);
}

test.describe("seeded", () => {
  const wtrain = serveFreshBinary();

  test("exercise list and form", async ({ page, context, request }) => {
    const ids = await signedInWithHistory(page, request, wtrain().owner);
    const list = page.getByRole("list", { name: "Exercises" });

    await page.goto("./exercises");
    await expect(list.getByRole("listitem")).toHaveCount(4);
    await settled(page);
    await shoot(page, "exercises--default");

    await page.goto("./exercises/new");
    await expect(page.getByRole("heading", { level: 1, name: "New exercise" })).toBeVisible();
    await settled(page);
    await shoot(page, "exercise-new--default");

    await page.getByLabel("Name").fill("Pull-up");
    await page.getByRole("button", { name: "Create exercise" }).click();
    await expect(page.getByText("You already have an exercise called Pull-up.")).toBeVisible();
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
    await page.waitForTimeout(300);
    await shoot(page, "exercise-new--name-taken");

    await openForm(page, `./exercises/${ids["pull-up"]}/edit`, "Pull-up");
    await shoot(page, "exercise-edit--has-sets", {
      note: "Pull-up has logged sets, but the app does not disable How is it done? / What do you count? nor show the hint \"Can't change once you have logged sets.\" (no such key in en-US.json)",
    });

    await captureGeneric(context, "exercises", "./exercises", async (p) => {
      await expect(p.getByRole("list", { name: "Exercises" }).getByRole("listitem")).toHaveCount(4);
      await settled(p);
    });
    await captureGeneric(context, "exercise-edit", `./exercises/${ids["pull-up"]}/edit`, async (p) => {
      await expect(p.getByLabel("Name")).toHaveValue("Pull-up");
      await settled(p);
    });

    // Archived: Pistol squat archived, then shown with Show archived ticked, and its form.
    await api(page, "patch", `exercises/${ids["pistol-squat"]}`, { archived: true });
    await page.goto("./exercises");
    await expect(list.getByRole("listitem")).toHaveCount(3);
    await page.getByRole("checkbox", { name: "Show archived" }).check();
    await expect(list.getByRole("listitem").filter({ hasText: "Pistol squat" }).getByText("Archived")).toBeVisible();
    await settled(page);
    await shoot(page, "exercises--show-archived", { note: "Pistol squat archived through PATCH exercises/<id>" });

    await openForm(page, `./exercises/${ids["pistol-squat"]}/edit`, "Pistol squat");
    await expect(page.getByRole("button", { name: "Unarchive" })).toBeVisible();
    await shoot(page, "exercise-edit--archived", { note: "Pistol squat archived through PATCH exercises/<id>" });
  });
});

test.describe("empty", () => {
  const wtrain = serveFreshBinary();

  test("empty catalogue and a fresh exercise", async ({ page, request }) => {
    await signedInEmpty(page, request, wtrain().owner);
    await page.goto("./exercises");
    await expect(page.getByText("No exercises yet.")).toBeVisible();
    await settled(page);
    await shoot(page, "exercises--empty");

    const { body } = await api(page, "post", "exercises", {
      name: "Ring row",
      laterality: "bilateral",
      measure: "reps",
      load_mode: "bodyweight",
      default_sets: 4,
      default_rest_s: 90,
    });
    await openForm(page, `./exercises/${(body as { id: string }).id}/edit`, "Ring row");
    await shoot(page, "exercise-edit--default", { note: "Ring row, created through the API, has no sets" });
  });
});
