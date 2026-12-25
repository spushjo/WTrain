import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import WorkoutSets from "./WorkoutSets.vue";

const meta = {
  title: "pages/workout/WorkoutSets",
  component: WorkoutSets,
  args: {
    name: "Pull-up",
    measure: "reps",
    onChange: fn(),
    onAdd: fn(),
    sets: [8, 7, 7, 7, 7].map((reps, position) => ({
      id: `019a0f42-0000-7000-8000-00000000000${position}`,
      position,
      reps,
      durationMs: null,
    })),
  },
} satisfies Meta<typeof WorkoutSets>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

// A finished Pull-up session whose set 2 was never stored: the others keep the numbers Edit shows.
export const View: Story = {
  args: { sets: meta.args.sets.filter((s) => s.position !== 1) },
  play: async ({ canvasElement }) => {
    const list = light(canvasElement).getByRole("list", {
      name: "Pull-up sets",
    });
    await expect(
      within(list)
        .getAllByRole("listitem")
        .map((li) => li.textContent),
      "a tile names the set by its own number",
    ).toEqual(["Set 18", "Set 37", "Set 47", "Set 57"]);
  },
};

const plankSets = [45_000, 40_000].map((durationMs, position) => ({
  id: `019a0f42-0000-7000-8000-00000000001${position}`,
  position,
  reps: null,
  durationMs,
}));

// A plank's sets read as m:ss.
export const Timed: Story = {
  args: { name: "Plank", measure: "time", sets: plankSets },
  play: async ({ canvasElement }) => {
    const list = light(canvasElement).getByRole("list", { name: "Plank sets" });
    await expect(within(list).getAllByRole("listitem")[0]).toHaveTextContent(
      "Set 10:45",
    );
  },
};

// Edit: every set on a stepper, and "Add set".
export const Editing: Story = {
  args: { editable: true },
  play: async ({ canvasElement, args }) => {
    const canvas = light(canvasElement);
    await userEvent.click(
      canvas.getAllByRole("button", { name: "One rep more" })[1]!,
    );
    await expect(args.onChange, "set 2 goes from 7 to 8").toHaveBeenCalledWith(
      "019a0f42-0000-7000-8000-000000000001",
      8,
    );
    await userEvent.click(canvas.getByRole("button", { name: "Add set" }));
    await expect(args.onAdd).toHaveBeenCalled();
  },
};

// Edit on a plank: steppers in m:ss that move by 5 s (05, "Log session").
export const EditingTimed: Story = {
  args: { name: "Plank", measure: "time", sets: plankSets, editable: true },
  play: async ({ canvasElement, args }) => {
    const canvas = light(canvasElement);
    await expect(
      canvas.getByRole("spinbutton", { name: "Plank set 1 time" }),
    ).toHaveTextContent("0:45");
    await userEvent.click(
      canvas.getAllByRole("button", { name: "Five seconds less" })[1]!,
    );
    await expect(
      args.onChange,
      "set 2 goes from 40 s to 35 s",
    ).toHaveBeenCalledWith("019a0f42-0000-7000-8000-000000000011", 35);
  },
};
