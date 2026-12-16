import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import SetList from "./SetList.vue";

const meta = {
  title: "pages/log/SetList",
  component: SetList,
  args: {
    onSelect: fn(),
    rows: [
      { position: 0, reps: 8, status: "saved" },
      { position: 1, reps: 8, status: "pending" },
      { position: 2, reps: null, status: "current" },
      { position: 3, reps: null, status: "upcoming" },
      { position: 4, reps: null, status: "upcoming" },
    ],
  },
} satisfies Meta<typeof SetList>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

// Every row state at once: saved, waiting to sync, now and upcoming (05, "Log session").
export const Logging: Story = {
  play: async ({ canvasElement, args }) => {
    const list = light(canvasElement).getByRole("list", { name: "Sets" });
    const rows = within(list).getAllByRole("listitem");
    await expect(rows[0], "status is text, not colour alone").toHaveTextContent(
      "Set 18repsSaved",
    );
    await expect(rows[1]).toHaveTextContent("Set 28repsWaiting to sync");
    await expect(rows[2]).toHaveAttribute("aria-current", "step");
    await userEvent.click(within(list).getByRole("button", { name: /^Set 1/ }));
    await expect(
      args.onSelect,
      "a logged set opens for correction",
    ).toHaveBeenCalledWith(0);
    await expect(
      within(list).getAllByRole("button"),
      "only logged sets can be tapped",
    ).toHaveLength(2);
  },
};

export const FirstSet: Story = {
  args: {
    rows: [0, 1, 2, 3, 4].map((position) => ({
      position,
      reps: null,
      status: position === 0 ? "current" : "upcoming",
    })),
  },
};

export const AllLogged: Story = {
  args: {
    rows: [
      ...[0, 1, 2, 3, 4].map((position) => ({
        position,
        reps: 8 - Math.floor(position / 2),
        status: "saved" as const,
      })),
      { position: 5, reps: null, status: "current" },
    ],
  },
};

// Opened with a prefill: every set not yet logged shows its target, upcoming ones in muted weight.
export const Prefilled: Story = {
  args: {
    rows: [8, 8, 8, 8, 8].map((reps, position) => ({
      position,
      reps,
      status: position === 0 ? "current" : "upcoming",
    })),
  },
  play: async ({ canvasElement }) => {
    const list = light(canvasElement).getByRole("list", { name: "Sets" });
    const rows = within(list).getAllByRole("listitem");
    await expect(rows[0]).toHaveTextContent("Set 18repsNow");
    await expect(rows[4], "the target of a set to come").toHaveTextContent(
      "Set 58reps",
    );
    await expect(
      within(list).queryAllByRole("button"),
      "a target is not a logged set, so it cannot be opened",
    ).toHaveLength(0);
  },
};
