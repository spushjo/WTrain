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

export const Default: Story = {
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
    modelValue: "kg",
    options: [
      { value: "kg", label: "Kilograms" },
      { value: "lb", label: "Pounds" },
    ],
  },
};

// The RIR row of the Log screen: a track of connected segments.
export const Track: Story = { args: { track: true } };

// A choice that is fixed once sets exist, with the reason beside it.
export const DisabledWithHint: Story = {
  args: {
    legend: "How is it done?",
    modelValue: "bilateral",
    options: [
      { value: "bilateral", label: "Both sides together" },
      { value: "unilateral", label: "One side at a time" },
    ],
    disabled: true,
    hint: "Can't change once you have logged sets.",
  },
  play: async ({ canvasElement }) => {
    const frame = within(
      canvasElement.querySelector<HTMLElement>('[data-theme="light"]') ??
      canvasElement,
    );
    await expect(
      frame.getByRole("radio", { name: "One side at a time" }),
    ).toBeDisabled();
  },
};
