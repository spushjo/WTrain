import { expect, type Page, test } from "@playwright/test";
import { checkA11y } from "./support/axe";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

// Every registered route (05, "Information architecture"); a feature that adds a route adds it here.
const signedInRoutes = [
  "./",
  "./history",
  "./exercises",
  "./exercises/new",
  "./settings",
  "./settings/security",
  "./no/such/page",
];
const widths = [390, 1280];
const themes = ["light", "dark"] as const;

// The owner's theme is `system`, so the emulated OS preference picks the palette.
async function sweep(page: Page, path: string) {
  for (const width of widths) {
    for (const theme of themes) {
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: theme });
      await page.goto(path);
      await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
      await page.waitForLoadState("networkidle");
      await expect(
        page.locator("html"),
        `${path} at ${width} px follows the ${theme} OS preference`,
      ).toHaveAttribute("data-theme", theme);
      await checkA11y(page);
    }
  }
}

test("every route in both themes at 390 and 1280", async ({
  page,
  request,
}) => {
  test.setTimeout(120_000);
  const generated = wtrain().owner;
  await sweep(page, "./login");

  const first = await page.request.post("api/v1/auth/login", {
    data: generated,
  });
  expect(first.status(), "log in with the generated password").toBe(200);
  await sweep(page, "./setup");

  const owner = await completeSetup(request, generated);
  const login = await page.request.post("api/v1/auth/login", { data: owner });
  expect(login.status(), "log in after setup").toBe(200);
  // An exercise gives the list a row and the edit form something to load.
  const created = await page.request.post("api/v1/exercises", {
    headers: { "X-CSRF-Token": (await login.json()).csrf_token },
    data: {
      name: "Pull-up",
      laterality: "bilateral",
      measure: "reps",
      load_mode: "bodyweight",
    },
  });
  expect(created.status(), "create an exercise").toBe(201);
  const { id } = await created.json();
  for (const path of [...signedInRoutes, `./exercises/${id}/edit`])
    await sweep(page, path);

  // A workout in progress gives Today its Resume hero and the log and workout routes a workout to open.
  const workoutId = "019a0f40-0000-7000-8000-000000000001";
  const workout = await page.request.put(`api/v1/workouts/${workoutId}`, {
    headers: { "X-CSRF-Token": (await login.json()).csrf_token },
    data: { started_at: new Date().toISOString(), time_zone: "UTC" },
  });
  expect(workout.status(), "start a workout").toBe(201);
  const entry = await page.request.put(
    "api/v1/workout-exercises/019a0f41-0000-7000-8000-000000000001",
    {
      headers: { "X-CSRF-Token": (await login.json()).csrf_token },
      data: { workout_id: workoutId, exercise_id: id, position: 0 },
    },
  );
  expect(entry.status(), "add its exercise").toBe(201);
  for (const path of [
    "./",
    `./workouts/${workoutId}/log`,
    `./workouts/${workoutId}`,
  ])
    await sweep(page, path);
});
