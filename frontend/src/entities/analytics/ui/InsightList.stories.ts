import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import { type Insight, InsightSchema } from "@/shared/api";
import reference from "../../../../../tools/reference/expected/reference.json";
import InsightList from "./InsightList.vue";

const fixture: Insight[] = reference.analytics.dashboard.insights.map((i) =>
  InsightSchema.parse(i),
);
const [, , consistency] = fixture;
const empty = fixture[1]!.params;

const meta = {
  title: "entities/analytics/InsightList",
  component: InsightList,
  args: {
    insights: fixture,
    measureOf: (id: string) => (id === "plank" ? "time" : "reps"),
  },
} satisfies Meta<typeof InsightList>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const Fixture: Story = {
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByRole("link", {
        name: "3 new bests in the last 14 days",
      }),
    ).toHaveAccessibleDescription(
      "Pistol squat 22 (Dec 9), Plank 2:40 (Dec 9), Pull-up 39 (Dec 4)",
    );
  },
};

// The cards the fixture does not produce: a long break and a rising rate.
export const LongBreakAndUp: Story = {
  args: {
    insights: [
      {
        kind: "long_break",
        priority: 2,
        headline_key: "insight.long_break.headline",
        detail_key: "insight.long_break.detail",
        params: {
          ...empty,
          exercise_id: "plank",
          exercise: "Plank",
          days: 21,
          last_value: 160,
        },
        link: { route: "exercise", params: { id: "plank" } },
      },
      {
        ...consistency!,
        headline_key: "insight.consistency.headline_up",
        params: {
          ...consistency!.params,
          last4_per_week: 3,
          prev4_per_week: 1.5,
        },
      },
    ],
  },
  play: async ({ canvasElement }) => {
    const canvas = light(canvasElement);
    await expect(
      canvas.getByRole("link", { name: "21 days since Plank." }),
    ).toHaveAccessibleDescription("Start with your last total, 2:40.");
    await expect(
      canvas.getByRole("link", {
        name: "3.0 workouts a week over the last 4 weeks, up from 1.5.",
      }),
    ).toHaveAttribute("href", "/history");
  },
};

// Exercise progress lists its breaks the same way, as lines without a link.
export const Breaks: Story = {
  args: { insights: [], breaks: ["No long breaks so far."] },
  play: async ({ canvasElement }) => {
    const canvas = light(canvasElement);
    await expect(canvas.getByText("No long breaks so far.")).toBeVisible();
    await expect(canvas.queryByRole("link")).toBeNull();
  },
};
