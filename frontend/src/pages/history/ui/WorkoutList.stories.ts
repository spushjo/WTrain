import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import type { WorkoutSummary } from "@/shared/api";
import reference from "../../../../../tools/reference/expected/reference.json";
import WorkoutList from "./WorkoutList.vue";

// The fixture's workouts, newest first, rebuilt from each exercise's dates, totals and work sets.
const byDate = new Map<string, WorkoutSummary>();
for (const [key, e] of Object.entries(reference.analytics.exercises)) {
  e.dates.forEach((date, i) => {
    const w = byDate.get(date) ?? {
      id: `workout-${date}`,
      started_at: `${date}T15:30:00.000Z`,
      time_zone: "Europe/Istanbul",
      local_date: date,
      ended_at: null,
      exercises: [],
    };
    w.exercises.push({
      exercise_id: key,
      name: e.name,
      session_value: e.values[i] ?? null,
      work_sets: e.work_sets[i] ?? 0,
    });
    byDate.set(date, w);
  });
}
const fixture = [...byDate.values()].sort((a, b) =>
  b.local_date.localeCompare(a.local_date),
);
const measures = Object.fromEntries(
  Object.entries(reference.analytics.exercises).map(([key, e]) => [
    key,
    e.measure,
  ]),
);

const meta = {
  title: "pages/history/WorkoutList",
  component: WorkoutList,
  args: { workouts: fixture, measures },
} satisfies Meta<typeof WorkoutList>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

// fixture.months of reference.json, newest first, one sticky heading each.
export const Fixture: Story = {
  play: async ({ canvasElement }) => {
    const headings = light(canvasElement).getAllByRole("heading", {
      level: 2,
    });
    await expect(headings.map((h) => h.textContent?.trim())).toEqual(
      reference.fixture.months.toReversed().map((m) =>
        new Intl.DateTimeFormat("en-US", {
          month: "long",
          year: "numeric",
          timeZone: "UTC",
        }).format(new Date(`${m}-01`)),
      ),
    );
    const december = light(canvasElement).getByRole("region", {
      name: "December 2026",
    });
    await expect(
      within(december).getByText("Plank · 2:40"),
      "Plank's 160 s on Dec 9 in m:ss",
    ).toBeVisible();
  },
};

// An exercise added but never given a work set has no total: its name stands alone.
export const NoTotal: Story = {
  args: {
    workouts: [
      {
        ...fixture[0]!,
        exercises: [
          {
            exercise_id: "bar-dip",
            name: "Bar dip",
            session_value: null,
            work_sets: 0,
          },
        ],
      },
    ],
  },
  play: async ({ canvasElement }) => {
    await expect(light(canvasElement).getByRole("heading", { name: "Bar dip" })).toBeVisible();
  },
};
