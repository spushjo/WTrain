import type { Meta, StoryObj } from "@storybook/vue3-vite";
import ChartLegend from "./ChartLegend.vue";

const meta = {
  title: "pages/exercise-progress/ChartLegend",
  component: ChartLegend,
  args: { skipped: 0 },
} satisfies Meta<typeof ChartLegend>;

export default meta;
type Story = StoryObj<typeof meta>;

export const NothingSkipped: Story = {};

export const SomeSkipped: Story = { args: { skipped: 2 } };
