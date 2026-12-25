import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import TextInput from "./TextInput.vue";

// The visible label comes from FormField; these stories name the input with aria-label.
const meta = {
  title: "shared/ui/TextInput",
  component: TextInput,
  render: (args) => ({
    components: { TextInput },
    setup: () => ({ args, value: "owner" }),
    template: `<TextInput v-bind="args" v-model="value" aria-label="Username" />`,
  }),
  args: { modelValue: "owner" },
} satisfies Meta<typeof TextInput>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Text: Story = {};
export const Password: Story = { args: { type: "password" } };
export const Search: Story = { args: { type: "search" } };
export const DateTime: Story = {
  render: (args) => ({
    components: { TextInput },
    setup: () => ({ args, value: "2026-10-30T22:30" }),
    template: `<TextInput v-bind="args" v-model="value" type="datetime-local" aria-label="Start time" />`,
  }),
};
export const EmptyDate: Story = {
  render: (args) => ({
    components: { TextInput },
    setup: () => ({ args }),
    template: `<TextInput v-bind="args" model-value="" type="date" aria-label="From" />`,
  }),
};
export const WithAction: Story = {
  args: { type: "password", action: "Show", onAction: fn() },
  play: async ({ args, canvasElement }) => {
    const frame = within(
      canvasElement.querySelector<HTMLElement>('[data-theme="light"]') ??
      canvasElement,
    );
    await userEvent.click(frame.getByRole("button", { name: "Show" }));
    await expect(args.onAction).toHaveBeenCalledOnce();
  },
};
export const Multiline: Story = {
  render: (args) => ({
    components: { TextInput },
    setup: () => ({ args, value: "Hotel gym.\nFelt strong." }),
    template: `<TextInput v-bind="args" v-model="value" multiline aria-label="Notes" />`,
  }),
};
export const Invalid: Story = { args: { invalid: true } };
export const Disabled: Story = {
  render: (args) => ({
    components: { TextInput },
    setup: () => ({ args, value: "owner" }),
    template: `<TextInput v-bind="args" v-model="value" aria-label="Username" disabled />`,
  }),
};
