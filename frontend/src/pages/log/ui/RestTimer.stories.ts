import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import RestTimer from "./RestTimer.vue";

const meta = {
  title: "pages/log/RestTimer",
  component: RestTimer,
  args: { afterSet: 2, remaining: 72, done: false, onAdd: fn(), onSkip: fn() },
} satisfies Meta<typeof RestTimer>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

// The mockup's moment: 1:12 left after set 2 (05, "Log session").
export const Running: Story = {
  play: async ({ canvasElement, args }) => {
    const timer = light(canvasElement).getByRole("timer", {
      name: "Rest after set 2",
    });
    await expect(timer).toHaveTextContent("1:12");
    await expect(
      timer,
      "the time is not read out every second",
    ).toHaveAttribute("aria-live", "off");
    await userEvent.click(within(timer).getByRole("button", { name: "+30 s" }));
    await expect(args.onAdd).toHaveBeenCalledOnce();
    await userEvent.click(within(timer).getByRole("button", { name: "Skip" }));
    await expect(args.onSkip).toHaveBeenCalledOnce();
  },
};

export const Done: Story = {
  args: { remaining: 0, done: true },
  play: async ({ canvasElement, args }) => {
    const timer = light(canvasElement).getByRole("timer", {
      name: "Rest after set 2",
    });
    await expect(timer).toHaveTextContent("Rest over");
    await userEvent.click(within(timer).getByRole("button", { name: "Close" }));
    await expect(args.onSkip).toHaveBeenCalledOnce();
  },
};
