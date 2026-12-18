import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import reference from "../../../../../tools/reference/expected/reference.json";
import SessionSummary, { type SessionSummaryRow } from "./SessionSummary.vue";

type Key = keyof typeof reference.analytics.exercises;

// An exercise's last session in the fixture, as reference.json states M-10 for it.
function lastSession(key: Key): SessionSummaryRow {
  const e = reference.analytics.exercises[key];
  return {
    id: key,
    name: e.name,
    measure: e.measure,
    value: e.last_vs_previous.last,
    delta: e.last_vs_previous.delta,
    isPR: e.last_vs_previous.last_is_pr,
  };
}

const meta = {
  title: "pages/workout/SessionSummary",
  component: SessionSummary,
  args: {
    // The criterion's Pull-up: 8, 8, 8, 8, 8 after the fixture's 39.
    rows: [
      {
        id: "pull-up",
        name: "Pull-up",
        measure: "reps",
        value: 40,
        delta: 1,
        isPR: true,
      },
    ],
  },
} satisfies Meta<typeof SessionSummary>;

export default meta;
type Story = StoryObj<typeof meta>;

const items = (canvas: HTMLElement) =>
  within(
    canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas,
  ).getAllByRole("listitem");

export const NewBest: Story = {
  play: async ({ canvasElement }) => {
    await expect(items(canvasElement)[0]).toHaveTextContent(
      "Pull-up40 reps, +1 vs last timeNew best",
    );
  },
};

// The 2026-12-09 workout: a one-sided exercise, then a timed one in m:ss.
export const Timed: Story = {
  args: { rows: [lastSession("pistol-squat"), lastSession("plank")] },
  play: async ({ canvasElement }) => {
    await expect(items(canvasElement)[1]).toHaveTextContent(
      "Plank2:40, +0:10 vs last timeNew best",
    );
  },
};

// Bar dip's 49 after 50: a true minus and no badge.
export const Fall: Story = {
  args: { rows: [lastSession("bar-dip")] },
  play: async ({ canvasElement }) => {
    const [item] = items(canvasElement);
    await expect(item).toHaveTextContent("Bar dip49 reps, −1 vs last time");
    await expect(item).not.toHaveTextContent("New best");
  },
};

export const FirstSession: Story = {
  args: {
    rows: [
      {
        id: "ring-row",
        name: "Ring row",
        measure: "reps",
        value: 29,
        delta: null,
        isPR: false,
      },
    ],
  },
  play: async ({ canvasElement }) => {
    await expect(items(canvasElement)[0]).toHaveTextContent(
      "Ring row29 repsFirst session",
    );
  },
};
