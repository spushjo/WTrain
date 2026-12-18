import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import reference from "../../../../../tools/reference/expected/reference.json";
import WeekBars from "./WeekBars.vue";

// Dashboard.weekly of the fixture as of 2026-12-13: the week of Dec 7 is not over.
const fixture = reference.analytics.dashboard.weekly;

const meta = {
  title: "pages/today/WeekBars",
  component: WeekBars,
  args: { weeks: fixture },
} satisfies Meta<typeof WeekBars>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

const barTitles = (canvas: HTMLElement) =>
  within(light(canvas).getByRole("img"))
    .getAllByText(/^Week of /)
    .map((title) => title.textContent);

export const Fixture: Story = {
  play: async ({ canvasElement }) => {
    const titles = barTitles(canvasElement);
    await expect(titles, "one bar per week").toHaveLength(fixture.length);
    await expect(
      titles.at(-1),
      "the week that isn't over is counted so far",
    ).toBe("Week of Dec 7: 3 workouts so far");
    await expect(
      titles.filter((title) => title?.endsWith("so far")),
      "only the current week is outlined",
    ).toHaveLength(1);
    await expect(
      light(canvasElement).getByText(
        "This week so far: 3. The outlined bar is a week that isn't over yet.",
      ),
    ).toBeVisible();
  },
};

// A first week with nothing logged: every bar is zero and the axis still reads 0 to 1.
export const Empty: Story = {
  args: { weeks: fixture.map((w) => ({ ...w, workouts: 0 })) },
  play: async ({ canvasElement }) => {
    await expect(barTitles(canvasElement)[0]).toBe(
      "Week of Sep 21: 0 workouts",
    );
    await expect(
      light(canvasElement).getByText(/^This week so far: 0\./),
    ).toBeVisible();
  },
};

// Every week over, as when the as-of week has ended: no outlined bar.
export const AllComplete: Story = {
  args: { weeks: fixture.map((w) => ({ ...w, complete: true })) },
  play: async ({ canvasElement }) => {
    await expect(
      barTitles(canvasElement).filter((title) => title?.endsWith("so far")),
      "no bar is drawn as a week in progress",
    ).toEqual([]);
  },
};

export const Table: Story = {
  args: { table: true },
  play: async ({ canvasElement }) => {
    const rows = within(light(canvasElement).getByRole("table")).getAllByRole(
      "row",
    );
    await expect(rows, "a header and one row per week").toHaveLength(
      fixture.length + 1,
    );
    await expect(rows.at(-1)).toHaveTextContent("Week of Dec 73");
  },
};
