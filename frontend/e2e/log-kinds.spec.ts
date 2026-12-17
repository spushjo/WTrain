import { expect, type Page, type Request, test } from "@playwright/test";
import { checkA11y } from "./support/axe";
import { seedHistory } from "./support/seed";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

// Starts a workout from Today's picker and waits for the Log screen of that exercise.
async function start(page: Page, name: string) {
  await page.goto("./");
  await page
    .getByRole("region", { name: "Pick an exercise to start" })
    .getByRole("button", { name: "Choose another" })
    .click();
  await page
    .getByRole("dialog", { name: "Choose an exercise" })
    .getByRole("button", { name })
    .click();
  await expect(page.getByRole("heading", { level: 1, name })).toBeVisible();
}

// 09's M3 exit: a timed, a loaded and a one-sided exercise can be logged (F-027).
test("log a plank in seconds, then a weighted pistol squat per leg in lb", async ({
  page,
  request,
}) => {
  const owner = await completeSetup(request, wtrain().owner);
  await seedHistory(page, owner);
  const puts: Request[] = [];
  page.on("request", (r) => {
    if (r.method() === "PUT" && r.url().includes("/api/v1/sets/")) puts.push(r);
  });

  await start(page, "Plank");
  // m:ss of reference.json's Plank target total (165 s) and last session value (160 s).
  await expect(page.getByText("Workout · target 2:45")).toBeVisible();
  await expect(page.getByText("Last time 2:40 in total")).toBeVisible();
  const time = page.getByRole("spinbutton", { name: /^Set 1 time/ });
  await expect(time).toHaveText("0:55");
  await page.getByRole("button", { name: "Five seconds less" }).click();
  await page.getByRole("button", { name: "Five seconds less" }).click();
  await expect(time, "two 5 s steps").toHaveText("0:45");
  await checkA11y(page);
  await page.getByRole("button", { name: "Log set 1 · 0:45" }).click();
  const sets = page.getByRole("list", { name: "Sets" });
  await expect(sets.getByRole("listitem").nth(0)).toHaveText(
    /^Set 1\s*0:45\s*Saved$/,
  );
  expect(puts[0]!.postDataJSON(), "I-07: 45 000 ms and no reps").toMatchObject({
    reps: null,
    duration_ms: 45_000,
    side: "none",
  });
  expect((await puts[0]!.response())!.status()).toBe(201);
  await page.getByRole("button", { name: "Finish" }).click();
  await expect(
    page.getByRole("list", { name: "Plank sets" }).getByRole("listitem"),
  ).toHaveText([/^Set 1\s*0:45$/]);

  const login = await page.request.post("api/v1/auth/login", { data: owner });
  const imperial = await page.request.patch("api/v1/profile", {
    headers: { "X-CSRF-Token": (await login.json()).csrf_token },
    data: { unit_system: "imperial" },
  });
  expect(imperial.status(), "units Imperial").toBe(200);

  await start(page, "Pistol squat");
  await expect(
    page.getByRole("radio", { name: "Each side" }),
    "05: Each side is the default",
  ).toBeChecked();
  await page.getByRole("radio", { name: "Left" }).click();
  const load = page.getByRole("spinbutton", { name: /^Added load/ });
  await page.getByRole("button", { name: "More load" }).click();
  await page.getByRole("button", { name: "More load" }).click();
  await expect(load, "two 5 lb steps").toHaveText(/^10\.0\s*lb$/);
  await checkA11y(page);
  await page.getByRole("button", { name: /^Log set 1 · \d+ reps$/ }).click();
  await expect(sets.getByRole("listitem").nth(0)).toHaveText(
    /^Set 1\s*\d+\s*reps\s*\+10\.0 lb\s*Left\s*Saved$/,
  );
  await page.getByRole("radio", { name: "Right" }).click();
  await expect(load, "set 2 keeps the load of set 1").toHaveText(
    /^10\.0\s*lb$/,
  );
  await page.getByRole("button", { name: /^Log set 2 · \d+ reps$/ }).click();
  await expect(sets.getByRole("listitem").nth(1)).toHaveText(
    /^Set 2\s*\d+\s*reps\s*\+10\.0 lb\s*Right\s*Saved$/,
  );
  const pistol = puts.slice(1).map((r) => r.postDataJSON());
  expect(
    pistol.map((b) => [b.side, b.load_g]),
    "two rows, one per side, each with 10 lb as 4536 g",
  ).toEqual([
    ["left", 4_536],
    ["right", 4_536],
  ]);

  await page.reload();
  await expect(
    sets.getByRole("listitem").nth(0),
    "the stored grams read 10.0 lb again",
  ).toHaveText(/^Set 1\s*\d+\s*reps\s*\+10\.0 lb\s*Left\s*Saved$/);
  await sets.getByRole("button", { name: /^Set 1/ }).click();
  await expect(load).toHaveText(/^10\.0\s*lb$/);
  await expect(page.getByRole("radio", { name: "Left" })).toBeChecked();
  await checkA11y(page);
});
