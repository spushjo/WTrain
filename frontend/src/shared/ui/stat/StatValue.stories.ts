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
export const Words: Story = {
  args: {
    label: "Typical change",
    value: "Not enough data",
    unit: undefined,
    delta: "Needs 6 sessions over 3 weeks",
    text: true,
  },
};
export const Aside: Story = {
  args: { label: "Target", value: 40, unit: "reps in 5 sets", aside: true },
};
export const Hero: Story = {
  args: {
    label: "Target",
    value: 40,
    unit: "reps in 5 sets",
    delta: "One more than last time (39).",
    hero: true,
  },
};
