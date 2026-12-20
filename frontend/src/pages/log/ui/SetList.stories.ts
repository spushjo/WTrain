import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import type { SetRow } from "../model/prefill";
import SetList from "./SetList.vue";

function row(
  position: number,
  value: number | null,
  status: SetRow["status"],
  more: Partial<SetRow> = {},
): SetRow {
  return { position, value, loadG: null, side: "none", status, ...more };
}

const meta = {
  title: "pages/log/SetList",
  component: SetList,
  args: {
    onSelect: fn(),
    onRetry: fn(),
    measure: "reps",
    loadMode: "bodyweight",
    unitSystem: "metric",
    rows: [
      row(0, 8, "saved"),
      row(1, 8, "pending"),
      row(2, null, "current"),
      row(3, null, "upcoming"),
      row(4, null, "upcoming"),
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
    await expect(rows[1]).toHaveTextContent("Set 28reps Waiting to sync");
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

// A set the server refused (400): kept in its row as "Not saved" with Retry (F-031, ADR-0007).
export const NotSaved: Story = {
  args: {
    rows: [row(0, 8, "failed"), row(1, 8, "saved"), row(2, null, "current")],
  },
  play: async ({ canvasElement, args }) => {
    const list = light(canvasElement).getByRole("list", { name: "Sets" });
    const [refused] = within(list).getAllByRole("listitem");
    await expect(refused).toHaveTextContent("Set 18reps Not savedRetry");
    await userEvent.click(
      within(refused!).getByRole("button", { name: "Retry set 1" }),
    );
    await expect(args.onRetry).toHaveBeenCalledWith(0);
    await expect(
      args.onSelect,
      "Retry does not open the set for correction",
    ).not.toHaveBeenCalled();
    await userEvent.click(
      within(refused!).getByRole("button", { name: /^Set 1/ }),
    );
    await expect(
      args.onSelect,
      "it can still be corrected",
    ).toHaveBeenCalledWith(0);
  },
};

export const FirstSet: Story = {
  args: {
    rows: [0, 1, 2, 3, 4].map((p) =>
      row(p, null, p === 0 ? "current" : "upcoming"),
    ),
  },
};

export const AllLogged: Story = {
  args: {
    rows: [
      ...[0, 1, 2, 3, 4].map((p) => row(p, 8 - Math.floor(p / 2), "saved")),
      row(5, null, "current"),
    ],
  },
};

// Opened with a prefill: every set not yet logged shows its target, upcoming ones in muted weight.
export const Prefilled: Story = {
  args: {
    rows: [8, 8, 8, 8, 8].map((reps, p) =>
      row(p, reps, p === 0 ? "current" : "upcoming"),
    ),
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

// A plank: seconds read m:ss with no unit (05, "Measure").
export const Timed: Story = {
  args: {
    measure: "time",
    rows: [row(0, 45, "saved"), row(1, 55, "current"), row(2, 55, "upcoming")],
  },
  play: async ({ canvasElement }) => {
    const rows = within(
      light(canvasElement).getByRole("list", { name: "Sets" }),
    ).getAllByRole("listitem");
    await expect(rows[0]).toHaveTextContent("Set 10:45Saved");
  },
};

// Weighted pistols in lb, one side at a time: the added load reads "+", Each side needs no word.
export const AddedLoadBySide: Story = {
  args: {
    unitSystem: "imperial",
    rows: [
      row(0, 5, "saved", { loadG: 4_536, side: "left" }),
      row(1, 5, "pending", { loadG: 4_536, side: "right" }),
      row(2, 5, "current", { side: "each" }),
    ],
  },
  play: async ({ canvasElement }) => {
    const rows = within(
      light(canvasElement).getByRole("list", { name: "Sets" }),
    ).getAllByRole("listitem");
    await expect(rows[0]).toHaveTextContent("Set 15reps+10.0 lbLeftSaved");
    await expect(rows[2]).toHaveTextContent("Set 35repsNow");
  },
};

// A squat: an external load is the whole weight, shown even at zero.
export const ExternalLoad: Story = {
  args: {
    loadMode: "external",
    rows: [
      row(0, 5, "saved", { loadG: 60_000 }),
      row(1, 5, "current", { loadG: 0 }),
    ],
  },
  play: async ({ canvasElement }) => {
    const rows = within(
      light(canvasElement).getByRole("list", { name: "Sets" }),
    ).getAllByRole("listitem");
    await expect(rows[0]).toHaveTextContent("Set 15reps60.0 kgSaved");
    await expect(rows[1]).toHaveTextContent("Set 25reps0.0 kgNow");
  },
};
