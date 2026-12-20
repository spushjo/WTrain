import { expect, test } from "@playwright/test";
import { checkA11y, sweep } from "./support/axe";
import { nextSession, seedHistory } from "./support/seed";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

// F-042: Today on the fixture as of reference.json's as-of instant, as docs/mockups/pages/3c-today--default-1280-light.html shows it.
test("Today shows the next session, what changed and the weeks, as a table too", async ({
  page,
  request,
}) => {
  test.setTimeout(60_000);
  const owner = await completeSetup(request, wtrain().owner);
  await seedHistory(page, owner);
  await page.goto("./");

  const hero = page.getByRole("region", { name: "Next: Pull-up" });
  await expect(hero.getByText("9 days since last time")).toBeVisible();
  await expect(
    hero.getByText(
      `Last time ${nextSession.last_value}. One more rep than that.`,
    ),
  ).toBeVisible();
  await expect(
    hero.getByRole("list", { name: "Target per set" }).getByRole("listitem"),
    "next_session.per_set, one target per set",
  ).toHaveText(nextSession.per_set.map((n, i) => `Set ${i + 1}${n}`));

  const since = page.getByRole("region", { name: "Since last trained" });
  await expect(
    since.getByRole("listitem").filter({ hasText: "Plank" }),
    "a timed last value reads m:ss",
  ).toContainText("Last: Dec 9, 2:40");
  const changed = page.getByRole("region", { name: "What changed" });
  await expect(
    changed.getByRole("link", { name: "3 new bests in the last 14 days" }),
  ).toBeVisible();
  await expect(
    changed.getByRole("link", {
      name: "Bar dip: no new best in the last 3 sessions.",
    }),
  ).toBeVisible();

  const weekly = page.getByRole("region", { name: "Workouts per week" });
  await expect(weekly.getByRole("img")).toBeVisible();
  await weekly.getByRole("button", { name: "Show as table" }).click();
  await expect(
    weekly.getByRole("img"),
    "the table replaces the chart",
  ).toHaveCount(0);
  await expect(weekly.getByRole("row").last()).toHaveText(/Week of Dec 7\s*3/);
  await checkA11y(page);

  await sweep(page, "./");
});
