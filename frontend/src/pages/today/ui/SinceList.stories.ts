import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import reference from "../../../../../tools/reference/expected/reference.json";
import SinceList from "./SinceList.vue";

const dashboard = reference.analytics.dashboard;

const meta = {
  title: "pages/today/SinceList",
  component: SinceList,
  args: {
    items: dashboard.days_since,
    notTrained: [],
    nextId: dashboard.next_session.exercise_id,
    measureOf: (id: string) => (id === "plank" ? "time" : "reps"),
  },
} satisfies Meta<typeof SinceList>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const Fixture: Story = {
  play: async ({ canvasElement }) => {
    const rows = light(canvasElement).getAllByRole("listitem");
    await expect(rows[0]).toHaveTextContent(
      /^Pull-up\s*next\s*Last: Dec 4, 39 reps\s*9\s*days$/,
    );
    await expect(rows[2], "Plank's 160 s in m:ss").toHaveTextContent(
      /^Plank\s*Last: Dec 9, 2:40\s*4\s*days$/,
    );
  },
};

// 0 days reads "today" and 1 reads "day"; never-trained exercises come last.
export const TodayAndNotTrained: Story = {
  args: {
    items: [
      { ...dashboard.days_since[3]!, days: 1 },
      { ...dashboard.days_since[1]!, days: 0 },
    ],
    notTrained: [{ exercise_id: "l-sit", name: "L-sit" }],
    nextId: null,
  },
  play: async ({ canvasElement }) => {
    const rows = light(canvasElement).getAllByRole("listitem");
    await expect(rows[0]).toHaveTextContent(/1\s*day$/);
    await expect(rows[1]).toHaveTextContent(/reps\s*today$/);
    await expect(rows[2]).toHaveTextContent("L-sitNot trained yet");
  },
};
