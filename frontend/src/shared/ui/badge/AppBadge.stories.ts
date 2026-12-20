import type { Meta, StoryObj } from "@storybook/vue3-vite";
import AppBadge from "./AppBadge.vue";

const meta = {
  title: "shared/ui/AppBadge",
  component: AppBadge,
  render: (args) => ({
    components: { AppBadge },
    setup: () => ({ args }),
    template: `<AppBadge v-bind="args">{{ args.variant }}</AppBadge>`,
  }),
} satisfies Meta<typeof AppBadge>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Neutral: Story = { args: { variant: "neutral" } };
export const PersonalRecord: Story = { args: { variant: "pr" } };
export const Tentative: Story = { args: { variant: "tentative" } };
export const Established: Story = { args: { variant: "established" } };
export const Next: Story = { args: { variant: "next" } };
export const WithIcon: Story = {
  args: { variant: "pr", icon: "new-best" },
};
