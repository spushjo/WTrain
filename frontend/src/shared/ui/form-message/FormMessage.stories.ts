import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, waitFor, within } from "storybook/test";
import FormMessage from "./FormMessage.vue";

const meta = {
  title: "shared/ui/FormMessage",
  component: FormMessage,
  render: (args) => ({
    components: { FormMessage },
    setup: () => ({ args }),
    template: `<FormMessage v-bind="args">That username and password don't match.</FormMessage>`,
  }),
} satisfies Meta<typeof FormMessage>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const Error: Story = {
  args: { variant: "error" },
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByRole("alert"),
      "a blocking form error is announced assertively",
    ).toHaveTextContent("That username and password don't match.");
  },
};

export const Success: Story = {
  args: { variant: "success" },
  play: async ({ canvasElement }) => {
    await waitFor(() =>
      expect(light(canvasElement).getByRole("status")).toBeVisible(),
    );
  },
};
