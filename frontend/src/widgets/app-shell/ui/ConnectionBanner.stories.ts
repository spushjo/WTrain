import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import type { Connection, OutboxEntry, OutboxStatus } from "@/shared/api";
import ConnectionBanner from "./ConnectionBanner.vue";

function entries(n: number): OutboxEntry[] {
  return Array.from({ length: n }, (_, i) => ({
    seq: i + 1,
    method: "PUT",
    path: `sets/${i}`,
    body: {},
    origin: "/workouts/w1/log",
  }));
}

function status(
  connection: Connection,
  pending: number,
  failed = 0,
): OutboxStatus {
  return { connection, pending: entries(pending), failed: entries(failed) };
}

const meta = {
  title: "widgets/app-shell/ConnectionBanner",
  component: ConnectionBanner,
  args: { status: status("offline", 2) },
} satisfies Meta<typeof ConnectionBanner>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

// The mockup's offline banner (docs/mockups/pages/3c-log--banner-offline-390-light.html).
export const Offline: Story = {
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByText(
        "Offline — 2 sets waiting to sync. Keep logging; nothing is lost.",
      ),
    ).toBeVisible();
  },
};

export const Syncing: Story = {
  args: { status: status("syncing", 2) },
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByText("Syncing 2 sets…"),
    ).toBeVisible();
  },
};

export const Failed: Story = {
  args: { status: status("online", 0, 1) },
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByRole("link", { name: "Review" }),
    ).toBeVisible();
  },
};

export const SignedOut: Story = {
  args: { status: status("signed_out", 2) },
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByRole("link", {
        name: "Signed out — log in again to sync 2 sets. Nothing is lost.",
      }),
    ).toBeVisible();
  },
};

// Online with nothing refused: no banner at all.
export const Online: Story = {
  args: { status: status("online", 0) },
  play: async ({ canvasElement }) => {
    await expect(
      canvasElement.querySelector(".connection-banner"),
    ).not.toBeInTheDocument();
  },
};
