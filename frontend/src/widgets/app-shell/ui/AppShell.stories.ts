import type { Meta, StoryObj } from "@storybook/vue3-vite";
import AppShell from "./AppShell.vue";

// The preview's router shows the Today route inside the shell.
const meta = {
  title: "widgets/app-shell/AppShell",
  component: AppShell,
} satisfies Meta<typeof AppShell>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
