import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, waitFor, within } from "storybook/test";
import AppSkeleton from "./AppSkeleton.vue";

const meta = {
  title: "shared/ui/AppSkeleton",
  component: AppSkeleton,
  play: async ({ canvasElement }) => {
    await waitFor(() =>
      expect(within(canvasElement).getAllByText("Loading…")).toHaveLength(2),
    );
  },
} satisfies Meta<typeof AppSkeleton>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Block: Story = {};
export const Line: Story = { args: { variant: "line" } };
