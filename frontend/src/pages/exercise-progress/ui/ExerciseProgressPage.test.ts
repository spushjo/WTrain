import "@testing-library/jest-dom/vitest";
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { cleanup, render, screen, within } from "@testing-library/vue";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { createPinia } from "pinia";
import {
  afterAll,
  afterEach,
  beforeAll,
  describe,
  expect,
  it,
  vi,
} from "vitest";
import { createMemoryHistory, createRouter } from "vue-router";
import {
  type ExerciseAnalytics,
  type Profile,
  queryDefaults,
  type Workout,
} from "@/shared/api";
import { i18n } from "@/shared/i18n";
import analyticsSpec from "../../../../../docs/spec/03-analytics.md?raw";
import reference from "../../../../../tools/reference/expected/reference.json";
import ExerciseProgressPage from "./ExerciseProgressPage.vue";
import { fixtureAnalytics, untrainedAnalytics } from "./fixture";

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
afterEach(() => {
  server.resetHandlers();
  cleanup();
});
afterAll(() => server.close());

const profile: Profile = {
  id: "019a0f3c-8f2e-7b1a-9c3d-5e6f7a8b9c0d",
  username: "owner",
  time_zone: "Europe/Istanbul",
  unit_system: "metric",
  locale: "en-US",
  theme: "system",
  setup_completed_at: "2026-12-13T08:20:00.000Z",
};

// The quoted sentence of each line of a GENERATED block of 03-analytics.md, by the line's start.
function generatedCopy(block: string): Array<[string, string]> {
  const start = analyticsSpec.indexOf(`<!-- BEGIN GENERATED: ${block} -->`);
  const end = analyticsSpec.indexOf("<!-- END GENERATED -->", start);
  return [...analyticsSpec.slice(start, end).matchAll(/^- (.*?)"(.+)"$/gm)].map(
    (m) => [m[1]!, m[2]!],
  );
}
const trendFor = (name: string) =>
  generatedCopy("copy-trend").find(([lead]) => lead === `${name}: `)![1];
const copyGaps = generatedCopy("copy-gaps").map(([, sentence]) => sentence);
const pullUp = reference.analytics.exercises["pull-up"];

// What F-015's PUTs answer, so the outbox can parse them.
const workout: Workout = {
  id: "019a0f40-0000-7000-8000-000000000001",
  started_at: "2026-12-13T06:20:00.000Z",
  time_zone: "Europe/Istanbul",
  local_date: "2026-12-13",
  ended_at: null,
  bodyweight_g: null,
  notes: "",
  exercises: [
    {
      id: "019a0f41-0000-7000-8000-000000000001",
      workout_id: "019a0f40-0000-7000-8000-000000000001",
      exercise_id: "pull-up",
      exercise_name: "Pull-up",
      position: 0,
      rest_target_s: null,
      notes: "",
      sets: [],
      session_value: null,
    },
  ],
  created_at: "2026-12-13T06:20:00.000Z",
  updated_at: "2026-12-13T06:20:00.000Z",
};

type Write = { path: string; body: Record<string, unknown> };

function serve(analytics: ExerciseAnalytics) {
  const writes: Write[] = [];
  server.use(
    http.get("*/api/v1/profile", () => HttpResponse.json(profile)),
    http.get(`*/api/v1/analytics/exercises/${analytics.exercise.id}`, () =>
      HttpResponse.json(analytics),
    ),
    http.put("*/api/v1/:kind/:id", async ({ request, params }) => {
      const body = (await request.json()) as Record<string, unknown>;
      writes.push({
        path: `${String(params.kind)}/${String(params.id)}`,
        body,
      });
      return HttpResponse.json(
        params.kind === "workouts"
          ? { ...workout, ...body, id: params.id }
          : { ...workout.exercises[0], ...body, id: params.id },
        { status: 201 },
      );
    }),
  );
  return writes;
}

async function renderPage(analytics: ExerciseAnalytics) {
  const writes = serve(analytics);
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      {
        path: "/exercises/:id",
        name: "exercise",
        component: ExerciseProgressPage,
      },
      {
        path: "/exercises/:id/edit",
        name: "exercise-edit",
        component: { template: "<p />" },
      },
      {
        path: "/workouts/:id/log",
        name: "log",
        component: { template: "<p />" },
      },
    ],
  });
  await router.push(`/exercises/${analytics.exercise.id}`);
  const queryClient = new QueryClient({
    defaultOptions: { queries: queryDefaults },
  });
  render(
    { template: "<RouterView />" },
    {
      global: {
        plugins: [
          router,
          i18n,
          createPinia(),
          [VueQueryPlugin, { queryClient }],
        ],
      },
    },
  );
  await screen.findByRole("heading", {
    level: 1,
    name: analytics.exercise.name,
  });
  return { router, writes };
}

// A stat is its label, value, unit and detail line (05, "stat-grid").
const stat = (label: string) => screen.getByText(label).parentElement!;

describe("ExerciseProgressPage", () => {
  it("shows Pull-up's best, last, days since and typical change", async () => {
    await renderPage(fixtureAnalytics("pull-up"));

    expect(
      stat("Best session"),
      "the current PR and its date",
    ).toHaveTextContent(`Best session${pullUp.current_pr.value}repsDec 4`);
    expect(
      stat("Last session"),
      "the last total against the one before",
    ).toHaveTextContent(
      `Last session${pullUp.last.value}reps+${pullUp.last_vs_previous.delta} vs previous`,
    );
    expect(
      screen.getByText("+2 vs previous"),
      "a rise reads as positive",
    ).toHaveClass("stat__delta--positive");
    expect(
      stat("Days since"),
      "M-04 and the last session's date",
    ).toHaveTextContent(`Days since${pullUp.days_since_last}Dec 4`);
    expect(
      stat("Typical change"),
      "M-03's slope with its reliability",
    ).toHaveTextContent("Typical change+1.2a weekEstablished");
  });

  it("renders the generated trend copy", async () => {
    await renderPage(fixtureAnalytics("pull-up"));
    const sentence = trendFor("Pull-up");
    expect(
      screen.getByText(
        (_, el) => el?.tagName === "P" && el.textContent === sentence,
      ),
      "the trend note reads 03-analytics.md's copy-trend line for Pull-up",
    ).toBeVisible();
    expect(
      screen.getByText("From 10 sessions on, a trend is established."),
    ).toBeVisible();
  });

  it("lists every session with its sets, change and notes, and the breaks", async () => {
    await renderPage(fixtureAnalytics("pull-up"));
    const table = screen.getByRole("table", { name: "Sessions" });
    const rows = within(table).getAllByRole("row").slice(1);
    expect(rows, "one row per session, newest last").toHaveLength(
      pullUp.sessions,
    );
    const [gap] = pullUp.long_gaps;
    const cells = (row: HTMLElement) =>
      within(row)
        .getAllByRole("cell")
        .map((c) => c.textContent?.trim());
    expect(cells(rows[0]!), "the baseline has no change").toEqual([
      "Sep 28",
      String(pullUp.work_sets[0]),
      String(pullUp.values[0]),
      "",
      "First session",
    ]);
    expect(cells(rows[11]!), "the session after the 17-day gap").toEqual([
      "Nov 30",
      String(pullUp.work_sets[11]),
      String(gap!.value_after),
      `−${-gap!.delta}`,
      `After ${gap!.days}-day break`,
    ]);

    const breaks = screen.getByRole("region", { name: "Breaks" });
    expect(
      within(breaks)
        .getAllByRole("listitem")
        .map((li) => li.textContent),
      "03-analytics.md's copy-gaps lines for pull-ups and the pooled aggregate",
    ).toEqual([copyGaps[0], copyGaps.at(-1)]);
  });

  it("puts the Sessions table in focus and hides the chart on Show as table", async () => {
    await renderPage(fixtureAnalytics("pull-up"));
    expect(
      screen.getAllByRole("img"),
      "the phone and desktop charts",
    ).toHaveLength(2);

    await userEvent.click(
      screen.getByRole("button", { name: "Show as table" }),
    );
    expect(screen.getByRole("table", { name: "Sessions" })).toHaveFocus();
    expect(screen.queryAllByRole("img"), "the chart is hidden").toHaveLength(0);

    await userEvent.click(
      screen.getByRole("button", { name: "Show as chart" }),
    );
    expect(screen.getAllByRole("img")).toHaveLength(2);
  });

  it("marks a fall against the previous session as negative", async () => {
    const barDip = reference.analytics.exercises["bar-dip"];
    await renderPage(fixtureAnalytics("bar-dip"));
    const delta = screen.getByText(
      `−${-barDip.last_vs_previous.delta} vs previous`,
    );
    expect(
      delta,
      "a drop reads with a minus and the negative colour",
    ).toHaveClass("stat__delta--negative");
  });

  it("explains a trend that needs more sessions", async () => {
    const early = fixtureAnalytics("pull-up");
    await renderPage({
      ...early,
      series: early.series.slice(0, 4),
      trend: {
        ...early.trend,
        shown: false,
        reliability: "insufficient",
        sessions: 4,
        slope_per_week: null,
        p25_per_week: null,
        p75_per_week: null,
        relative_pct_per_week: null,
      },
    });
    expect(stat("Typical change")).toHaveTextContent(
      "Typical changeNot enough dataNeeds 6 sessions over 3 weeks",
    );
    expect(
      screen.getByText(
        "Trend appears after 6 sessions over 3 weeks (you have 4).",
      ),
    ).toBeVisible();
  });

  it("offers Log it now instead of stats and chart without sessions", async () => {
    const { router, writes } = await renderPage(untrainedAnalytics());
    expect(screen.getByText("No sessions yet")).toBeVisible();
    expect(
      screen.queryByText("Best session"),
      "no stats without sessions",
    ).toBeNull();
    expect(
      screen.queryAllByRole("img"),
      "no chart without sessions",
    ).toHaveLength(0);

    await userEvent.click(screen.getByRole("button", { name: "Log it now" }));
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe("log"));
    expect(
      writes.find((w) => w.path.startsWith("workout-exercises/"))?.body,
      "the new workout starts with this exercise",
    ).toMatchObject({
      exercise_id: untrainedAnalytics().exercise.id,
      position: 0,
    });
  });
});
