import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, within } from "storybook/test";
import { ref } from "vue";
import SegmentedControl from "./SegmentedControl.vue";

const meta = {
  title: "shared/ui/SegmentedControl",
  component: SegmentedControl,
  args: {
    legend: "Reps left in the tank (optional)",
    modelValue: "skip",
    tight: true,
    options: [
      { value: "skip", label: "Skip" },
      { value: "0", label: "0" },
      { value: "1", label: "1" },
      { value: "2", label: "2" },
      { value: "3", label: "3" },
      { value: "4", label: "4+" },
    ],
  },
  render: (args) => ({
    components: { SegmentedControl },
    setup: () => ({ args, value: ref(args.modelValue) }),
    template: `<SegmentedControl v-bind="args" v-model="value" />`,
  }),
} satisfies Meta<typeof SegmentedControl>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Tight: Story = {
  play: async ({ canvasElement }) => {
    const frame = within(
      canvasElement.querySelector<HTMLElement>('[data-theme="light"]') ??
      canvasElement,
    );
    const group = frame.getByRole("radiogroup", {
      name: "Reps left in the tank (optional)",
    });
    await userEvent.click(within(group).getByRole("radio", { name: "2" }));
    await expect(within(group).getByRole("radio", { name: "2" })).toBeChecked();
    await expect(
      within(group).getByRole("radio", { name: "Skip" }),
    ).not.toBeChecked();
  },
};

export const TwoOptions: Story = {
  args: {
    legend: "Units",
    tight: false,
    modelValue: "kg",
    options: [
      { value: "kg", label: "Kilograms" },
      { value: "lb", label: "Pounds" },
    ],
  },
};

export const Locked: Story = {
  args: {
    legend: "What do you count?",
    tight: false,
    modelValue: "reps",
    locked: "Can't change once you have logged sets.",
    options: [
      { value: "reps", label: "Reps" },
      { value: "time", label: "Time" },
    ],
  },
};

export const LongNames: Story = {
  args: {
    legend: "Exercise",
    tight: false,
    modelValue: "a",
    options: [
      { value: "a", label: "Bulgarian split squat with the rear foot on a bench" },
      { value: "b", label: "Pull-up" },
    ],
  },
};
