import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import TokenList from "./TokenList.vue";

const meta = {
  title: "pages/security/TokenList",
  component: TokenList,
  args: {
    label: "API tokens",
    empty: "No API tokens yet.",
    onAction: fn(),
    items: [
      {
        id: "019a0f3e-0000-7000-8000-000000000003",
        title: "home-assistant",
        details: ["wtr_k3d9x2qv…", "Scopes: read, write", "Never used"],
        action: "Revoke",
      },
      {
        id: "019a0f3e-0000-7000-8000-000000000002",
        title: "export-script",
        details: [
          "wtr_a1b2c3d4…",
          "Scopes: read",
          "Last used Dec 13, 11:20 AM",
        ],
        action: "Revoke",
      },
      {
        id: "019a0f3e-0000-7000-8000-000000000001",
        title: "old-laptop-backup",
        details: ["wtr_q7m2n8z1…", "Scopes: admin", "Last used Oct 2, 6:40 PM"],
        status: "Revoked",
      },
    ],
  },
} satisfies Meta<typeof TokenList>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const Tokens: Story = {
  play: async ({ args, canvasElement }) => {
    const list = light(canvasElement).getByRole("list", { name: "API tokens" });
    const revoke = within(list).getAllByRole("button", { name: "Revoke" });
    await expect(revoke, "a revoked token has no Revoke").toHaveLength(2);
    await expect(revoke[1]).toHaveAccessibleDescription("export-script");
    await userEvent.click(revoke[1]);
    await expect(args.onAction).toHaveBeenCalledWith(
      "019a0f3e-0000-7000-8000-000000000002",
    );
  },
};

export const Sessions: Story = {
  args: {
    label: "Sessions",
    empty: "No sessions.",
    items: [
      {
        id: "019a0f3d-0000-7000-8000-000000000001",
        title:
          "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Safari/537.36",
        details: ["Last seen Dec 13, 11:20 AM"],
        status: "This device",
        action: "Log out",
      },
      {
        id: "019a0f3d-0000-7000-8000-000000000002",
        title: "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)",
        details: ["Last seen Dec 12, 7:05 PM"],
        action: "Log out",
      },
    ],
  },
};

export const Busy: Story = {
  args: {
    items: meta.args.items.map((item) => ({ ...item, busy: !!item.action })),
  },
  play: async ({ canvasElement }) => {
    const [first] = light(canvasElement).getAllByRole("button", {
      name: "Revoke",
    });
    await expect(
      first,
      "a pending revoke takes no second press",
    ).toBeDisabled();
  },
};

export const Empty: Story = {
  args: { items: [] },
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByText("No API tokens yet."),
    ).toBeVisible();
  },
};
