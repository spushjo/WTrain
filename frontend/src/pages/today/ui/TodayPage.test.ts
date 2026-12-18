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
  type Exercise,
  type Profile,
  queryDefaults,
  queryKeys,
  type Workout,
} from "@/shared/api";
import { i18n } from "@/shared/i18n";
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

function exercise(id: string, name: string): Exercise {
  return {
    id,
    name,
    laterality: "bilateral",
    measure: "reps",
    load_mode: "bodyweight",
    default_sets: 5,
    default_rest_s: 120,
    archived: false,
    session_count: 0,
    last_trained_local_date: null,
    created_at: "2026-12-13T08:20:00.000Z",
    updated_at: "2026-12-13T08:20:00.000Z",
  };
}

const barDip = exercise("019a0f3f-0000-7000-8000-000000000002", "Bar dip");
const pullUp = exercise("019a0f3f-0000-7000-8000-000000000001", "Pull-up");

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
      exercise_id: pullUp.id,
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

// The server as F-015 specifies it; every PUT creates and answers with its shape.
function serve(workout: Workout | null, items: Exercise[]): Write[] {
  const writes: Write[] = [];
  server.use(
    http.get("*/api/v1/profile", () => HttpResponse.json(profile)),
    http.get("*/api/v1/exercises", () => HttpResponse.json({ items })),
    http.get("*/api/v1/workouts/active", () => HttpResponse.json({ workout })),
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
  return writes;
}

async function renderToday(
  queryClient = new QueryClient({
    defaultOptions: { queries: queryDefaults },
  }),
) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/", name: "today", component: TodayPage },
      {
        path: "/workouts/:id/log",
        name: "log",
        component: { template: "<p>log</p>" },
      },
      {
        path: "/exercises/new",
        name: "exercise-new",
        component: { template: "<p>new</p>" },
      },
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
  it("shows Resume for an active workout", async () => {
    serve(active, [pullUp]);
    await renderToday();
    const hero = await screen.findByRole("region", {
      name: "Workout in progress",
    });
    expect(
      within(hero).getByText("Started 9:20 AM · Pull-up"),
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
    serve(active, [pullUp]);
    server.use(http.get("*/api/v1/exercises", () => HttpResponse.error()));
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
    serve(null, [pullUp]);
    server.use(
      http.get("*/api/v1/workouts/active", () => HttpResponse.error()),
      http.get("*/api/v1/exercises", () => HttpResponse.error()),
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

  it("starts the first exercise with two PUTs, then opens the log", async () => {
    const writes = serve(null, [barDip, pullUp]);
    const router = await renderToday();
    await userEvent.click(
      await screen.findByRole("button", { name: "Start bar dip" }),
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
    expect(entry.body, "the exercise joins the new workout first").toEqual({
      workout_id: workoutId,
      exercise_id: barDip.id,
      position: 0,
    });
    expect(
      router.currentRoute.value.params.id,
      "the log opens on the new workout",
    ).toBe(workoutId);
  });

  it("starts the exercise picked under Choose another", async () => {
    const writes = serve(null, [barDip, pullUp]);
    const router = await renderToday();
    await userEvent.click(
      await screen.findByRole("button", { name: "Choose another" }),
    );
    const picker = await screen.findByRole("dialog", {
      name: "Choose an exercise",
    });
    await userEvent.click(
      within(picker).getByRole("button", { name: "Pull-up" }),
    );
    await waitFor(() => expect(router.currentRoute.value.name).toBe("log"));
    expect(writes[1]?.body.exercise_id).toBe(pullUp.id);
  });

  it("offers a new exercise when there is none to start", async () => {
    serve(null, []);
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
