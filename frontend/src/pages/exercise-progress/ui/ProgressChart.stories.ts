import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, within } from "storybook/test";
import { fixtureAnalytics } from "./fixture";
import ProgressChart from "./ProgressChart.vue";

const pullUp = fixtureAnalytics("pull-up");
const plank = fixtureAnalytics("plank");

const meta = {
  title: "pages/exercise-progress/ProgressChart",
  component: ProgressChart,
  args: {
    name: pullUp.exercise.name,
    measure: "reps",
    series: pullUp.series,
    notes: pullUp.series.map((p) => (p.is_pr ? "New best" : "")),
    gaps: pullUp.gaps.events,
    skipped: 0,
  },
} satisfies Meta<typeof ProgressChart>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);
const texts = (chart: HTMLElement, selector: string) =>
  [...chart.querySelectorAll(selector)].map((e) => e.textContent);

export const PullUp: Story = {
  play: async ({ canvasElement }) => {
    const chart = light(canvasElement).getByRole("slider");
    await expect(
      chart.querySelectorAll(".chart__best"),
      "a hollow dot on each new best",
    ).toHaveLength(pullUp.series.filter((p) => p.is_pr).length);
    await expect(
      chart.querySelectorAll(".chart__line--dashed"),
      "the break is dashed",
    ).toHaveLength(1);
    await expect(texts(chart, ".chart__label")).toEqual([
      "Oct 1",
      "Nov 1",
      "Dec 1",
    ]);
  },
};

// Seconds read as m:ss, on a coarser grid; one session without a total is left out.
export const TimedWithSkipped: Story = {
  args: {
    name: plank.exercise.name,
    measure: "time",
    series: plank.series,
    notes: plank.series.map(() => ""),
    gaps: plank.gaps.events,
    skipped: 1,
  },
  play: async ({ canvasElement }) => {
    const canvas = light(canvasElement);
    const chart = canvas.getByRole("slider");
    await expect(chart).toHaveAccessibleName(
      "Plank session totals from Sep 30 to Dec 9: 1:30 to 2:40 over 13 sessions",
    );
    await expect(texts(chart, ".chart__tick")).toEqual([
      "1:30",
      "1:45",
      "2:00",
      "2:15",
      "2:30",
      "2:45",
    ]);
    await expect(
      canvas.getByText("1 session without a total is left out."),
    ).toBeVisible();
  },
};

export const OneSession: Story = {
  args: { series: pullUp.series.slice(0, 1), notes: ["First session"], gaps: [] },
  play: async ({ canvasElement }) => {
    const chart = light(canvasElement).getByRole("slider");
    await expect(chart).toHaveAccessibleName(
      "Pull-up session totals from Sep 28 to Sep 28: 30 to 30 reps over 1 session",
    );
    await expect(chart).toHaveAttribute(
      "aria-valuetext",
      "Sep 28 · First session: 30 reps",
    );
    await expect(texts(chart, ".chart__label")).toEqual(["Sep 28"]);
  },
};

// The first two weeks of an exercise hold no first of a month.
export const FirstWeeks: Story = {
  args: {
    series: pullUp.series.slice(1, 5),
    notes: ["", "", "", ""],
    gaps: [],
  },
  play: async ({ canvasElement }) => {
    const chart = light(canvasElement).getByRole("slider");
    await expect(
      texts(chart, ".chart__label"),
      "the axis names the first and the last session",
    ).toEqual(["Oct 2", "Oct 16"]);
  },
};

// Three years of training: a month and a day alone would name three days.
export const Years: Story = {
  args: {
    series: Array.from({ length: 36 }, (_, i) => ({
      ...pullUp.series[0]!,
      workout_id: String(i),
      local_date: `${2024 + Math.floor(i / 12)}-${String((i % 12) + 1).padStart(2, "0")}-15`,
      value: 30 + (i % 9),
    })),
    notes: Array.from({ length: 36 }, () => ""),
    gaps: [],
  },
  play: async ({ canvasElement }) => {
    const chart = light(canvasElement).getByRole("slider");
    await expect(texts(chart, ".chart__label")).toEqual([
      "Feb 2024",
      "Feb 2025",
      "Feb 2026",
    ]);
    chart.focus();
    await userEvent.keyboard("{Home}");
    await expect(chart, "a day of another year says so").toHaveAttribute(
      "aria-valuetext",
      "Jan 15, 2024: 30 reps",
    );
    const names = [...chart.querySelectorAll(".chart__label")].map((e) =>
      e.getBoundingClientRect(),
    );
    await expect(names.length).toBeGreaterThan(1);
    for (const [i, name] of names.entries())
      if (i > 0)
        await expect(
          name.left,
          "two month names overlap",
        ).toBeGreaterThan(names[i - 1]!.right);
  },
};
