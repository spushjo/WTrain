import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";
import { ref } from "vue";
import AppButton from "../button/AppButton.vue";
import AppDialog from "./AppDialog.vue";

const meta = {
  title: "shared/ui/AppDialog",
  component: AppDialog,
  args: { title: "Delete workout", closeLabel: "Cancel", open: true },
  parameters: { theme: "light" },
  render: (args) => ({
    components: { AppDialog, AppButton },
    setup: () => ({ args }),
    template: `<AppDialog v-bind="args">
      <p>Delete this workout and its sets?</p>
      <template #actions><AppButton variant="primary" large>Delete workout</AppButton><AppButton large>Cancel</AppButton></template>
    </AppDialog>`,
  }),
} satisfies Meta<typeof AppDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithActions: Story = {
  play: async ({ canvasElement }) => {
    const frame = within(canvasElement);
    const dialog = frame.getByRole("dialog", { name: "Delete workout" });
    await waitFor(() =>
      expect(dialog, "the title names the dialog").toBeVisible(),
    );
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
    template: `<AppDialog v-bind="args"><p>Delete this workout and its sets?</p></AppDialog>`,
  }),
};

export const ClosedByTheRoundButton: Story = {
  ...BodyOnly,
  render: (args) => ({
    components: { AppDialog },
    setup: () => ({ args, open: ref(true) }),
    template: `<AppDialog v-bind="args" v-model:open="open"><p>Pull-up</p></AppDialog>`,
  }),
  play: async ({ canvasElement }) => {
    const frame = within(canvasElement);
    await userEvent.click(frame.getByRole("button", { name: "Cancel" }));
    await waitFor(() =>
      expect(
        frame.queryByRole("dialog"),
        "the cross closes the dialog",
      ).toBeNull(),
    );
  },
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
