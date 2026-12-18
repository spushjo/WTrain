import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ApiError } from "@/shared/api";
import ErrorState from "./ErrorState.vue";

const meta = {
  title: "shared/ui/ErrorState",
  component: ErrorState,
  args: { error: new ApiError(500, "internal", "api.error.internal") },
} satisfies Meta<typeof ErrorState>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Retrying: Story = { args: { busy: true } };
// Offline without a cached answer (05, "Screens"); fetch rejects with a TypeError.
export const Offline: Story = {
  args: { error: new TypeError("Failed to fetch") },
};
