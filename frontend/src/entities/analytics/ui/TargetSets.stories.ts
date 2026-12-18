import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import reference from "../../../../../tools/reference/expected/reference.json";
import TargetSets from "./TargetSets.vue";

const meta = {
  title: "entities/analytics/TargetSets",
  component: TargetSets,
  args: {
    targets: reference.analytics.dashboard.next_session.per_set,
    measure: "reps",
  },
} satisfies Meta<typeof TargetSets>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const Reps: Story = {
  play: async ({ canvasElement }) => {
    const list = light(canvasElement).getByRole("list", {
      name: "Target per set",
    });
    await expect(within(list).getAllByRole("listitem")[0]).toHaveTextContent(
      "Set 18",
    );
  },
};

export const Timed: Story = {
  args: { targets: [55, 55, 55], measure: "time" },
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getAllByRole("listitem")[0],
      "seconds read as m:ss",
    ).toHaveTextContent("Set 10:55");
  },
};
