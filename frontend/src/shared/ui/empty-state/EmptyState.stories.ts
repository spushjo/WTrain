import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import AppButton from "../button/AppButton.vue";
import EmptyState from "./EmptyState.vue";

const meta = {
  title: "shared/ui/EmptyState",
  component: EmptyState,
  args: { message: "No exercises yet." },
  render: (args) => ({
    components: { EmptyState, AppButton },
    setup: () => ({ args }),
    template: `<EmptyState v-bind="args">
      <AppButton variant="primary" :to="{ name: 'exercises' }">New exercise</AppButton>
    </EmptyState>`,
  }),
} satisfies Meta<typeof EmptyState>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithAction: Story = {
  play: async ({ canvasElement }) => {
    const frame = within(
      canvasElement.querySelector<HTMLElement>('[data-theme="light"]') ??
        canvasElement,
    );
    await expect(frame.getByText("No exercises yet.")).toBeVisible();
    await expect(
      frame.getByRole("link", { name: "New exercise" }),
      "the empty state offers its action",
    ).toBeVisible();
  },
};

export const MessageOnly: Story = {
  args: { message: "No sessions yet" },
  render: (args) => ({
    components: { EmptyState },
    setup: () => ({ args }),
    template: `<EmptyState v-bind="args" />`,
  }),
};
