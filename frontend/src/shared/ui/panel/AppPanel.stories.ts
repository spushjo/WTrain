import type { Meta, StoryObj } from "@storybook/vue3-vite";
import AppButton from "../button/AppButton.vue";
import AppPanel from "./AppPanel.vue";

const meta = {
  title: "shared/ui/AppPanel",
  component: AppPanel,
  args: { title: "Since last trained" },
  render: (args) => ({
    components: { AppPanel },
    setup: () => ({ args }),
    template: `<AppPanel v-bind="args"><p>Pull-up, 9 days ago.</p></AppPanel>`,
  }),
} satisfies Meta<typeof AppPanel>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const WithMeta: Story = {
  args: { title: "Next: Pull-up", meta: "9 days since last time" },
};

export const WithLink: Story = {
  render: (args) => ({
    components: { AppPanel },
    setup: () => ({ args }),
    template: `<AppPanel v-bind="args">
      <template #link><a href="#sessions">Show as table</a></template>
      <p>Session totals.</p>
    </AppPanel>`,
  }),
  args: { title: "Session totals" },
};

export const Hero: Story = {
  render: (args) => ({
    components: { AppPanel, AppButton },
    setup: () => ({ args }),
    template: `<AppPanel v-bind="args">
      <p>Target: 40 reps in 5 sets.</p>
      <template #footer>
        <AppButton variant="primary" large>Start Pull-up</AppButton>
        <AppButton>Pick another</AppButton>
      </template>
    </AppPanel>`,
  }),
  args: { title: "Next: Pull-up", meta: "9 days since last time", hero: true },
};

export const Flush: Story = { args: { title: "Breaks", flush: true } };
export const Joined: Story = { args: { joined: true } };
export const Aside: Story = { args: { title: "What changed", aside: true } };
export const Untitled: Story = { args: { title: undefined } };
