import "@testing-library/jest-dom/vitest";
import {
  onlineManager,
  QueryClient,
  VueQueryPlugin,
} from "@tanstack/vue-query";
import { cleanup, render, screen, waitFor, within } from "@testing-library/vue";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { createPinia } from "pinia";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";
import { createMemoryHistory, createRouter } from "vue-router";
import {
  type Dashboard,
  DashboardSchema,
  type Exercise,
  type Profile,
  queryDefaults,
  queryKeys,
  type Workout,
} from "@/shared/api";
import { i18n } from "@/shared/i18n";
import history from "../../../../../testdata/history/history.json";
import reference from "../../../../../tools/reference/expected/reference.json";
import TodayPage from "./TodayPage.vue";

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
afterEach(() => {
  server.resetHandlers();
  cleanup();
  onlineManager.setOnline(true);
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

// The fixture's exercises under their keys, the ids reference.json's dashboard names them by.
const exercises: Exercise[] = history.exercises.map(({ key, ...e }) => ({
  ...e,
  id: key,
  archived: false,
  session_count: 0,
  last_trained_local_date: null,
  created_at: "2026-12-13T08:20:00.000Z",
  updated_at: "2026-12-13T08:20:00.000Z",
}));
const byKey = (key: string) => exercises.find((e) => e.id === key)!;

// The fixture's dashboard as of 2026-12-13, as F-041 serves it.
const fixture: Dashboard = DashboardSchema.parse(reference.analytics.dashboard);
const next = fixture.next_session!;
const emptyWeeks = fixture.weekly.map((w) => ({ ...w, workouts: 0 }));
const firstRun = (hasExercises: boolean): Dashboard => ({
  ...fixture,
  next_session: null,
  insights: [],
  days_since: [],
  consistency: {
    last4_per_week: null,
    prev4_per_week: null,
    longest_gap_days: null,
    longest_gap_from: null,
    longest_gap_to: null,
  },
  weekly: emptyWeeks,
  first_run: { has_exercises: hasExercises, has_workouts: false },
});

// Started 2026-12-13T06:20Z: 9:20 AM in Istanbul.
const active: Workout = {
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

// The server as F-015 and F-041 specify it; every PUT creates and answers with its shape.
function serve(
  workout: Workout | null,
  items: Exercise[],
  dashboard: Dashboard = fixture,
): { writes: Write[]; asOf: (string | null)[] } {
  const writes: Write[] = [];
  const asOf: (string | null)[] = [];
  server.use(
    http.get("*/api/v1/profile", () => HttpResponse.json(profile)),
    http.get("*/api/v1/exercises", () => HttpResponse.json({ items })),
    http.get("*/api/v1/workouts/active", () => HttpResponse.json({ workout })),
    http.get("*/api/v1/analytics/dashboard", ({ request }) => {
      asOf.push(new URL(request.url).searchParams.get("as_of"));
      return HttpResponse.json(dashboard);
    }),
    http.put("*/api/v1/workouts/:id", async ({ request, params }) => {
      const body = (await request.json()) as Record<string, unknown>;
      writes.push({ path: `workouts/${String(params.id)}`, body });
      return HttpResponse.json(
        { ...active, ...body, id: params.id, exercises: [] },
        { status: 201 },
      );
    }),
    http.put("*/api/v1/workout-exercises/:id", async ({ request, params }) => {
      const body = (await request.json()) as Record<string, unknown>;
      writes.push({ path: `workout-exercises/${String(params.id)}`, body });
      return HttpResponse.json(
        { ...active.exercises[0], ...body, id: params.id },
        { status: 201 },
      );
    }),
  );
  return { writes, asOf };
}

const placeholder = { template: "<p>elsewhere</p>" };

async function renderToday(
  queryClient = new QueryClient({
    defaultOptions: { queries: queryDefaults },
  }),
) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/", name: "today", component: TodayPage },
      { path: "/workouts/:id/log", name: "log", component: placeholder },
      { path: "/history", name: "history", component: placeholder },
      { path: "/exercises", name: "exercises", component: placeholder },
      { path: "/exercises/new", name: "exercise-new", component: placeholder },
      { path: "/exercises/:id", name: "exercise", component: placeholder },
    ],
  });
  await router.push("/");
  render(TodayPage, {
    global: {
      plugins: [i18n, router, createPinia(), [VueQueryPlugin, { queryClient }]],
    },
  });
  return router;
}

const uuid =
  /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;

describe("TodayPage", () => {
  it("renders the reference dashboard copy", async () => {
    const { asOf } = serve(null, exercises);
    await renderToday();

    const hero = await screen.findByRole("region", {
      name: `Next: ${next.name}`,
    });
    expect(
      screen.getByText("Sunday, December 13"),
      "the eyebrow is the dashboard's local date",
    ).toBeVisible();
    expect(
      within(hero).getByText(`${next.days_since_last} days since last time`),
    ).toBeVisible();
    expect(
      within(hero).getByText(String(next.target_total)),
      "the target total is the hero number",
    ).toHaveTextContent(
      `${next.target_total}reps in ${next.per_set.length} sets`,
    );
    expect(
      within(hero).getByText(
        `Last time ${next.last_value}. One more rep than that.`,
      ),
      "ns.reason.last_plus_one with the last total",
    ).toBeVisible();
    const targets = within(hero).getByRole("list", { name: "Target per set" });
    expect(
      within(targets)
        .getAllByRole("listitem")
        .map((li) => li.textContent),
      "one target per set from next_session.per_set",
    ).toEqual(next.per_set.map((n, i) => `Set ${i + 1}${n}`));
    expect(
      within(hero).getByRole("button", {
        name: `Start ${next.name.toLowerCase()}`,
      }),
    ).toBeVisible();
    expect(
      within(hero).getByRole("button", { name: "Choose another" }),
    ).toBeVisible();
    expect(
      asOf[0],
      "the dashboard is asked as of the device's clock (05, Today)",
    ).toMatch(/^\d{4}-\d\d-\d\dT[\d:.]+Z$/);

    const since = screen.getByRole("region", { name: "Since last trained" });
    const rows = within(since).getAllByRole("listitem");
    // Short dates of each last_local_date; Plank's 160 s reads as m:ss.
    const last: Record<string, string> = {
      "pull-up": "Last: Dec 4, 39 reps",
      "pistol-squat": "Last: Dec 9, 22 reps",
      plank: "Last: Dec 9, 2:40",
      "bar-dip": "Last: Dec 11, 49 reps",
    };
    expect(rows, "one row per days_since entry").toHaveLength(
      fixture.days_since.length,
    );
    fixture.days_since.forEach((d, i) =>
      expect(
        rows[i],
        `row ${i + 1} is ${d.name}, in the API's order, the suggestion marked next`,
      ).toHaveTextContent(
        new RegExp(
          `^${d.name}\\s*${d.exercise_id === next.exercise_id ? "next\\s*" : ""}` +
            `${last[d.exercise_id]}\\s*${d.days}\\s*days$`,
        ),
      ),
    );
    expect(
      within(since).getByRole("link", { name: "All exercises" }),
    ).toHaveAttribute("href", "/exercises");

    const changed = screen.getByRole("region", { name: "What changed" });
    const [pr, plateau, consistency] = fixture.insights;
    const prCard = within(changed).getByRole("link", {
      name: `${pr!.params.count} new bests in the last 14 days`,
    });
    expect(prCard).toHaveAttribute("href", "/exercises");
    expect(
      prCard,
      "the new_pr card's bests, newest first, Plank in m:ss",
    ).toHaveAccessibleDescription(
      "Pistol squat 22 (Dec 9), Plank 2:40 (Dec 9), Pull-up 39 (Dec 4)",
    );
    expect(
      within(changed).getByRole("link", {
        name: `${plateau!.params.exercise}: no new best in the last 3 sessions.`,
      }),
    ).toHaveAttribute("href", `/exercises/${plateau!.params.exercise_id}`);
    const consistencyCard = within(changed).getByRole("link", {
      name: "1.5 workouts a week over the last 4 weeks, down from 3.0.",
    });
    expect(consistencyCard).toHaveAttribute("href", "/history");
    expect(
      consistencyCard,
      "the longest break with short dates",
    ).toHaveAccessibleDescription("Longest break: 17 days (Nov 13 – Nov 30).");
    expect(
      [
        consistency!.params.last4_per_week,
        consistency!.params.longest_gap_days,
      ],
      "the fixture still has the rate and the 17-day break this copy names",
    ).toEqual([1.5, 17]);
    expect(
      within(changed).getAllByRole("listitem"),
      "one item per insight, in the order returned",
    ).toHaveLength(fixture.insights.length);

    const weekly = screen.getByRole("region", { name: "Workouts per week" });
    // Each bar's <title> names its week; testing-library's ByTitle sees only the svg's own.
    const bars = within(within(weekly).getByRole("img")).getAllByText(
      /^Week of /,
    );
    expect(bars, "one bar per week of Dashboard.weekly").toHaveLength(
      fixture.weekly.length,
    );
    expect(
      bars.map((b) => b.textContent),
      "the current week is the one outlined bar, counted so far",
    ).toEqual(
      fixture.weekly.map(
        (w) =>
          expect.stringMatching(
            w.complete ? / workouts?$/ : /: 3 workouts so far$/,
          ) as unknown as string,
      ),
    );
    expect(
      within(weekly).getByText(
        "This week so far: 3. The outlined bar is a week that isn't over yet.",
      ),
    ).toBeVisible();
  });

  it("shows the weekly table instead of the chart on Show as table", async () => {
    serve(null, exercises);
    await renderToday();
    const weekly = await screen.findByRole("region", {
      name: "Workouts per week",
    });
    await userEvent.click(
      within(weekly).getByRole("button", { name: "Show as table" }),
    );
    expect(
      within(weekly).queryByRole("img"),
      "the table replaces the chart",
    ).not.toBeInTheDocument();
    const table = within(weekly).getByRole("table");
    expect(
      within(table)
        .getAllByRole("row")
        .map((r) => r.textContent?.trim()),
      "a row per week with its workouts, oldest first",
    ).toEqual([
      "WeekWorkouts",
      "Week of Sep 210",
      "Week of Sep 283",
      "Week of Oct 53",
      "Week of Oct 123",
      "Week of Oct 193",
      "Week of Oct 263",
      "Week of Nov 23",
      "Week of Nov 93",
      "Week of Nov 160",
      "Week of Nov 230",
      "Week of Nov 303",
      "Week of Dec 73",
    ]);
    await userEvent.click(
      within(weekly).getByRole("button", { name: "Show as chart" }),
    );
    expect(within(weekly).getByRole("img")).toBeVisible();
  });

  it("shows the first-run checklist without workouts", async () => {
    serve(null, [], firstRun(false));
    await renderToday();
    const checklist = await screen.findByRole("region", {
      name: "Get started",
    });
    const add = within(checklist).getByRole("link", {
      name: "Add an exercise",
    });
    expect(add).toHaveAttribute("href", "/exercises/new");
    expect(add, "its status word").toHaveAccessibleDescription("To do");
    const log = within(checklist).getByRole("button", {
      name: "Log your first workout",
    });
    expect(log, "nothing to log until an exercise exists").toBeDisabled();
    expect(log, "its status word").toHaveAccessibleDescription("To do");
    for (const title of [
      "Since last trained",
      "What changed",
      "Workouts per week",
    ])
      expect(
        screen.queryByRole("region", { name: title }),
        `the checklist replaces ${title}`,
      ).not.toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: /^Start / }),
      "the checklist replaces the hero",
    ).not.toBeInTheDocument();
  });

  it("ticks Add an exercise and starts the first workout from the checklist", async () => {
    const { writes } = serve(null, [byKey("bar-dip")], firstRun(true));
    const router = await renderToday();
    const checklist = await screen.findByRole("region", {
      name: "Get started",
    });
    expect(
      within(checklist).getByRole("link", { name: "Add an exercise" }),
      "an exercise exists, so the first row is ticked",
    ).toHaveAccessibleDescription("Done");
    await userEvent.click(
      within(checklist).getByRole("button", { name: "Log your first workout" }),
    );
    const picker = await screen.findByRole("dialog", {
      name: "Choose an exercise",
    });
    await userEvent.click(
      within(picker).getByRole("button", { name: "Bar dip" }),
    );
    await waitFor(() => expect(router.currentRoute.value.name).toBe("log"));
    expect(writes[1]?.body.exercise_id).toBe("bar-dip");
  });

  it("shows Resume for an active workout", async () => {
    serve(active, exercises);
    await renderToday();
    const hero = await screen.findByRole("region", {
      name: "Workout in progress",
    });
    expect(
      await within(hero).findByText("Started 9:20 AM · Pull-up"),
      "the start time is in the profile zone and the exercises are named",
    ).toBeVisible();
    expect(
      within(hero).getByRole("link", { name: "Resume" }),
      "Resume opens the log of that workout",
    ).toHaveAttribute("href", `/workouts/${active.id}/log`);
    expect(
      screen.queryByRole("button", { name: /^Start / }),
      "a second workout cannot be started over the active one",
    ).not.toBeInTheDocument();
  });

  it("shows Resume offline though the exercise list was never loaded", async () => {
    serve(active, exercises);
    server.use(
      http.get("*/api/v1/exercises", () => HttpResponse.error()),
      http.get("*/api/v1/analytics/dashboard", () => HttpResponse.error()),
    );
    onlineManager.setOnline(false);
    const queryClient = new QueryClient({
      defaultOptions: { queries: queryDefaults },
    });
    await renderToday(queryClient);
    await waitFor(() =>
      expect(
        queryClient
          .getQueryCache()
          .find({ queryKey: queryKeys.exerciseList(false) })?.state.status,
      ).toBe("error"),
    );
    const hero = screen.getByRole("region", { name: "Workout in progress" });
    expect(
      within(hero).getByRole("link", { name: "Resume" }),
      "a relaunch offline mid-workout resumes from the cached active workout (ADR-0007)",
    ).toHaveAttribute("href", `/workouts/${active.id}/log`);
  });

  it("says it is offline when the active workout was never loaded", async () => {
    serve(null, exercises);
    server.use(
      http.get("*/api/v1/workouts/active", () => HttpResponse.error()),
      http.get("*/api/v1/exercises", () => HttpResponse.error()),
      http.get("*/api/v1/analytics/dashboard", () => HttpResponse.error()),
    );
    onlineManager.setOnline(false);
    await renderToday();
    expect(
      await screen.findByText(
        "You're offline and this hasn't been loaded before.",
      ),
      "05's offline state, not a loading skeleton that never ends",
    ).toBeVisible();
    expect(screen.getByRole("button", { name: "Try again" })).toBeVisible();
  });

  it("starts the suggested exercise with two PUTs, then opens the log", async () => {
    const { writes } = serve(null, exercises);
    const router = await renderToday();
    await userEvent.click(
      await screen.findByRole("button", {
        name: `Start ${next.name.toLowerCase()}`,
      }),
    );
    await waitFor(() => expect(router.currentRoute.value.name).toBe("log"));
    expect(writes.map((w) => w.path.split("/")[0])).toEqual([
      "workouts",
      "workout-exercises",
    ]);
    const [workout, entry] = writes as [Write, Write];
    const workoutId = workout.path.split("/")[1];
    expect(workoutId, "the client chooses a UUIDv7 id").toMatch(uuid);
    expect(entry.path.split("/")[1]).toMatch(uuid);
    expect(workout.body).toEqual({
      started_at: expect.stringMatching(/^\d{4}-\d\d-\d\dT[\d:.]+Z$/),
      time_zone: "Europe/Istanbul",
    });
    expect(entry.body, "the suggested exercise joins the new workout").toEqual({
      workout_id: workoutId,
      exercise_id: next.exercise_id,
      position: 0,
    });
    expect(
      router.currentRoute.value.params.id,
      "the log opens on the new workout",
    ).toBe(workoutId);
  });

  it("starts the exercise picked under Choose another", async () => {
    const { writes } = serve(null, exercises);
    const router = await renderToday();
    await userEvent.click(
      await screen.findByRole("button", { name: "Choose another" }),
    );
    const picker = await screen.findByRole("dialog", {
      name: "Choose an exercise",
    });
    await userEvent.click(
      within(picker).getByRole("button", { name: "Bar dip" }),
    );
    await waitFor(() => expect(router.currentRoute.value.name).toBe("log"));
    expect(writes[1]?.body.exercise_id).toBe("bar-dip");
  });

  it("offers the picker when nothing is suggested", async () => {
    serve(null, exercises, { ...fixture, next_session: null });
    await renderToday();
    const hero = await screen.findByRole("region", {
      name: "Pick an exercise to start",
    });
    await userEvent.click(
      within(hero).getByRole("button", { name: "Choose another" }),
    );
    expect(
      await screen.findByRole("dialog", { name: "Choose an exercise" }),
    ).toBeVisible();
  });

  it("offers a new exercise when there is none to start", async () => {
    serve(null, [], {
      ...fixture,
      next_session: null,
      first_run: { has_exercises: false, has_workouts: true },
    });
    await renderToday();
    expect(
      await screen.findByText("Add an exercise to start logging."),
    ).toBeVisible();
    expect(screen.getByRole("link", { name: "New exercise" })).toHaveAttribute(
      "href",
      "/exercises/new",
    );
  });
});
