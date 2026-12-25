import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import AppButton from "../button/AppButton.vue";
import RowList, { type RowListItem } from "./RowList.vue";

const tokens: RowListItem[] = [
  {
    id: "home",
    name: "home-assistant",
    details: ["wtr_k3d9x2qv…", "Scopes: read, write", "Never used"],
  },
  {
    id: "laptop",
    name: "old-laptop-backup",
    badge: "Revoked",
    details: ["wtr_q7m2n8z1…", "Scopes: admin", "Last used Oct 2, 6:40 PM"],
  },
];

interface Args {
  label: string;
  items: RowListItem[];
  stacked: boolean;
  action: string;
}

const meta: Meta<Args> = {
  title: "shared/ui/RowList",
  args: { label: "API tokens", items: tokens, stacked: false, action: "Revoke" },
  render: ({ action, ...args }) => ({
    components: { AppButton, RowList },
    setup: () => ({ action, args }),
    template: `<RowList v-bind="args">
      <template #action="{ item, describedBy }">
        <AppButton v-if="!item.badge" :small="!args.stacked" :aria-describedby="describedBy">{{ action }}</AppButton>
      </template>
    </RowList>`,
  }),
};

export default meta;
type Story = StoryObj<Args>;

export const Default: Story = {
  play: async ({ canvasElement }) => {
    const frame = within(
      canvasElement.querySelector<HTMLElement>('[data-theme="light"]') ??
      canvasElement,
    );
    await expect(
      frame.getByRole("button", { name: "Revoke" }),
      "a row's action says which row it belongs to",
    ).toHaveAccessibleDescription("home-assistant");
  },
};

export const Links: Story = {
  args: {
    label: "Exercises",
    action: "Edit",
    items: [
      {
        id: "pull-up",
        name: "Pull-up",
        to: { name: "exercise", params: { id: "pull-up" } },
        details: ["Both sides, counted in reps", "44 sessions · 9 days since"],
      },
    ],
  },
};

export const LongNames: Story = {
  args: {
    label: "Sessions",
    action: "Log out",
    items: [
      {
        id: "phone",
        name: "Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.1 Mobile/15E148 Safari/604.1",
        detailBadge: "This device",
        details: ["Last seen Dec 13, 11:20 AM"],
      },
    ],
  },
};

export const Stacked: Story = {
  args: {
    label: "Backup",
    action: "Download backup",
    stacked: true,
    items: [
      {
        id: "backup",
        name: "A copy of the whole database, to restore this WTrain or move it to another machine.",
      },
    ],
  },
};
