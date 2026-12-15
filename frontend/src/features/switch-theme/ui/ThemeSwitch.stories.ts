import type { Meta, StoryObj } from "@storybook/vue3-vite";
import ThemeSwitch from "./ThemeSwitch.vue";

const meta = {
  title: "features/switch-theme/ThemeSwitch",
  component: ThemeSwitch,
  render: (args) => ({
    components: { ThemeSwitch },
    setup: () => ({ value: args.modelValue }),
    template: `<ThemeSwitch v-model="value" />`,
  }),
} satisfies Meta<typeof ThemeSwitch>;

export default meta;
type Story = StoryObj<typeof meta>;

export const System: Story = { args: { modelValue: "system" } };
export const Light: Story = { args: { modelValue: "light" } };
export const Dark: Story = { args: { modelValue: "dark" } };
