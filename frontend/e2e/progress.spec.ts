import { readFileSync } from "node:fs";
import { expect, test } from "@playwright/test";
import { checkA11y, sweep } from "./support/axe";
import { seedHistory } from "./support/seed";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();
const repo = new URL("../../", import.meta.url);
const reference = JSON.parse(
  readFileSync(
    new URL("tools/reference/expected/reference.json", repo),
    "utf8",
  ),
);
const pullUp = reference.analytics.exercises["pull-up"];
const analyticsSpec = readFileSync(
  new URL("docs/spec/03-analytics.md", repo),
  "utf8",
);

// The quoted sentence of the GENERATED block's line that starts with lead (03-analytics.md).
function generated(block: string, lead: string): string {
  const start = analyticsSpec.indexOf(`<!-- BEGIN GENERATED: ${block} -->`);
  const end = analyticsSpec.indexOf("<!-- END GENERATED -->", start);
  const line = analyticsSpec
    .slice(start, end)
    .split("\n")
    .find((l) => l.startsWith(`- ${lead}`))!;
  return line.slice(line.indexOf('"') + 1, line.lastIndexOf('"'));
}

// F-043 and 07, "Critical end-to-end journeys": Pull-up as docs/mockups/pages/3c-exercise--default-1280-light.html shows it.
test("Pull-up shows 13 points, PRs and the trend sentence", async ({
  page,
  request,
}) => {
  test.setTimeout(60_000);
  const owner = await completeSetup(request, wtrain().owner);
  const ids = await seedHistory(page, owner);

  // 00-product.md's success metric: the next session is on screen within a second.
  await page.goto("./", { waitUntil: "commit" });
  await expect(
    page.getByRole("region", { name: "Next: Pull-up" }),
    "the next-session card within 1 s of navigation",
  ).toBeVisible({ timeout: 1_000 });

  // 05, "Exercise progress": opened from the insight cards and from the Exercises list.
  await page
    .getByRole("link", { name: "Bar dip: no new best in the last 3 sessions." })
    .click();
  await expect(
    page.getByRole("heading", { level: 1 }),
    "the plateau card opens its exercise's progress",
  ).toHaveText("Bar dip");
  await expect(page).toHaveURL(new RegExp(`/exercises/${ids["bar-dip"]}$`));

  await page
    .getByRole("navigation")
    .getByRole("link", { name: "Exercises" })
    .click();
  await page.getByRole("link", { name: "Pull-up", exact: true }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Pull-up");
  await expect(page).toHaveURL(new RegExp(`/exercises/${ids["pull-up"]}$`));

  const main = page.getByRole("main");
  for (const [label, text] of [
    ["Best session", `${pullUp.current_pr.value}reps Dec 4`],
    [
      "Last session",
      `${pullUp.last.value}reps +${pullUp.last_vs_previous.delta} vs previous`,
    ],
    ["Days since", `${pullUp.days_since_last} Dec 4`],
    ["Typical change", "+1.2a week Established"],
  ])
    await expect(
      main.getByText(label, { exact: true }).locator(".."),
      `the ${label} stat`,
    ).toHaveText(`${label}${text}`);

  const panel = page.getByRole("region", { name: "Session totals" });
  const chart = panel.getByRole("img");
  await expect(chart, "only the desktop chart shows at 1280 px").toHaveCount(1);
  await expect(chart).toHaveAccessibleName(
    `Pull-up session totals from Sep 28 to Dec 4: ${pullUp.values[0]} to ${pullUp.last.value} reps over ${pullUp.sessions} sessions`,
  );
  await expect(chart.locator("circle"), "one dot per session").toHaveCount(
    pullUp.sessions,
  );
  const celebrated = pullUp.pr_events.filter(
    (e: { first_session: boolean }) => !e.first_session,
  );
  await expect(
    chart.locator("circle > title", { hasText: /\(new best\)$/ }),
    "the pr_events after the first session",
  ).toHaveCount(celebrated.length);
  await expect(chart.locator("rect > title")).toHaveText([
    "Break of 17 days, Nov 13 to Nov 30",
  ]);
  await expect(chart.locator("text", { hasText: /^39$/ })).toHaveCount(1);

  await expect(
    panel.getByText(generated("copy-trend", "Pull-up:"), { exact: true }),
    "03-analytics.md's copy-trend line for Pull-up",
  ).toBeVisible();
  await expect(
    page
      .getByRole("region", { name: "Breaks" })
      .getByText(generated("copy-gaps", '"After 17 days off pull-ups'), {
        exact: true,
      }),
    "the long-gap note",
  ).toBeVisible();
  await checkA11y(page);

  // "Show as table" is in the action pill, outside the panel (05, "Exercise progress").
  await page.getByRole("button", { name: "Show as table" }).click();
  await expect(page.getByRole("table", { name: "Sessions" })).toBeFocused();
  await expect(chart, "the chart is hidden").toHaveCount(0);
  await expect(
    page.getByRole("table", { name: "Sessions" }).getByRole("row"),
    "a header and one row per session",
  ).toHaveCount(pullUp.sessions + 1);

  await sweep(page, `./exercises/${ids["pull-up"]}`);
});
