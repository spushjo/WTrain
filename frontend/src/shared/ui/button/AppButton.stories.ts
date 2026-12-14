import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import AppButton from "./AppButton.vue";

const meta = {
  title: "shared/ui/AppButton",
  component: AppButton,
  render: (args) => ({
    components: { AppButton },
    setup: () => ({ args }),
    template: `<AppButton v-bind="args">Log set 3 · 8 reps</AppButton>`,
  }),
} satisfies Meta<typeof AppButton>;

export default meta;
type Story = StoryObj<typeof meta>;

const lightButton = (canvas: HTMLElement) =>
  within(
    canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas,
  ).getByRole("button");

export const Primary: Story = { args: { variant: "primary" } };
export const Secondary: Story = { args: { variant: "secondary" } };
export const Ghost: Story = { args: { variant: "ghost" } };
export const Large: Story = { args: { variant: "primary", large: true } };
export const Block: Story = {
  args: { variant: "primary", large: true, block: true },
};

export const Busy: Story = {
  args: { variant: "primary", busy: true },
  play: async ({ canvasElement }) => {
    const button = lightButton(canvasElement);
    await expect(
      button,
      "a busy button must not accept a second press",
    ).toBeDisabled();
    await expect(button).toHaveAttribute("aria-busy", "true");
  },
};

export const Disabled: Story = {
  args: { variant: "secondary", disabled: true },
  play: async ({ canvasElement }) => {
    await expect(lightButton(canvasElement)).toBeDisabled();
  },
};
