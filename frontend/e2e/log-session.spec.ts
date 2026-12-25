import { expect, type Request, test } from "@playwright/test";
import { checkA11y } from "./support/axe";
import { nextSession, nextTarget, seedHistory } from "./support/seed";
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

  const phone = page.viewportSize()!;
  await page.setViewportSize({ width: 360, height: 740 });
  const options = page
    .getByRole("radiogroup", { name: "Reps left in the tank (optional)" })
    .getByRole("radio");
  expect(
    await options.evaluateAll((all) =>
      all.map((option) => {
        const { top, width, height } = option.getBoundingClientRect();
        const row = top - all[0].getBoundingClientRect().top;
        return { row, target: Math.min(width, height) >= 48 };
      }),
    ),
    "on a small phone all six options are on one row, each large enough to hit",
  ).toEqual(Array.from({ length: 6 }, () => ({ row: 0, target: true })));
  await page.setViewportSize(phone);

  // One tap logs the prefilled set. Safari on an iPhone SE, the page at its top: with the rest
  // showing, the controls reach below the screen (I57-2).
  await page.setViewportSize({ width: 375, height: 547 });
  await page.evaluate(() => scrollTo(0, 0));
  // By position, as a thumb does: click() would scroll the page itself.
  const thumb = (await page
    .getByRole("button", { name: `Log set 1 · ${first} reps` })
    .boundingBox())!;
  await page.mouse.click(thumb.x + thumb.width / 2, thumb.y + 24);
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
  const edges = async (role: "button" | "timer", name: RegExp) => {
    const box = (await page.getByRole(role, { name }).boundingBox())!;
    return { top: box.y, bottom: box.y + box.height };
  };
  const log = await edges("button", /^Log set 2/);
  const resting = await edges("timer", /^Rest after set 1/);
  expect(log.bottom, "the log button is on the screen").toBeLessThanOrEqual(547);
  expect(
    resting.bottom,
    "the rest is in view above the log button, not behind it",
  ).toBeLessThanOrEqual(log.top);
  expect(
    (await edges("button", /^One rep fewer$/)).bottom,
    "the bar that grew by the rest does not cover the next set's reps",
  ).toBeLessThanOrEqual(resting.top);
  await page.evaluate(() => scrollTo(0, 0));
  await sets.getByRole("button", { name: /^Set 1/ }).focus();
  await page.keyboard.press("Tab");
  await expect(
    page.getByRole("button", { name: "One rep fewer" }),
  ).toBeFocused();
  expect(
    (await edges("button", /^One rep fewer$/)).bottom,
    "a control reached by keyboard scrolls clear of the bar and its timer",
  ).toBeLessThanOrEqual((await edges("timer", /^Rest after set 1/)).top);
  await checkA11y(page);
  await page.setViewportSize(phone);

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
    new RegExp(`^Set 1\\s*${first! + 2}$`),
    new RegExp(`^Set 2\\s*${second! - 2}$`),
    ...nextSession.per_set
      .slice(2)
      .map((n, i) => new RegExp(`^Set ${i + 3}\\s*${n}$`)),
  ]);
  expect(patches, "Finish sends one PATCH").toHaveLength(1);
  expect(Object.keys(patches[0]!.postDataJSON())).toEqual(["ended_at"]);
  expect((await patches[0]!.response())!.status()).toBe(200);
  const summary = page.getByRole("region", { name: "Compared with last time" });
  await expect(
    summary.getByRole("listitem"),
    "the summary: 40 reps after 39, and 40 beats the best",
  ).toHaveText([/^Pull-up\s*40\s*reps\s*\+1 vs last time\s*New best$/]);
  await checkA11y(page);
});

// F-020: Bar dip added after Pull-up's plan; one workout, one summary and one History row.
test.describe("several exercises", () => {
  // Its own binary: the journey above already trained Pull-up today. Each row of a set
  // logged with added load also names it, as the fixture's Bar dip carries 5 kg.
  const fresh = serveFreshBinary();

  test("two exercises make one workout", async ({ page, request }) => {
    const owner = await completeSetup(request, fresh().owner);
    await seedHistory(page, owner);
    const entryPuts: Request[] = [];
    const patches: Request[] = [];
    page.on("request", (r) => {
      if (
        r.method() === "PUT" &&
        r.url().includes("/api/v1/workout-exercises/")
      )
        entryPuts.push(r);
      if (r.method() === "PATCH") patches.push(r);
    });
    const dip = nextTarget("bar-dip");
    const sets = page.getByRole("list", { name: "Sets" });
    const logPlan = async (plan: number[]) => {
      for (const [i, reps] of plan.entries()) {
        await page
          .getByRole("button", { name: `Log set ${i + 1} · ${reps} reps` })
          .click();
        await expect(sets.getByRole("listitem").nth(i)).toHaveText(
          new RegExp(`Set ${i + 1}\\s*${reps}\\s*reps.*Saved`),
        );
      }
    };

    await page.goto("./");
    await page
      .getByRole("region", { name: "Next: Pull-up" })
      .getByRole("button", { name: "Start pull-up" })
      .click();
    await expect(
      page.getByRole("heading", { level: 1, name: "Pull-up" }),
    ).toBeVisible();
    const workoutId = /workouts\/([^/?]+)\/log/.exec(page.url())![1];
    await logPlan(nextSession.per_set);
    await expect(
      page.getByRole("button"),
      "the plan is logged: finish, one more set, or the next exercise",
    ).toContainText(["Finish pull-up", "Add another set", "Add exercise"]);

    await page.getByRole("button", { name: "Add exercise" }).click();
    const picker = page.getByRole("dialog", { name: "Choose an exercise" });
    await expect(
      picker.getByRole("button", { name: "Pull-up", exact: true }),
      "Pull-up is in the workout already",
    ).toHaveCount(0);
    await picker.getByRole("button", { name: "Bar dip" }).click();
    await expect(
      page.getByRole("heading", { level: 1, name: "Bar dip" }),
    ).toBeVisible();
    expect(
      entryPuts.map((r) => r.postDataJSON()),
      "Start put Pull-up at 0; Bar dip joins the same workout at 1",
    ).toEqual([
      { workout_id: workoutId, exercise_id: expect.any(String), position: 0 },
      { workout_id: workoutId, exercise_id: expect.any(String), position: 1 },
    ]);
    expect((await entryPuts[1]!.response())!.status()).toBe(201);
    await expect(
      sets.getByRole("listitem"),
      "Bar dip's own plan from its next_target, its load on the set now",
    ).toHaveText(
      dip.per_set.map(
        (n, i) =>
          new RegExp(`^Set ${i + 1}\\s*${n}\\s*reps${i ? "$" : ".*Now$"}`),
      ),
    );
    const choice = page.getByRole("radiogroup", { name: "Exercise" });
    await expect(choice.getByRole("radio")).toHaveText(["Pull-up", "Bar dip"]);
    await expect(choice.getByRole("radio", { name: "Bar dip" })).toBeChecked();
    await checkA11y(page);

    await choice.getByRole("radio", { name: "Pull-up" }).click();
    await expect(
      page.getByRole("heading", { level: 1, name: "Pull-up" }),
    ).toBeVisible();
    await page.reload();
    await expect(
      choice.getByRole("radio", { name: "Pull-up" }),
      "a reload keeps the exercise chosen",
    ).toBeChecked();
    await expect(sets.getByRole("listitem")).toHaveText(
      nextSession.per_set.map(
        (n, i) => new RegExp(`^Set ${i + 1}\\s*${n}\\s*reps\\s*Saved$`),
      ),
    );
    await choice.getByRole("radio", { name: "Bar dip" }).click();
    await logPlan(dip.per_set);
    await checkA11y(page);
    await page.getByRole("button", { name: "Finish workout" }).click();

    await expect(
      page.getByRole("list", { name: "Bar dip sets" }).getByRole("listitem"),
      "the Workout screen holds both exercises",
    ).toHaveCount(dip.per_set.length);
    await expect(
      page.getByRole("list", { name: "Pull-up sets" }).getByRole("listitem"),
    ).toHaveCount(nextSession.per_set.length);
    expect(patches, "Finish workout sends one PATCH").toHaveLength(1);
    expect(Object.keys(patches[0]!.postDataJSON())).toEqual(["ended_at"]);
    // M-10 against the fixture: Pull-up 40 after 39 beats its best; Bar dip 50 after 49 does not (51).
    await expect(
      page
        .getByRole("region", { name: "Compared with last time" })
        .getByRole("listitem"),
    ).toHaveText([
      new RegExp(
        `^Pull-up\\s*${nextSession.total}\\s*reps\\s*\\+1 vs last time\\s*New best$`,
      ),
      new RegExp(`^Bar dip\\s*${dip.total}\\s*reps\\s*\\+1 vs last time$`),
    ]);
    await checkA11y(page);

    await page.goto("./history");
    const today = page
      .getByRole("main")
      .getByRole("listitem")
      .filter({ has: page.getByRole("link", { name: "Sunday, December 13" }) });
    await expect(today, "one row for the day").toHaveCount(1);
    await expect(today).toContainText(`Pull-up · ${nextSession.total} reps`);
    await expect(today).toContainText(`Bar dip · ${dip.total} reps`);
  });
});
