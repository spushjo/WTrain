import type { Meta, StoryObj } from "@storybook/vue3-vite";
import AppBadge from "./AppBadge.vue";

const meta = {
  title: "shared/ui/AppBadge",
  component: AppBadge,
  render: (args) => ({
    components: { AppBadge },
    setup: () => ({ args }),
    template: `<AppBadge v-bind="args">{{ args.pr ? 'New best' : 'Archived' }}</AppBadge>`,
  }),
} satisfies Meta<typeof AppBadge>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const PersonalRecord: Story = { args: { pr: true } };
