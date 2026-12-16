import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import type { Exercise } from "@/shared/api";
import ExercisePicker from "./ExercisePicker.vue";

function exercise(name: string, last: string | null): Exercise {
  return {
    id: name,
    name,
    laterality: "bilateral",
    measure: "reps",
    load_mode: "bodyweight",
    default_sets: 5,
    default_rest_s: 120,
    archived: false,
    session_count: last ? 1 : 0,
    last_trained_local_date: last,
    created_at: "2026-12-13T08:20:00.000Z",
    updated_at: "2026-12-13T08:20:00.000Z",
  };
}

const meta = {
  title: "features/pick-exercise/ExercisePicker",
  component: ExercisePicker,
  args: {
    open: true,
    exercises: [
      exercise("Bar dip", "2026-12-10"),
      exercise("L-sit", null),
      exercise("Pull-up", "2026-12-04"),
    ],
  },
  parameters: { theme: "light" },
} satisfies Meta<typeof ExercisePicker>;

export default meta;
type Story = StoryObj<typeof meta>;

export const SortedByDaysSince: Story = {
  play: async ({ canvasElement }) => {
    const frame = within(canvasElement);
    const dialog = frame.getByRole("dialog", { name: "Choose an exercise" });
    await expect(
      within(dialog)
        .getAllByRole("listitem")
        .map((item) => item.textContent?.trim()),
      "the longest untrained comes first, never trained last",
    ).toEqual(["Pull-up", "Bar dip", "L-sit"]);
  },
};

export const SortedByDaysSinceDark: Story = {
  ...SortedByDaysSince,
  parameters: { theme: "dark" },
};

export const OneExercise: Story = {
  args: { exercises: [exercise("Pull-up", null)] },
};

export const OneExerciseDark: Story = {
  ...OneExercise,
  parameters: { theme: "dark" },
};
