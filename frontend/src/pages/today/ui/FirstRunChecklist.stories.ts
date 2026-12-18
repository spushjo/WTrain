import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import FirstRunChecklist from "./FirstRunChecklist.vue";

const meta = {
  title: "pages/today/FirstRunChecklist",
  component: FirstRunChecklist,
  args: { hasExercises: false, onStart: fn() },
} satisfies Meta<typeof FirstRunChecklist>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const NoExercises: Story = {
  play: async ({ canvasElement }) => {
    const canvas = light(canvasElement);
    await expect(
      canvas.getByRole("link", { name: "Add an exercise" }),
    ).toHaveAccessibleDescription("To do");
    await expect(
      canvas.getByRole("button", { name: "Log your first workout" }),
      "nothing to log until an exercise exists",
    ).toBeDisabled();
  },
};

export const WithAnExercise: Story = {
  args: { hasExercises: true },
  play: async ({ canvasElement, args }) => {
    const canvas = light(canvasElement);
    await expect(
      canvas.getByRole("link", { name: "Add an exercise" }),
    ).toHaveAccessibleDescription("Done");
    await userEvent.click(
      canvas.getByRole("button", { name: "Log your first workout" }),
    );
    await expect(args.onStart, "the row opens the picker").toHaveBeenCalled();
  },
};
