import type { Meta, StoryObj } from "@storybook/vue3-vite";
import ErrorState from "./ErrorState.vue";

const meta = {
  title: "shared/ui/ErrorState",
  component: ErrorState,
  args: { message: "Something went wrong on the server." },
} satisfies Meta<typeof ErrorState>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Retrying: Story = { args: { busy: true } };
