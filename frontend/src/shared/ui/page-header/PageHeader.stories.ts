import type { Meta, StoryObj } from "@storybook/vue3-vite";
import AppButton from "../button/AppButton.vue";
import PageHeader from "./PageHeader.vue";

const meta = {
  title: "shared/ui/PageHeader",
  component: PageHeader,
  args: { title: "Today", eyebrow: "Sunday, December 13" },
} satisfies Meta<typeof PageHeader>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const WithMetaAndActions: Story = {
  args: {
    title: "Pull-up",
    eyebrow: "Exercises",
    meta: "Both arms · counted in reps · 13 sessions since Sep 28",
  },
  render: (args) => ({
    components: { PageHeader, AppButton },
    setup: () => ({ args }),
    template: `<PageHeader v-bind="args"><template #actions><AppButton>Edit</AppButton></template></PageHeader>`,
  }),
};

export const Compact: Story = {
  args: {
    title: "Pull-up",
    eyebrow: "Workout · target 40 reps",
    compact: true,
  },
  render: (args) => ({
    components: { PageHeader, AppButton },
    setup: () => ({ args }),
    template: `<PageHeader v-bind="args"><template #actions><AppButton small on-header>Finish</AppButton></template></PageHeader>`,
  }),
};
