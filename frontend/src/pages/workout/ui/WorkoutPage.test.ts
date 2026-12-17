import "@testing-library/jest-dom/vitest";
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { cleanup, render, screen, within } from "@testing-library/vue";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { createPinia } from "pinia";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";
import { createMemoryHistory, createRouter } from "vue-router";
import type { Profile, Workout } from "@/shared/api";
import { i18n } from "@/shared/i18n";
import history from "../../../../../testdata/history/history.json";
import WorkoutPage from "./WorkoutPage.vue";

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
afterEach(() => {
  server.resetHandlers();
  cleanup();
});
afterAll(() => server.close());

const lisbon = history.workouts.find(
  (w) => w.started_at === "2026-10-30T22:30:00.000Z",
)!;

// The fixture's Lisbon workout as GET /workouts/{id} answers it.
function lisbonWorkout(): Workout {
  return {
    id: lisbon.id,
    started_at: lisbon.started_at,
    time_zone: lisbon.time_zone,
    local_date: "2026-10-30",
    ended_at: lisbon.ended_at,
    bodyweight_g: lisbon.bodyweight_g,
    notes: lisbon.notes,
    exercises: lisbon.exercises.map((e) => ({
      id: e.id,
      workout_id: e.workout_id,
      exercise_id: "019a0f3f-0000-7000-8000-000000000001",
      exercise_name: history.exercises.find((x) => x.key === e.exercise)!.name,
      position: e.position,
      rest_target_s: e.rest_target_s,
      notes: e.notes,
      sets: e.sets.map((s) => ({
        ...s,
        created_at: lisbon.started_at,
        updated_at: lisbon.started_at,
      })),
      session_value: null,
    })),
    created_at: lisbon.started_at,
    updated_at: lisbon.started_at,
  };
}

function profileIn(timeZone: string): Profile {
  return {
    id: "019a0f3c-8f2e-7b1a-9c3d-5e6f7a8b9c0d",
    username: "owner",
    time_zone: timeZone,
    unit_system: "metric",
    locale: "en-US",
    theme: "system",
    setup_completed_at: "2026-09-01T08:00:00.000Z",
  };
}

function serve(workout: Workout, profile: Profile) {
  server.use(
    http.get("*/api/v1/workouts/:id", () => HttpResponse.json(workout)),
    http.get("*/api/v1/profile", () => HttpResponse.json(profile)),
  );
}

async function renderWorkout(id = lisbon.id) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/workouts/:id", name: "workout", component: WorkoutPage },
      { path: "/", name: "today", component: { template: "" } },
    ],
  });
  await router.push(`/workouts/${id}`);
  render(WorkoutPage, {
    global: {
      plugins: [
        i18n,
        router,
        createPinia(),
        [VueQueryPlugin, { queryClient: new QueryClient() }],
      ],
    },
  });
  return { router };
}

describe("WorkoutPage", () => {
  it("shows the workout's own time zone when it differs", async () => {
    serve(lisbonWorkout(), profileIn("Europe/Istanbul"));
    await renderWorkout();
    // 22:30Z is 22:30 in Lisbon on the 30th, but 01:30 on the 31st in Istanbul.
    expect(
      await screen.findByRole("heading", {
        level: 1,
        name: "Friday, October 30",
      }),
      "the date is the workout's, in its own zone",
    ).toBeInTheDocument();
    expect(screen.getByText("10:30 PM · Europe/Lisbon")).toBeInTheDocument();
  });

  it("leaves the zone out when it is the profile's", async () => {
    serve(lisbonWorkout(), profileIn("Europe/Lisbon"));
    await renderWorkout();
    await screen.findByRole("heading", {
      level: 1,
      name: "Friday, October 30",
    });
    expect(screen.getByText("10:30 PM")).toBeInTheDocument();
    expect(
      screen.queryByText(/Europe\/Lisbon/),
      "the zone is named only when it differs from the profile's",
    ).not.toBeInTheDocument();
  });

  it("lists each exercise with its sets and the notes", async () => {
    serve(lisbonWorkout(), profileIn("Europe/Istanbul"));
    await renderWorkout();
    const sets = await screen.findByRole("list", { name: "Pull-up sets" });
    expect(
      within(sets)
        .getAllByRole("listitem")
        .map((r) => r.textContent),
      "the fixture's sets in position order",
    ).toEqual(
      lisbon.exercises[0]!.sets.map((s, i) => `Set ${i + 1}${s.reps} reps`),
    );
    expect(screen.getByText(lisbon.notes)).toBeInTheDocument();
  });
});
