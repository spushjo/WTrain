import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, waitFor, within } from "storybook/test";
import AppButton from "../button/AppButton.vue";
import AppDialog from "./AppDialog.vue";

const meta = {
  title: "shared/ui/AppDialog",
  component: AppDialog,
  args: { title: "Choose an exercise", closeLabel: "Close", open: true },
  parameters: { theme: "light" },
  render: (args) => ({
    components: { AppDialog, AppButton },
    setup: () => ({ args }),
    template: `<AppDialog v-bind="args">
      <p>Pull-up</p>
      <template #actions><AppButton variant="ghost">Cancel</AppButton></template>
    </AppDialog>`,
  }),
} satisfies Meta<typeof AppDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithActions: Story = {
  play: async ({ canvasElement }) => {
    const frame = within(canvasElement);
    const dialog = frame.getByRole("dialog", { name: "Choose an exercise" });
    // The dialog fades in, so it is visible a frame after it opens.
    await waitFor(() =>
      expect(dialog, "the title names the dialog").toBeVisible(),
    );
    await expect(
      within(dialog).getByRole("button", { name: "Cancel" }),
    ).toBeVisible();
    await expect(
      within(dialog).getByRole("button", { name: "Close" }),
      "the corner button closes it",
    ).toBeVisible();
  },
};

export const WithActionsDark: Story = {
  ...WithActions,
  parameters: { theme: "dark" },
};

export const BodyOnly: Story = {
  render: (args) => ({
    components: { AppDialog },
    setup: () => ({ args }),
    template: `<AppDialog v-bind="args"><p>Pull-up</p></AppDialog>`,
  }),
};

export const BodyOnlyDark: Story = {
  ...BodyOnly,
  parameters: { theme: "dark" },
};

export const Closed: Story = {
  args: { open: false },
  parameters: { theme: undefined },
  play: async ({ canvasElement }) => {
    await expect(
      within(canvasElement).queryByRole("dialog"),
      "a closed dialog renders nothing over the page",
    ).toBeNull();
  },
};
