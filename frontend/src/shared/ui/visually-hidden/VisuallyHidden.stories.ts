import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import VisuallyHidden from "./VisuallyHidden.vue";

const meta = {
  title: "shared/ui/VisuallyHidden",
  component: VisuallyHidden,
  render: () => ({
    components: { VisuallyHidden },
    template: `<p>Set 1: 8 reps <VisuallyHidden>Saved</VisuallyHidden></p>`,
  }),
} satisfies Meta<typeof VisuallyHidden>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  play: async ({ canvasElement }) => {
    const hidden = within(canvasElement).getAllByText("Saved")[0];
    await expect(
      hidden,
      "screen-reader text must stay in the accessibility tree",
    ).toBeInTheDocument();
    await expect(
      hidden.getBoundingClientRect().width,
      "screen-reader text must not take visible space",
    ).toBeLessThanOrEqual(1);
  },
};
