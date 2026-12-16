import { expect, type Request, test } from "@playwright/test";
import { checkA11y } from "./support/axe";
import { seedHistory } from "./support/seed";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

// 07's journey up to what F-017 builds; F-016 prefills the stepper, F-018 adds the rest timer and
// F-019 the finish and summary.
test("log sets in one tap and correct one", async ({ page, request }) => {
  const owner = await completeSetup(request, wtrain().owner);
  await seedHistory(page, owner);
  const puts: Request[] = [];
  page.on("request", (r) => {
    if (r.method() === "PUT" && r.url().includes("/api/v1/sets/")) puts.push(r);
  });

  await page.goto("./");
  await page
    .getByRole("region", { name: "Pick an exercise to start" })
    .getByRole("button", { name: "Start pull-up" })
    .click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Pull-up" }),
  ).toBeVisible();
  const sets = page.getByRole("list", { name: "Sets" });
  await expect(sets.getByRole("listitem"), "the five planned sets").toHaveCount(
    5,
  );
  await checkA11y(page);

  // Until F-016 prefills it, the owner types the target into the stepper.
  await page.getByRole("spinbutton", { name: "Set 1 reps" }).click();
  await page.keyboard.type("8");
  await page.getByRole("button", { name: "Log set 1 · 8 reps" }).click();
  await expect(sets.getByRole("listitem").nth(0)).toHaveText(
    /Set 1\s*8\s*reps\s*Saved/,
  );
  await expect(sets.getByRole("listitem").nth(1)).toHaveText(/Set 2\s*Now/);
  await expect(
    page.getByRole("spinbutton", { name: "Set 2 reps" }),
  ).toHaveAttribute("aria-valuenow", "8");
  await checkA11y(page);

  await page.getByRole("button", { name: "One rep fewer" }).click();
  await page.getByRole("button", { name: "One rep fewer" }).click();
  await page.getByRole("button", { name: "Log set 2 · 6 reps" }).click();
  await expect(sets.getByRole("listitem").nth(1)).toHaveText(
    /Set 2\s*6\s*reps\s*Saved/,
  );

  await sets.getByRole("button", { name: /^Set 1/ }).click();
  await page.getByRole("button", { name: "One rep more" }).click();
  await page.getByRole("button", { name: "Log set 1 · 9 reps" }).click();
  await expect(sets.getByRole("listitem").nth(0)).toHaveText(
    /Set 1\s*9\s*reps\s*Saved/,
  );

  expect(puts, "three PUTs, one per tap of the primary button").toHaveLength(3);
  const responses = await Promise.all(puts.map((r) => r.response()));
  expect(
    responses.map((r) => r!.status()),
    "two new sets, then the correction of the first under its id",
  ).toEqual([201, 201, 200]);
  expect(puts[2]!.url()).toBe(puts[0]!.url());
  expect(puts[1]!.postDataJSON()).toMatchObject({
    position: 1,
    reps: 6,
    rir: null,
    side: "none",
  });

  await page.reload();
  await expect(sets.getByRole("listitem").nth(0)).toHaveText(
    /Set 1\s*9\s*reps\s*Saved/,
  );
  await expect(sets.getByRole("listitem").nth(1)).toHaveText(
    /Set 2\s*6\s*reps\s*Saved/,
  );
  await expect(
    sets.getByRole("listitem").nth(2),
    "a reload keeps the place",
  ).toHaveText(/Set 3\s*Now/);
  await expect(
    page.getByRole("spinbutton", { name: "Set 3 reps" }),
    "and starts set 3 at the value of set 2",
  ).toHaveAttribute("aria-valuenow", "6");
});
