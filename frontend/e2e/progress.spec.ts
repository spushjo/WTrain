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

// F-043 and 07, "Critical end-to-end journeys": Pull-up as docs/mockups/exercise-progress.html shows it.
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
    ["Best session", `${pullUp.current_pr.value}repsDec 4`],
    [
      "Last session",
      `${pullUp.last.value}reps+${pullUp.last_vs_previous.delta} vs previous`,
    ],
    ["Days since", `${pullUp.days_since_last}Dec 4`],
    ["Typical change", "+1.2a weekEstablished"],
  ])
    await expect(
      main.getByText(label, { exact: true }).locator(".."),
      `the ${label} stat`,
    ).toHaveText(`${label}${text}`);

  const panel = page.getByRole("region", { name: "Session totals" });
  const chart = panel.getByRole("slider");
  await expect(chart).toHaveAccessibleName(
    `Pull-up session totals from Sep 28 to Dec 4: ${pullUp.values[0]} to ${pullUp.last.value} reps over ${pullUp.sessions} sessions`,
  );
  await expect(chart, "one stop per session").toHaveAttribute(
    "aria-valuemax",
    String(pullUp.sessions),
  );
  const celebrated = pullUp.pr_events.filter(
    (e: { first_session: boolean }) => !e.first_session,
  );
  await expect(
    chart.locator(".chart__best"),
    "a hollow dot on the pr_events after the first session",
  ).toHaveCount(celebrated.length);
  await expect(
    chart,
    "at rest the chart reads the last session",
  ).toHaveAttribute("aria-valuetext", "Dec 4 · New best: 39 reps");
  await chart.focus();
  await page.keyboard.press("ArrowLeft");
  await expect(
    chart,
    "the arrow keys reach every session, here the one after the long break",
  ).toHaveAttribute("aria-valuetext", "Nov 30 · After 17-day break: 37 reps");
  await expect(panel.getByText("37 reps", { exact: true })).toBeVisible();
  await page.keyboard.press("Home");
  await expect(chart).toHaveAttribute(
    "aria-valuetext",
    "Sep 28 · First session: 30 reps",
  );
  await page.keyboard.press("Escape");
  await expect(chart).toHaveAttribute("aria-valuenow", String(pullUp.sessions));

  const [rate, basis] = generated("copy-trend", "Pull-up:").split(/ (?=Established)/);
  await expect(
    panel.locator(".trend-note").getByRole("paragraph"),
    "03-analytics.md's copy-trend line for Pull-up, then what its word means",
  ).toHaveText([
    rate!,
    `${basis} From 10 sessions on, a trend is established.`,
  ]);
  await expect(
    page
      .getByRole("region", { name: "Breaks" })
      .getByText(generated("copy-gaps", '"After 17 days off pull-ups'), {
        exact: true,
      }),
    "the long-gap note",
  ).toBeVisible();
  await checkA11y(page);

  await expect(
    page.getByRole("table", { name: "Sessions" }).getByRole("row"),
    "a header and one row per session",
  ).toHaveCount(pullUp.sessions + 1);

  await sweep(page, `./exercises/${ids["pull-up"]}`);
});
