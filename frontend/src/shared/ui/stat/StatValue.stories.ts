import type { Meta, StoryObj } from "@storybook/vue3-vite";
import StatValue from "./StatValue.vue";

const meta = {
  title: "shared/ui/StatValue",
  component: StatValue,
  args: { label: "Best session", value: 39, unit: "reps", delta: "Dec 4" },
} satisfies Meta<typeof StatValue>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const WithoutUnit: Story = {
  args: { label: "Days since", value: 9, unit: undefined },
};
export const Positive: Story = {
  args: { label: "Last session", delta: "+2 vs previous", trend: "positive" },
};
export const Negative: Story = {
  args: {
    label: "Last session",
    value: 37,
    delta: "−1 vs previous",
    trend: "negative",
  },
};
export const Hero: Story = {
  args: {
    label: "Target",
    value: 40,
    unit: "reps in 5 sets",
    delta: undefined,
    hero: true,
  },
};
