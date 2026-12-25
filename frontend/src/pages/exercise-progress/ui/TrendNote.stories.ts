import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import { fixtureAnalytics } from "./fixture";
import TrendNote from "./TrendNote.vue";

const pullUp = fixtureAnalytics("pull-up");
const plank = fixtureAnalytics("plank");

const meta = {
  title: "pages/exercise-progress/TrendNote",
  component: TrendNote,
  args: { trend: pullUp.trend, measure: "reps", sessions: 13 },
} satisfies Meta<typeof TrendNote>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const Established: Story = {
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByText("Established"),
      "the reliability word is drawn as a badge",
    ).toBeVisible();
  },
};

export const Tentative: Story = {
  args: { trend: { ...pullUp.trend, reliability: "tentative", sessions: 7 } },
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByText(
        "Trends stay tentative until 10 sessions.",
        { exact: false },
      ),
    ).toBeVisible();
  },
};

export const Timed: Story = {
  args: { trend: plank.trend, measure: "time" },
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByText(
        "About +7.8 seconds a week (typically +4.8 to +10.0).",
      ),
    ).toBeVisible();
    await expect(
      light(canvasElement).getByText(
        (_, el) =>
          el?.tagName === "P" &&
          el.textContent ===
          "Established: based on 13 sessions. From 10 sessions on, a trend is established.",
      ),
    ).toBeVisible();
  },
};

// 03-analytics.md, M-03: a constant series has trend 0.
export const Flat: Story = {
  args: {
    trend: {
      ...pullUp.trend,
      slope_per_week: 0,
      p25_per_week: 0,
      p75_per_week: 0,
      relative_pct_per_week: 0,
    },
  },
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByText("No change over 13 sessions."),
    ).toBeVisible();
  },
};

export const NotEnoughData: Story = {
  args: {
    sessions: 4,
    trend: {
      ...pullUp.trend,
      shown: false,
      reliability: "insufficient",
      sessions: 4,
      slope_per_week: null,
      p25_per_week: null,
      p75_per_week: null,
      relative_pct_per_week: null,
    },
  },
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByText(
        "Trend appears after 6 sessions over 3 weeks (you have 4).",
      ),
    ).toBeVisible();
  },
};
