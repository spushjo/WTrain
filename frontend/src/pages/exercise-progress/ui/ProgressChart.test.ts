import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen, within } from "@testing-library/vue";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";
import { i18n } from "@/shared/i18n";
import reference from "../../../../../tools/reference/expected/reference.json";
import { fixtureAnalytics } from "./fixture";
import ProgressChart from "./ProgressChart.vue";

afterEach(cleanup);

const ref = reference.analytics.exercises["pull-up"];
const pullUp = fixtureAnalytics("pull-up");

function renderChart(analytics = pullUp, measure = "reps") {
  return render(ProgressChart, {
    props: {
      name: analytics.exercise.name,
      measure,
      series: analytics.series,
      gaps: analytics.gaps.events,
      skipped: analytics.skipped_sessions,
    },
    global: { plugins: [i18n] },
  });
}

// The phone chart; the desktop one draws the same marks in its own view box (05, "Exercise progress").
const narrow = () => within(screen.getAllByRole("img")[0]!);
const short = (localDate: string) =>
  new Date(localDate).toLocaleDateString("en-US", {
    month: "short",
    day: "numeric",
    timeZone: "UTC",
  });

describe("ProgressChart", () => {
  it("draws PR markers and gap bands from the series", () => {
    renderChart();
    const charts = screen.getAllByRole("img", {
      name: `Pull-up session totals from Sep 28 to Dec 4: ${ref.values[0]} to ${ref.values.at(-1)} reps over ${ref.sessions} sessions`,
    });
    expect(
      charts,
      "a phone and a desktop chart, each titled with the range",
    ).toHaveLength(2);

    const points = narrow().getAllByText(/^\w{3} \d+: \d+ reps/);
    expect(points, "one dot per session of the series").toHaveLength(
      ref.sessions,
    );
    const prs = ref.pr_events
      .filter((e) => !e.first_session)
      .map((e) => `${short(e.date)}: ${e.value} reps (new best)`);
    expect(
      narrow()
        .getAllByText(/\(new best\)$/)
        .map((p) => p.textContent),
      "PR markers on the pr_events after the first session, never on the baseline",
    ).toEqual(prs);

    const [gap] = ref.long_gaps;
    expect(
      narrow()
        .getAllByText(/^Break of/)
        .map((b) => b.textContent),
      "one shaded band per long gap",
    ).toEqual([
      `Break of ${gap!.days} days, ${short(gap!.from)} to ${short(gap!.to)}`,
    ]);
    expect(
      narrow().getByText(String(ref.last.value)),
      "only the last point carries its value",
    ).toBeInTheDocument();
  });

  it("shows a point's date and value while it has focus", async () => {
    renderChart();
    await userEvent.tab();
    expect(
      screen.getByText(`Sep 28: ${ref.values[0]} reps`, { selector: "p" }),
      "the focused first dot's tooltip",
    ).toBeVisible();
    await userEvent.tab();
    expect(
      screen.queryByText(`Sep 28: ${ref.values[0]} reps`, { selector: "p" }),
      "the tooltip follows focus to the next dot",
    ).toBeNull();
  });

  it("reads a timed exercise in m:ss and says how many sessions are left out", () => {
    const plank = fixtureAnalytics("plank");
    renderChart({ ...plank, skipped_sessions: 1 }, "time");
    expect(
      screen.getAllByRole("img")[0],
      "the title reads seconds as m:ss",
    ).toHaveAccessibleName(
      "Plank session totals from Sep 30 to Dec 9: 1:30 to 2:40 over 13 sessions",
    );
    expect(narrow().getByText("Dec 9: 2:40 (new best)")).toBeInTheDocument();
    expect(
      screen.getByText("1 session without a total is left out."),
    ).toBeVisible();
  });
});
