import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, within } from "storybook/test";
import { ref } from "vue";
import NumberStepper from "./NumberStepper.vue";

const meta = {
  title: "shared/ui/NumberStepper",
  component: NumberStepper,
  args: {
    modelValue: 8,
    label: "Set 3 reps",
    target: "Last time 39 in total",
    unit: "reps",
    decrementLabel: "One rep fewer",
    incrementLabel: "One rep more",
  },
  render: (args) => ({
    components: { NumberStepper },
    setup: () => ({ args, value: ref(args.modelValue) }),
    template: `<NumberStepper v-bind="args" v-model="value" :value-text="value + ' reps'" />`,
  }),
} satisfies Meta<typeof NumberStepper>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const Default: Story = {
  play: async ({ canvasElement }) => {
    const frame = light(canvasElement);
    const value = frame.getByRole("spinbutton", { name: "Set 3 reps" });
    await expect(value).toHaveAccessibleDescription("Last time 39 in total");
    await userEvent.click(frame.getByRole("button", { name: "One rep fewer" }));
    await userEvent.click(frame.getByRole("button", { name: "One rep fewer" }));
    await expect(
      value,
      "two presses of minus from 8 must give 6",
    ).toHaveAttribute("aria-valuenow", "6");
  },
};

export const AtMinimum: Story = {
  args: { modelValue: 0 },
  play: async ({ canvasElement }) => {
    const frame = light(canvasElement);
    await userEvent.click(frame.getByRole("button", { name: "One rep fewer" }));
    await expect(
      frame.getByRole("spinbutton"),
      "minus at the minimum must not go below it",
    ).toHaveAttribute("aria-valuenow", "0");
  },
};

export const Compact: Story = {
  args: {
    compact: true,
    label: "Set 3",
    spokenLabel: "Pull-up set 3 reps",
    target: undefined,
  },
  play: async ({ canvasElement }) => {
    const frame = light(canvasElement);
    await expect(
      frame.getByRole("spinbutton", { name: "Pull-up set 3 reps" }),
      "a short label still names the whole set to a screen reader",
    ).toBeVisible();
  },
};

// A value shown in its own format (the exercise form's rest), while aria-valuenow stays the number.
export const Duration: Story = {
  args: {
    modelValue: 120,
    label: "Rest between sets",
    target: undefined,
    unit: "min",
    step: 15,
    max: 900,
    decrementLabel: "15 seconds less",
    incrementLabel: "15 seconds more",
  },
  render: (args) => ({
    components: { NumberStepper },
    setup: () => ({ args, value: ref(args.modelValue) }),
    template: `<NumberStepper v-bind="args" v-model="value"
      :display="Math.floor(value / 60) + ':' + String(value % 60).padStart(2, '0')" />`,
  }),
  play: async ({ canvasElement }) => {
    const frame = light(canvasElement);
    await userEvent.click(
      frame.getByRole("button", { name: "15 seconds more" }),
    );
    const value = frame.getByRole("spinbutton", { name: "Rest between sets" });
    await expect(value, "the display, not the raw seconds").toHaveTextContent(
      "2:15min",
    );
    await expect(value).toHaveAttribute("aria-valuenow", "135");
  },
};
