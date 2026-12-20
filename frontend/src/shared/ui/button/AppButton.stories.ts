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

// A file to download, such as "Download all sets (CSV)" (05, "Settings, Security, Data").
export const Download: Story = {
  args: { variant: "secondary", href: "api/v1/export/sets.csv" },
  render: (args) => ({
    components: { AppButton },
    setup: () => ({ args }),
    template: `<AppButton v-bind="args" download>Log set 3 · 8 reps</AppButton>`,
  }),
  play: async ({ canvasElement }) => {
    const link = within(
      canvasElement.querySelector<HTMLElement>('[data-theme="light"]') ??
      canvasElement,
    ).getByRole("link", { name: "Log set 3 · 8 reps" });
    await expect(
      link,
      "a button with a URL must be a link to it",
    ).toHaveAttribute("href", "api/v1/export/sets.csv");
    await expect(link).toHaveAttribute("download");
  },
};

// A navigation action that looks like a button, such as "New exercise" (05, "Exercises").
export const Link: Story = {
  args: { variant: "primary", to: { name: "exercises" } },
  play: async ({ canvasElement }) => {
    const frame = within(
      canvasElement.querySelector<HTMLElement>('[data-theme="light"]') ??
      canvasElement,
    );
    await expect(
      frame.getByRole("link", { name: "Log set 3 · 8 reps" }),
      "a button with a destination must be a link to it",
    ).toHaveAttribute("href", "/exercises");
  },
};
export const Minimal: Story = { args: { variant: "minimal" } };
export const Danger: Story = { args: { variant: "danger" } };
export const Small: Story = { args: { variant: "secondary", small: true } };

// Round, icon only: the caller names it (aria-label).
export const IconOnly: Story = {
  args: { variant: "secondary", icon: true },
  render: (args) => ({
    components: { AppButton },
    setup: () => ({ args }),
    template: `<AppButton v-bind="args" aria-label="Download">
      <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2.3" stroke-linecap="round" aria-hidden="true"><path d="M12 4v11" /><path d="M7.5 10.5 12 15l4.5-4.5" /></svg>
    </AppButton>`,
  }),
  play: async ({ canvasElement }) => {
    await expect(lightButton(canvasElement)).toHaveAccessibleName("Download");
  },
};
