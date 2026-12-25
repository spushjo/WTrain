import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, fireEvent, userEvent, within } from "storybook/test";
import LineChart, { type ChartPoint } from "./LineChart.vue";

// Four sessions: a best on the second, a break before the third.
const points: ChartPoint[] = [
  { key: "a", x: 0, value: 30, date: "Oct 1", text: "30 reps" },
  { key: "b", x: 25, value: 34, date: "Oct 8 · New best", text: "34 reps", best: true },
  { key: "c", x: 90, value: 32, date: "Oct 28", text: "32 reps", dashed: true },
  { key: "d", x: 100, value: 33, date: "Nov 1", text: "33 reps" },
];

const meta = {
  title: "shared/ui/LineChart",
  component: LineChart,
  args: {
    name: "Pull-up from Oct 1 to Nov 1: 30 to 33 reps",
    points,
    ticks: [30, 35].map((value) => ({ value, text: String(value) })),
    labels: [{ x: 100, text: "Nov 1" }],
  },
} satisfies Meta<typeof LineChart>;

export default meta;
type Story = StoryObj<typeof meta>;

const chartOf = (canvas: HTMLElement) =>
  within(
    canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas,
  ).getByRole("slider");
const reads = (chart: HTMLElement, text: string, why?: string) =>
  expect(chart, why).toHaveAttribute("aria-valuetext", text);

export const AtRest: Story = {
  play: async ({ canvasElement }) => {
    await reads(chartOf(canvasElement), "Nov 1: 33 reps", "the last point");
  },
};

export const Tall: Story = { args: { tall: true } };

// One session has nothing to join.
export const OnePoint: Story = {
  args: { points: [{ ...points[1]!, x: 50 }], labels: [] },
  play: async ({ canvasElement }) => {
    await reads(chartOf(canvasElement), "Oct 8 · New best: 34 reps");
  },
};

export const ByKeyboard: Story = {
  play: async ({ canvasElement }) => {
    const chart = chartOf(canvasElement);
    chart.focus();
    await userEvent.keyboard("{ArrowLeft}");
    await reads(chart, "Oct 28: 32 reps");
    await userEvent.keyboard("{Home}{ArrowLeft}");
    await reads(chart, "Oct 1: 30 reps", "it stops at the first point");
    await userEvent.keyboard("{Escape}");
    await reads(chart, "Nov 1: 33 reps", "Escape brings the last point back");
  },
};

// Two sessions on one day share their x, so the height decides which one is meant.
export const TwoOnOneDay: Story = {
  args: {
    points: [points[0]!, points[2]!, { ...points[1]!, x: points[2]!.x }],
  },
  play: async ({ canvasElement }) => {
    const chart = chartOf(canvasElement);
    const { left, width } = chart.getBoundingClientRect();
    const plot = chart
      .querySelector(".chart__plot")!
      .getBoundingClientRect();
    const mouse = { pointerType: "mouse", clientX: left + width * 0.8 };
    await fireEvent.pointerMove(chart, { ...mouse, clientY: plot.top });
    await reads(chart, "Oct 8 · New best: 34 reps", "the higher one");
    await fireEvent.pointerMove(chart, { ...mouse, clientY: plot.bottom });
    await reads(chart, "Oct 28: 32 reps", "the lower one");
  },
};

export const ByFinger: Story = {
  play: async ({ canvasElement }) => {
    const chart = chartOf(canvasElement);
    const { left, width, top } = chart.getBoundingClientRect();
    const finger = { pointerType: "touch", clientY: top + 20 };
    await fireEvent.pointerDown(chart, {
      ...finger,
      clientX: left + width * 0.3,
    });
    await reads(chart, "Oct 8 · New best: 34 reps", "the nearest point");
    await fireEvent.pointerLeave(chart, finger);
    await reads(chart, "Oct 8 · New best: 34 reps", "a tap keeps its point");
    await fireEvent.pointerDown(document.body, finger);
    await reads(chart, "Nov 1: 33 reps", "until the next tap elsewhere");
  },
};
