import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import NavBar from "./NavBar.vue";

const meta = {
  title: "widgets/app-shell/NavBar",
  component: NavBar,
  args: { active: "today" },
  parameters: {
    viewport: {
      options: {
        phone: {
          name: "Phone",
          styles: { width: "390px", height: "844px" },
          type: "mobile",
        },
        desktop: {
          name: "Desktop",
          styles: { width: "1280px", height: "800px" },
          type: "desktop",
        },
      },
    },
  },
} satisfies Meta<typeof NavBar>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

function marks(name: string): Story["play"] {
  return async ({ canvasElement }) => {
    const nav = light(canvasElement).getByRole("navigation", { name: "Main" });
    await expect(
      within(nav).getByRole("link", { current: "page" }),
      "exactly the current destination is marked",
    ).toHaveAccessibleName(name);
  };
}

// The layout follows the frame's width (the shell container), not the window: 390 px here.
export const Phone: Story = {
  globals: { viewport: { value: "phone" } },
  play: async ({ canvasElement }) => {
    const nav = light(canvasElement).getByRole("navigation", { name: "Main" });
    await expect(
      getComputedStyle(nav).position,
      "under 925 px the tab bar floats at the bottom",
    ).toBe("fixed");
  },
};
// One 1280 px frame: from 925 px the bar is a list in the shell's first column, with labels.
export const Desktop: Story = {
  globals: { viewport: { value: "desktop" } },
  parameters: { ...meta.parameters, theme: "light" },
  play: async ({ canvasElement }) => {
    const nav = within(canvasElement).getByRole("navigation", { name: "Main" });
    await expect(
      getComputedStyle(nav).position,
      "from 925 px the bar sits in the page flow",
    ).toBe("static");
    await expect(
      within(nav).getByText("Today"),
      "the destinations show their labels",
    ).toBeVisible();
  },
};
export const Today: Story = { play: marks("Today") };
export const History: Story = {
  args: { active: "history" },
  play: marks("History"),
};
export const Exercises: Story = {
  args: { active: "exercises" },
  play: marks("Exercises"),
};
export const Settings: Story = {
  args: { active: "settings" },
  play: marks("Settings"),
};
