import type { Meta, StoryObj } from "@storybook/vue3-vite";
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
export const Invalid: Story = { args: { invalid: true } };
export const Disabled: Story = {
  render: (args) => ({
    components: { TextInput },
    setup: () => ({ args, value: "owner" }),
    template: `<TextInput v-bind="args" v-model="value" aria-label="Username" disabled />`,
  }),
};
