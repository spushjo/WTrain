import type { Meta, StoryObj } from "@storybook/vue3-vite";
import AppButton from "../button/AppButton.vue";
import ActionBar from "./ActionBar.vue";

const meta = {
  title: "shared/ui/ActionBar",
  component: ActionBar,
  render: () => ({
    components: { ActionBar, AppButton },
    template: `<ActionBar><AppButton variant="primary" large block>Log set 3 · 8 reps</AppButton></ActionBar>`,
  }),
} satisfies Meta<typeof ActionBar>;

export default meta;
type Story = StoryObj<typeof meta>;

export const PrimaryOnly: Story = {};

export const WithSecondary: Story = {
  render: () => ({
    components: { ActionBar, AppButton },
    template: `<ActionBar>
      <AppButton variant="primary" large block>Finish Pull-up</AppButton>
      <template #secondary><AppButton block>Add another set</AppButton></template>
    </ActionBar>`,
  }),
};

// Exercise progress: the pill floats above the tab bar under 925 px.
export const AboveTabbar: Story = {
  render: () => ({
    components: { ActionBar, AppButton },
    template: `<ActionBar above-tabbar>
      <template #secondary>
        <AppButton large>Show as table</AppButton>
        <AppButton large aria-label="Edit Pull-up">Edit</AppButton>
      </template>
    </ActionBar>`,
  }),
};
