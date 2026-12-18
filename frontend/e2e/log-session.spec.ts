import { expect, type Request, test } from "@playwright/test";
import { checkA11y } from "./support/axe";
import { nextSession, seedHistory } from "./support/seed";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

// 07's journey: set 2 logged 2 under its target and set 1 corrected 2 over, so the session
// still totals next_session's 40, one more than last time and a new best (M-10).
test("logs the suggested session and sees the summary", async ({
  page,
  request,
}) => {
  const owner = await completeSetup(request, wtrain().owner);
  await seedHistory(page, owner);
  const puts: Request[] = [];
  const patches: Request[] = [];
  page.on("request", (r) => {
    if (r.method() === "PUT" && r.url().includes("/api/v1/sets/")) puts.push(r);
    if (r.method() === "PATCH") patches.push(r);
  });

  await page.goto("./");
  await page
    .getByRole("region", { name: "Next: Pull-up" })
    .getByRole("button", { name: "Start pull-up" })
    .click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Pull-up" }),
  ).toBeVisible();
  const sets = page.getByRole("list", { name: "Sets" });
  const [first, second, third] = nextSession.per_set;
  await expect(
    sets.getByRole("listitem"),
    "every planned set with its target from next_session.per_set",
  ).toHaveText(
    nextSession.per_set.map(
      (n, i) =>
        new RegExp(`^Set ${i + 1}\\s*${n}\\s*reps${i ? "$" : "\\s*Now$"}`),
    ),
  );
  await expect(
    page.getByText(`Workout · target ${nextSession.total} reps`),
  ).toBeVisible();
  await expect(
    page.getByRole("spinbutton", { name: /^Set 1 reps/ }),
    "set 1 is prefilled with its target",
  ).toHaveAttribute("aria-valuenow", String(first));
  await expect(
    page.getByText(`Last time ${nextSession.last_value} in total`),
  ).toBeVisible();
  await checkA11y(page);

  // One tap logs the prefilled set.
  await page.getByRole("button", { name: `Log set 1 · ${first} reps` }).click();
  await expect(sets.getByRole("listitem").nth(0)).toHaveText(
    new RegExp(`Set 1\\s*${first}\\s*reps\\s*Saved`),
  );
  await expect(sets.getByRole("listitem").nth(1)).toHaveText(/Set 2.*Now/);
  await expect(
    page.getByRole("spinbutton", { name: /^Set 2 reps/ }),
    "set 2 starts at its target",
  ).toHaveAttribute("aria-valuenow", String(second));
  // The fixture's Pull-up rests default_rest_s = 120; the clock may have ticked once or twice.
  await expect(
    page.getByRole("timer", { name: "Rest after set 1" }),
    "the rest timer starts with the first set",
  ).toContainText(/2:00|1:5\d/);
  await checkA11y(page);

  await page.getByRole("button", { name: "One rep fewer" }).click();
  await page.getByRole("button", { name: "One rep fewer" }).click();
  await page
    .getByRole("button", { name: `Log set 2 · ${second! - 2} reps` })
    .click();
  await expect(sets.getByRole("listitem").nth(1)).toHaveText(
    new RegExp(`Set 2\\s*${second! - 2}\\s*reps\\s*Saved`),
  );
  const rest = page.getByRole("timer", { name: "Rest after set 2" });
  await expect(rest, "set 2 logged early restarts the rest").toContainText(
    /2:00|1:5\d/,
  );
  await rest.getByRole("button", { name: "+30 s" }).click();
  await expect(rest, "+30 s").toContainText(/2:[23]\d/);
  await rest.getByRole("button", { name: "Skip" }).click();
  await expect(page.getByRole("timer"), "Skip closes it").toHaveCount(0);

  await sets.getByRole("button", { name: /^Set 1/ }).click();
  await page.getByRole("button", { name: "One rep more" }).click();
  await page.getByRole("button", { name: "One rep more" }).click();
  await page
    .getByRole("button", { name: `Log set 1 · ${first! + 2} reps` })
    .click();
  await expect(sets.getByRole("listitem").nth(0)).toHaveText(
    new RegExp(`Set 1\\s*${first! + 2}\\s*reps\\s*Saved`),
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
    reps: second! - 2,
    rir: null,
    side: "none",
  });

  await page.reload();
  await expect(sets.getByRole("listitem").nth(0)).toHaveText(
    new RegExp(`Set 1\\s*${first! + 2}\\s*reps\\s*Saved`),
  );
  await expect(sets.getByRole("listitem").nth(1)).toHaveText(
    new RegExp(`Set 2\\s*${second! - 2}\\s*reps\\s*Saved`),
  );
  await expect(
    sets.getByRole("listitem").nth(2),
    "a reload keeps the place",
  ).toHaveText(new RegExp(`Set 3\\s*${third}\\s*reps\\s*Now`));
  await expect(
    page.getByRole("spinbutton", { name: /^Set 3 reps/ }),
    "and starts set 3 at its target: the sets logged today do not move it",
  ).toHaveAttribute("aria-valuenow", String(third));

  // The rest of the plan, each at its target, then Finish.
  for (const [i, reps] of nextSession.per_set.entries()) {
    if (i < 2) continue;
    await page
      .getByRole("button", { name: `Log set ${i + 1} · ${reps} reps` })
      .click();
    await expect(sets.getByRole("listitem").nth(i)).toHaveText(
      new RegExp(`Set ${i + 1}\\s*${reps}\\s*reps\\s*Saved`),
    );
  }
  await expect(
    page.getByRole("button", { name: "Add another set" }),
    "the plan is logged",
  ).toBeVisible();
  await checkA11y(page);
  await page.getByRole("button", { name: "Finish pull-up" }).click();
  await expect(
    page.getByRole("list", { name: "Pull-up sets" }).getByRole("listitem"),
    "the Workout screen opens with the sets just logged",
  ).toHaveText([
    new RegExp(`^Set 1\\s*${first! + 2} reps$`),
    new RegExp(`^Set 2\\s*${second! - 2} reps$`),
    ...nextSession.per_set
      .slice(2)
      .map((n, i) => new RegExp(`^Set ${i + 3}\\s*${n} reps$`)),
  ]);
  expect(patches, "Finish sends one PATCH").toHaveLength(1);
  expect(Object.keys(patches[0]!.postDataJSON())).toEqual(["ended_at"]);
  expect((await patches[0]!.response())!.status()).toBe(200);
  const summary = page.getByRole("region", { name: "Compared with last time" });
  await expect(
    summary.getByRole("listitem"),
    "the summary: 40 reps after 39, and 40 beats the best",
  ).toHaveText([/^Pull-up\s*40 reps, \+1 vs last time\s*New best$/]);
  await checkA11y(page);
});
