import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import ChartLegend from "./ChartLegend.vue";

const meta = {
  title: "pages/exercise-progress/ChartLegend",
  component: ChartLegend,
  args: { skipped: 0 },
} satisfies Meta<typeof ChartLegend>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const NothingSkipped: Story = {
  play: async ({ canvasElement }) => {
    await expect(light(canvasElement).queryByText(/left out/)).toBeNull();
  },
};

export const SomeSkipped: Story = {
  args: { skipped: 2 },
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByText(
        "2 sessions without a total are left out.",
      ),
    ).toBeVisible();
  },
};
