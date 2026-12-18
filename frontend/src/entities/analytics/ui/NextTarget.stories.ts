import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import { NextSessionSchema } from "@/shared/api";
import reference from "../../../../../tools/reference/expected/reference.json";
import NextTarget from "./NextTarget.vue";

const next = NextSessionSchema.parse(
  reference.analytics.dashboard.next_session,
);

const meta = {
  title: "entities/analytics/NextTarget",
  component: NextTarget,
  args: { next, measure: "reps" },
} satisfies Meta<typeof NextTarget>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const Reps: Story = {
  play: async ({ canvasElement }) => {
    const canvas = light(canvasElement);
    await expect(canvas.getByText("reps in 5 sets")).toBeVisible();
    await expect(
      canvas.getByText(`Last time ${next.last_value}. One more rep than that.`),
    ).toBeVisible();
  },
};

export const Hero: Story = { args: { hero: true } };

// A re-entry after a long break repeats Plank's last 160 s (03-analytics.md, NS-2).
export const TimedReentry: Story = {
  args: {
    measure: "time",
    next: {
      ...next,
      last_value: 160,
      target_total: 160,
      per_set: [54, 53, 53],
      reason_key: "ns.reason.reentry",
    },
  },
  play: async ({ canvasElement }) => {
    const canvas = light(canvasElement);
    await expect(canvas.getByText("seconds in 3 sets")).toBeVisible();
    await expect(
      canvas.getByText("Last time 2:40. It has been a while, so repeat it."),
    ).toBeVisible();
  },
};
