import { expect, test } from "@playwright/test";
import { checkA11y, sweep } from "./support/axe";
import { nextSession, seedHistory } from "./support/seed";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

// F-042: Today on the fixture as of reference.json's as-of instant, as docs/mockups/dashboard.html shows it.
test("Today shows the next session, what changed and the weeks", async ({
  page,
  request,
}) => {
  test.setTimeout(60_000);
  const owner = await completeSetup(request, wtrain().owner);
  await seedHistory(page, owner);
  // Everything but the answers is there while they load (05, "Today").
  await page.route("**/api/v1/analytics/dashboard*", async (route) => {
    await expect(
      page.getByText("Sunday, December 13"),
      "the date does not wait for the dashboard",
    ).toBeVisible();
    await expect(
      page.getByRole("main").getByRole("heading", { level: 2 }),
      "the panels to come are named",
    ).toHaveText(["Since last trained", "What changed", "Workouts per week"]);
    await route.continue();
  });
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
  const chart = weekly.getByRole("slider", { name: /^Workouts per week from/ });
  await expect(chart, "at rest the current week").toHaveAttribute(
    "aria-valuetext",
    "Week of Dec 7: 3 workouts so far",
  );
  await expect(weekly.getByText("3 workouts so far")).toBeVisible();
  const { x, y, width, height } = (await chart.boundingBox())!;
  await page.mouse.move(x + width * 0.75, y + height / 2);
  await expect(
    weekly.getByText("Week of Nov 23"),
    "a mouse reads the nearest week, a break of 17 days",
  ).toBeVisible();
  await expect(weekly.getByText("0 workouts")).toBeVisible();
  await page.mouse.move(0, 0);
  await expect(
    weekly.getByText("3 workouts so far"),
    "a mouse that leaves brings the current week back",
  ).toBeVisible();
  await checkA11y(page);

  await sweep(page, "./");
});
