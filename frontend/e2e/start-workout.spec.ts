import { expect, type Request, test } from "@playwright/test";
import { checkA11y } from "./support/axe";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

const uuid =
  "[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}";

test("start a workout from Today, reload it, and resume it", async ({
  page,
  request,
}) => {
  const owner = await completeSetup(request, wtrain().owner);
  const login = await page.request.post("api/v1/auth/login", { data: owner });
  expect(login.status(), "log in").toBe(200);
  const headers = { "X-CSRF-Token": (await login.json()).csrf_token };
  for (const name of ["Pull-up", "Bar dip"]) {
    const created = await page.request.post("api/v1/exercises", {
      headers,
      data: {
        name,
        laterality: "bilateral",
        measure: "reps",
        load_mode: "bodyweight",
      },
    });
    expect(created.status(), `create ${name}`).toBe(201);
  }

  // Exercises but no workout yet: Today's checklist starts the first one (F-042).
  await page.goto("./");
  const checklist = page.getByRole("region", { name: "Get started" });
  await expect(checklist).toBeVisible();
  await checkA11y(page);

  const logFirst = checklist.getByRole("button", {
    name: "Log your first workout",
  });
  await logFirst.click();
  const picker = page.getByRole("dialog", { name: "Choose an exercise" });
  await expect(picker.getByRole("button", { name: "Pull-up" })).toBeVisible();
  await checkA11y(page);
  await page.keyboard.press("Escape");
  await expect(picker, "Escape closes the picker").toBeHidden();
  await expect(logFirst, "focus returns to what opened it").toBeFocused();

  const puts: Request[] = [];
  page.on("request", (r) => {
    if (r.method() === "PUT") puts.push(r);
  });
  await logFirst.click();
  await picker.getByRole("button", { name: "Bar dip" }).click();
  await expect(page).toHaveURL(new RegExp(`/workouts/${uuid}/log$`));
  await expect(
    page.getByRole("heading", { level: 1, name: "Bar dip" }),
    "the Log screen opens on the started exercise",
  ).toBeVisible();
  await checkA11y(page);

  const workoutId = page.url().match(new RegExp(uuid))![0];
  expect(
    puts.map((r) => new URL(r.url()).pathname.replace(/^.*\/api\/v1\//, "")),
    "the workout is put before its first exercise, both under client ids",
  ).toEqual([
    `workouts/${workoutId}`,
    expect.stringMatching(new RegExp(`^workout-exercises/${uuid}$`)),
  ]);
  expect(puts[0]!.postDataJSON()).toEqual({
    started_at: expect.stringMatching(/Z$/),
    time_zone: "UTC",
  });
  for (const put of puts) {
    const replay = await page.request.put(put.url(), {
      headers,
      data: put.postDataJSON(),
    });
    expect(
      replay.status(),
      `replaying ${put.url()} changes nothing (I-11)`,
    ).toBe(200);
  }

  await page.reload();
  await expect(
    page.getByRole("heading", { level: 1, name: "Bar dip" }),
    "a reload keeps the workout",
  ).toBeVisible();

  await page.goto("./");
  const active = page.getByRole("region", { name: "Workout in progress" });
  await expect(
    active.getByText(/^Started \d{1,2}:\d\d [AP]M · Bar dip$/),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: /^Start / }),
    "no second workout is offered over the active one",
  ).toHaveCount(0);
  await checkA11y(page);
  await active.getByRole("link", { name: "Resume" }).click();
  await expect(page).toHaveURL(new RegExp(`/workouts/${workoutId}/log$`));
  await expect(
    page.getByRole("heading", { level: 1, name: "Bar dip" }),
  ).toBeVisible();

  // In again from further down: the Log screen is cached, so it has its full height at once.
  await page.setViewportSize({ width: 390, height: 300 });
  await page.goBack();
  await active.getByRole("link", { name: "Resume" }).evaluate((link) => {
    scrollTo(0, document.body.scrollHeight);
    (link as HTMLElement).click();
  });
  await expect(
    page.getByRole("heading", { level: 1, name: "Bar dip" }),
  ).toBeFocused();
  expect(
    await page.evaluate(() => scrollY),
    "a new screen opens at its top",
  ).toBe(0);
});
