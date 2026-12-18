import { readFileSync } from "node:fs";
import { expect, test } from "@playwright/test";
import { checkA11y, sweep } from "./support/axe";
import { seedHistory } from "./support/seed";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

const reference = JSON.parse(
  readFileSync(
    new URL("../../tools/reference/expected/reference.json", import.meta.url),
    "utf8",
  ),
);
const monthName = (month: string) =>
  new Intl.DateTimeFormat("en-US", {
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(`${month}-01`));
const longDate = (date: string) =>
  new Intl.DateTimeFormat("en-US", {
    weekday: "long",
    month: "long",
    day: "numeric",
    timeZone: "UTC",
  }).format(new Date(date));

// F-046: every workout by month, filtered by exercise and dates, then a second page.
test("History lists the fixture by month, filters it and loads more", async ({
  page,
  request,
}) => {
  test.setTimeout(90_000);
  const owner = await completeSetup(request, wtrain().owner);
  const ids = await seedHistory(page, owner);
  await page.goto("./history");

  const list = page.getByRole("main");
  await expect(
    list.getByRole("heading", { level: 2 }),
    "fixture.months, newest first, one heading each",
  ).toHaveText(reference.fixture.months.toReversed().map(monthName));
  await expect(
    list.getByRole("region").getByRole("link"),
    "fixture.counts.workouts rows, all on the first page of 30",
  ).toHaveCount(reference.fixture.counts.workouts);
  await expect(page.getByRole("button", { name: "Load more" })).toHaveCount(0);
  await expect(
    page
      .getByRole("region", { name: "December 2026" })
      .getByRole("listitem")
      .filter({ hasText: "Plank" })
      .first(),
    "Plank's 160 s on Dec 9 reads m:ss",
  ).toContainText("Plank · 2:40");
  await checkA11y(page);

  const filters = page.getByRole("search", { name: "Filter workouts" });
  await filters
    .getByRole("combobox", { name: "Exercise" })
    .selectOption("Pull-up");
  await filters.getByLabel("From").fill("2026-11-01");
  await filters.getByLabel("To").fill("2026-11-30");
  await expect(page, "the filters are in the query string").toHaveURL(
    new RegExp(`exercise_id=${ids["pull-up"]}.*from=2026-11-01.*to=2026-11-30`),
  );
  const november: string[] = reference.analytics.exercises["pull-up"].dates
    .filter((d: string) => d.startsWith("2026-11-"))
    .toReversed();
  await expect(
    page.getByRole("region", { name: "November 2026" }).getByRole("link"),
    "the Pull-up workouts of November in the reference",
  ).toHaveText(november.map(longDate));

  await page.getByRole("link", { name: longDate(november[0] ?? "") }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: longDate(november[0] ?? "") }),
    "a row opens its workout",
  ).toBeVisible();

  // Four more workouts, in August, make 31: the 31st is on the second page.
  const me = await page.request.get("api/v1/auth/me");
  const headers = { "X-CSRF-Token": (await me.json()).csrf_token };
  for (const day of [4, 3, 2, 1]) {
    const put = await page.request.put(
      `api/v1/workouts/019a0f40-0000-7000-8000-00000000000${day}`,
      {
        headers,
        data: {
          started_at: `2026-08-0${day}T15:30:00.000Z`,
          time_zone: "Europe/Istanbul",
        },
      },
    );
    expect(put.status(), `PUT the workout of Aug ${day}`).toBe(201);
  }
  await page.goto("./history");
  const august = page.getByRole("region", { name: "August 2026" });
  await expect(august.getByRole("link")).toHaveCount(3);
  await page.getByRole("button", { name: "Load more" }).click();
  await expect(
    august.getByRole("link"),
    "the 31st joins August under the same heading",
  ).toHaveText([1, 2, 3, 4].toReversed().map((d) => longDate(`2026-08-0${d}`)));
  await expect(
    august.getByRole("link", { name: longDate("2026-08-01") }),
    "focus moves to the workout Load more brought",
  ).toBeFocused();
  await expect(page.getByRole("button", { name: "Load more" })).toHaveCount(0);

  await sweep(page, "./history");
});
