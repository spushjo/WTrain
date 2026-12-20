import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";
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
    gaps: pullUp.gaps.events,
    skipped: 0,
  },
} satisfies Meta<typeof ProgressChart>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const PullUp: Story = {
  play: async ({ canvasElement }) => {
    const chart = within(light(canvasElement).getAllByRole("img")[0]!);
    await expect(chart.getAllByText(/\(new best\)$/)).toHaveLength(
      pullUp.series.filter((p) => p.is_pr).length,
    );
    await expect(
      chart.getByText("Break of 17 days, Nov 13 to Nov 30"),
    ).toBeInTheDocument();
  },
};

export const Focused: Story = {
  play: async ({ canvasElement }) => {
    await userEvent.tab();
    // The tooltip fades in, so it is visible a frame after focus.
    await waitFor(() =>
      expect(
        light(canvasElement).getByText("Sep 28: 30 reps", { selector: "p" }),
        "focus draws the dot's tooltip",
      ).toBeVisible(),
    );
  },
};

// Seconds read as m:ss, on a coarser grid; one session without a total is left out.
export const TimedWithSkipped: Story = {
  args: {
    name: plank.exercise.name,
    measure: "time",
    series: plank.series,
    gaps: plank.gaps.events,
    skipped: 1,
  },
  play: async ({ canvasElement }) => {
    const canvas = light(canvasElement);
    await expect(canvas.getAllByRole("img")[0]).toHaveAccessibleName(
      "Plank session totals from Sep 30 to Dec 9: 1:30 to 2:40 over 13 sessions",
    );
    await expect(
      canvas.getByText("1 session without a total is left out."),
    ).toBeVisible();
  },
};

export const OneSession: Story = {
  args: { series: pullUp.series.slice(0, 1), gaps: [] },
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getAllByRole("img")[0],
    ).toHaveAccessibleName(
      "Pull-up session totals from Sep 28 to Sep 28: 30 to 30 reps over 1 session",
    );
  },
};
