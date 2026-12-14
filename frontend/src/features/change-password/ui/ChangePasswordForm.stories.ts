import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, within } from "storybook/test";
import ChangePasswordForm from "./ChangePasswordForm.vue";

const meta = {
  title: "features/change-password/ChangePasswordForm",
  component: ChangePasswordForm,
  args: { submitLabel: "Continue" },
} satisfies Meta<typeof ChangePasswordForm>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const Default: Story = {
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByLabelText("New password"),
      "the length rule shows as a hint before any error",
    ).toHaveAccessibleDescription(
      "At least 12 characters. A short sentence works well.",
    );
  },
};

// Both themes submit a short, mismatched password, so axe checks the error state in each.
export const Invalid: Story = {
  play: async ({ canvasElement }) => {
    for (const theme of canvasElement.querySelectorAll<HTMLElement>(
      "[data-theme]",
    )) {
      const form = within(theme);
      await userEvent.type(form.getByLabelText("New password"), "short");
      await userEvent.type(
        form.getByLabelText("Confirm new password"),
        "shorter",
      );
      await userEvent.click(form.getByRole("button", { name: "Continue" }));
    }
    await expect(
      light(canvasElement).getByLabelText("Confirm new password"),
    ).toHaveAccessibleDescription("The new passwords don't match.");
    await expect(light(canvasElement).getByRole("alert")).toHaveTextContent(
      "Some fields need attention.",
    );
  },
};
