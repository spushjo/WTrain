import type { Meta, StoryObj } from "@storybook/vue3-vite";
import AppIcon from "./AppIcon.vue";
import { iconNames } from "./iconNames";

const meta = {
  title: "shared/ui/AppIcon",
  component: AppIcon,
  args: { name: "home" },
  argTypes: { name: { control: "select", options: iconNames } },
} satisfies Meta<typeof AppIcon>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Small: Story = { args: { name: "tick", size: 16 } };
export const All: Story = {
  render: () => ({
    components: { AppIcon },
    setup: () => ({ iconNames }),
    template: `<AppIcon v-for="name in iconNames" :key="name" :name="name" />`,
  }),
};
