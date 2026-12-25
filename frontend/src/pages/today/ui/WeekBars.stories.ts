import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import reference from "../../../../../tools/reference/expected/reference.json";
import WeekBars from "./WeekBars.vue";

// Dashboard.weekly of the fixture as of 2026-12-13: the week of Dec 7 is not over.
const fixture = reference.analytics.dashboard.weekly;

const meta = {
  title: "pages/today/WeekBars",
  component: WeekBars,
  args: { weeks: fixture },
} satisfies Meta<typeof WeekBars>;

export default meta;
type Story = StoryObj<typeof meta>;

const chartOf = (canvas: HTMLElement) =>
  within(
    canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas,
  ).getByRole("slider");
const ticksOf = (chart: HTMLElement) =>
  [...chart.querySelectorAll(".chart__tick")].map((tick) => tick.textContent);

export const Fixture: Story = {
  play: async ({ canvasElement }) => {
    const chart = chartOf(canvasElement);
    await expect(chart, "one point per week").toHaveAttribute(
      "aria-valuemax",
      String(fixture.length),
    );
    await expect(
      chart,
      "the week that isn't over is counted so far",
    ).toHaveAttribute("aria-valuetext", "Week of Dec 7: 3 workouts so far");
  },
};

// A first week with nothing logged: every point is zero and the axis still reads 0 to 1.
export const Empty: Story = {
  args: { weeks: fixture.map((w) => ({ ...w, workouts: 0 })) },
  play: async ({ canvasElement }) => {
    await expect(ticksOf(chartOf(canvasElement))).toEqual(["0", "1"]);
  },
};

export const ManyWorkouts: Story = {
  args: { weeks: fixture.map((w, i) => ({ ...w, workouts: i })) },
  play: async ({ canvasElement }) => {
    await expect(
      ticksOf(chartOf(canvasElement)),
      "at most four steps, of whole workouts",
    ).toEqual(["0", "3", "6", "9", "12"]);
  },
};

// Every week over, as when the as-of week has ended.
export const AllComplete: Story = {
  args: { weeks: fixture.map((w) => ({ ...w, complete: true })) },
  play: async ({ canvasElement }) => {
    await expect(chartOf(canvasElement)).toHaveAttribute(
      "aria-valuetext",
      "Week of Dec 7: 3 workouts",
    );
  },
};
