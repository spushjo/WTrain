import type { Meta, StoryObj } from "@storybook/vue3-vite";
import LinkList from "./LinkList.vue";

const meta = {
  title: "pages/settings/LinkList",
  component: LinkList,
  args: {
    items: [
      { to: "/settings/security", label: "Sessions and API tokens" },
      { to: "/settings/data", label: "Download your data" },
    ],
  },
} satisfies Meta<typeof LinkList>;

export default meta;

export const Default: StoryObj<typeof meta> = {};
