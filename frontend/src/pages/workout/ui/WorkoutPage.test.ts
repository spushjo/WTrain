import "@testing-library/jest-dom/vitest";
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { cleanup, render, screen, waitFor, within } from "@testing-library/vue";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { createPinia } from "pinia";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";
import { createMemoryHistory, createRouter } from "vue-router";
import type {
  Exercise,
  Profile,
  SessionVsLast,
  SetEntry,
  Workout,
  WorkoutSummaryReport,
} from "@/shared/api";
import { i18n } from "@/shared/i18n";
import history from "../../../../../testdata/history/history.json";
import reference from "../../../../../tools/reference/expected/reference.json";
import WorkoutPage from "./WorkoutPage.vue";

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
afterEach(() => {
  server.resetHandlers();
  cleanup();
});
afterAll(() => server.close());

// The fixture's exercises as GET /exercises answers them, with ids by catalogue order.
const exercises: Exercise[] = history.exercises.map((e, i) => ({
  ...e,
  id: `019a0f3f-0000-7000-8000-00000000000${i}`,
  archived: false,
  session_count: 0,
  last_trained_local_date: null,
  created_at: "2026-09-01T08:00:00.000Z",
  updated_at: "2026-09-01T08:00:00.000Z",
}));
const idOf = (key: string) =>
  exercises[history.exercises.findIndex((e) => e.key === key)]!.id;

const lisbon = history.workouts.find(
  (w) => w.started_at === "2026-10-30T22:30:00.000Z",
)!;

// Plank's last session in the fixture: three timed sets, 160 s in all.
const plankDay = history.workouts.find(
  (w) => w.started_at === "2026-12-09T15:30:00.000Z",
)!;

// A fixture workout as GET /workouts/{id} answers it.
function workoutOf(fixture: (typeof history.workouts)[number]): Workout {
  return {
    id: fixture.id,
    started_at: fixture.started_at,
    time_zone: fixture.time_zone,
    local_date: "2026-10-30",
    ended_at: fixture.ended_at,
    bodyweight_g: fixture.bodyweight_g,
    notes: fixture.notes,
    exercises: fixture.exercises.map((e) => ({
      id: e.id,
      workout_id: e.workout_id,
      exercise_id: idOf(e.exercise),
      exercise_name: history.exercises.find((x) => x.key === e.exercise)!.name,
      position: e.position,
      rest_target_s: e.rest_target_s,
      notes: e.notes,
      sets: e.sets.map((s) => ({
        ...s,
        created_at: fixture.started_at,
        updated_at: fixture.started_at,
      })),
      session_value: null,
    })),
    created_at: fixture.started_at,
    updated_at: fixture.started_at,
  };
}

const lisbonWorkout = () => workoutOf(lisbon);

// Bar dip's last session in the fixture, 49 after 50.
const barDipDay = history.workouts.find(
  (w) => w.started_at === "2026-12-11T15:30:00.000Z",
)!;

// M-10 of an exercise's last session as GET /workouts/{id}/summary answers it, from reference.json.
function lastSessionVsLast(
  key: keyof typeof reference.analytics.exercises,
): SessionVsLast {
  const e = reference.analytics.exercises[key];
  return {
    exercise_id: idOf(key),
    name: e.name,
    value: e.last_vs_previous.last,
    previous_value: e.last_vs_previous.previous,
    delta: e.last_vs_previous.delta,
    previous_best: e.last_vs_previous.previous_pr,
    is_pr: e.last_vs_previous.last_is_pr,
  };
}

function summaryOf(
  workout: Workout,
  items: SessionVsLast[],
): WorkoutSummaryReport {
  return { workout_id: workout.id, items };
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

type Sent = { method: string; path: string; body: unknown };

// A server that keeps what it is sent, as 04 specifies: PATCH merges, PUT /sets creates or replaces,
// DELETE removes the workout so a GET then answers 404. Returns every write in order.
function serve(
  workout: Workout,
  profile: Profile,
  {
    refuse,
    summary = summaryOf(workout, []),
  }: {
    refuse?: Record<string, unknown>;
    summary?: WorkoutSummaryReport | "error";
  } = {},
): Sent[] {
  let stored: Workout | null = structuredClone(workout);
  const sent: Sent[] = [];
  const notFound = () =>
    HttpResponse.json(
      {
        error: {
          code: "not_found",
          message: "No such route or resource.",
          message_key: "api.error.not_found",
          fields: [],
          request_id: "",
        },
      },
      { status: 404 },
    );
  server.use(
    http.get("*/api/v1/workouts/:id", () =>
      stored ? HttpResponse.json(stored) : notFound(),
    ),
    http.get("*/api/v1/workouts/:id/summary", () =>
      summary === "error"
        ? HttpResponse.json(
            {
              error: {
                code: "internal",
                message: "Something went wrong.",
                message_key: "api.error.internal",
                fields: [],
                request_id: "",
              },
            },
            { status: 500 },
          )
        : HttpResponse.json(summary),
    ),
    http.get("*/api/v1/profile", () => HttpResponse.json(profile)),
    http.get("*/api/v1/exercises", () =>
      HttpResponse.json({ items: exercises }),
    ),
    http.patch("*/api/v1/workouts/:id", async ({ request, params }) => {
      const body = (await request.json()) as Partial<Workout>;
      sent.push({ method: "PATCH", path: `workouts/${params.id}`, body });
      if (refuse) return HttpResponse.json(refuse, { status: 400 });
      stored = { ...stored!, ...body };
      return HttpResponse.json(stored);
    }),
    http.put("*/api/v1/sets/:id", async ({ request, params }) => {
      const body = (await request.json()) as Omit<
        SetEntry,
        "id" | "created_at" | "updated_at"
      >;
      sent.push({ method: "PUT", path: `sets/${params.id}`, body });
      const set: SetEntry = {
        ...body,
        id: String(params.id),
        created_at: "2026-12-13T08:24:10.000Z",
        updated_at: "2026-12-13T08:24:10.000Z",
      };
      stored = {
        ...stored!,
        exercises: stored!.exercises.map((e) =>
          e.id !== set.workout_exercise_id
            ? e
            : {
                ...e,
                sets: [...e.sets.filter((s) => s.id !== set.id), set].sort(
                  (a, b) => a.position - b.position,
                ),
              },
        ),
      };
      return HttpResponse.json(set, {
        status: workout.exercises.some((e) =>
          e.sets.some((s) => s.id === set.id),
        )
          ? 200
          : 201,
      });
    }),
    http.delete("*/api/v1/workouts/:id", ({ params }) => {
      sent.push({
        method: "DELETE",
        path: `workouts/${params.id}`,
        body: null,
      });
      stored = null;
      return new HttpResponse(null, { status: 204 });
    }),
  );
  return sent;
}

function pullUpSets(): string[] {
  return within(screen.getByRole("list", { name: "Pull-up sets" }))
    .getAllByRole("listitem")
    .map((r) => r.textContent ?? "");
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
        [
          VueQueryPlugin,
          {
            queryClient: new QueryClient({
              defaultOptions: { queries: { retry: false } },
            }),
          },
        ],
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
  it("stores the notes and bodyweight edited", async () => {
    const sent = serve(lisbonWorkout(), profileIn("Europe/Istanbul"));
    const user = userEvent.setup();
    await renderWorkout();
    await user.click(await screen.findByRole("button", { name: "Edit" }));
    const notes = screen.getByRole("textbox", { name: "Notes" });
    await user.clear(notes);
    await user.type(notes, "Felt strong");
    await user.type(
      screen.getByRole("textbox", { name: "Bodyweight (kg)" }),
      "78.5",
    );
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0]).toEqual({
      method: "PATCH",
      path: `workouts/${lisbon.id}`,
      body: { notes: "Felt strong", bodyweight_g: 78_500 },
    });
    expect(
      await screen.findByText("78.5 kg"),
      "back in view, the bodyweight in the profile's units",
    ).toBeInTheDocument();
    expect(screen.getByText("Felt strong")).toBeInTheDocument();
  });

  it("adds a set in Edit, in position order and not completed live", async () => {
    const sent = serve(lisbonWorkout(), profileIn("Europe/Istanbul"));
    const user = userEvent.setup();
    await renderWorkout();
    const planned = lisbon.exercises[0]!.sets;
    await user.click(await screen.findByRole("button", { name: "Edit" }));
    await user.click(
      within(screen.getByRole("region", { name: "Pull-up" })).getByRole(
        "button",
        { name: "Add set" },
      ),
    );
    expect(
      screen.getByRole("spinbutton", { name: "Pull-up set 6 reps" }),
      "the new set starts at the value of the set before it",
    ).toHaveAttribute("aria-valuenow", String(planned.at(-1)!.reps));
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0]!.method).toBe("PUT");
    expect(sent[0]!.path).toMatch(
      /^sets\/[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/,
    );
    expect(sent[0]!.body).toEqual({
      workout_exercise_id: lisbon.exercises[0]!.id,
      position: planned.length,
      kind: "work",
      reps: planned.at(-1)!.reps,
      duration_ms: null,
      load_g: null,
      side: "none",
      rir: null,
      completed_at: null,
    });
    await waitFor(() =>
      expect(
        pullUpSets(),
        "the added set comes last, in position order",
      ).toEqual([
        ...planned.map((s, i) => `Set ${i + 1}${s.reps} reps`),
        `Set ${planned.length + 1}${planned.at(-1)!.reps} reps`,
      ]),
    );
  });

  it("corrects a set's reps under its own id", async () => {
    const sent = serve(lisbonWorkout(), profileIn("Europe/Istanbul"));
    const user = userEvent.setup();
    await renderWorkout();
    const first = lisbon.exercises[0]!.sets[0]!;
    await user.click(await screen.findByRole("button", { name: "Edit" }));
    await user.click(
      within(screen.getByRole("region", { name: "Pull-up" })).getAllByRole(
        "button",
        { name: "One rep more" },
      )[0]!,
    );
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(sent).toHaveLength(1));
    const { id, ...stored } = first;
    expect(sent[0]).toEqual({
      method: "PUT",
      path: `sets/${id}`,
      body: { ...stored, reps: first.reps! + 1 },
    });
  });

  it("moves the start time, read and written in the workout's zone", async () => {
    const sent = serve(lisbonWorkout(), profileIn("Europe/Istanbul"));
    const user = userEvent.setup();
    await renderWorkout();
    await user.click(await screen.findByRole("button", { name: "Edit" }));
    const start = screen.getByLabelText("Start time");
    expect(start, "22:30 in Lisbon, not 01:30 in Istanbul").toHaveValue(
      "2026-10-30T22:30",
    );
    await user.clear(start);
    await user.type(start, "2026-10-30T21:45");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0]!.body).toEqual({ started_at: "2026-10-30T21:45:00.000Z" });
  });

  it("shows the server's I-03 refusal under the start time", async () => {
    serve(lisbonWorkout(), profileIn("Europe/Istanbul"), {
      refuse: {
        error: {
          code: "validation_failed",
          message: "The request has invalid fields.",
          message_key: "api.error.validation_failed",
          fields: [
            {
              field: "started_at",
              code: "too_late",
              params: { max: lisbon.ended_at },
            },
          ],
          request_id: "",
        },
      },
    });
    const user = userEvent.setup();
    await renderWorkout();
    await user.click(await screen.findByRole("button", { name: "Edit" }));
    const start = screen.getByLabelText("Start time");
    await user.clear(start);
    await user.type(start, "2026-10-30T23:30");
    await user.click(screen.getByRole("button", { name: "Save" }));
    expect(
      await screen.findByText("Choose a time before 10:59 PM."),
      "the end, as a time in the workout's zone",
    ).toBeInTheDocument();
    expect(start).toHaveAccessibleDescription("Choose a time before 10:59 PM.");
  });

  it("refuses a bodyweight out of range in the owner's units", async () => {
    const sent = serve(lisbonWorkout(), profileIn("Europe/Istanbul"));
    const user = userEvent.setup();
    await renderWorkout();
    await user.click(await screen.findByRole("button", { name: "Edit" }));
    const bodyweight = screen.getByRole("textbox", { name: "Bodyweight (kg)" });
    await user.type(bodyweight, "19.9");
    await user.click(screen.getByRole("button", { name: "Save" }));
    expect(bodyweight).toHaveAccessibleDescription(
      "Enter a value from 20 to 400.",
    );
    expect(sent, "nothing is sent").toEqual([]);
  });

  it("Cancel leaves the workout as it was", async () => {
    const sent = serve(lisbonWorkout(), profileIn("Europe/Istanbul"));
    const user = userEvent.setup();
    await renderWorkout();
    await user.click(await screen.findByRole("button", { name: "Edit" }));
    await user.type(screen.getByRole("textbox", { name: "Notes" }), "!");
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.getByText(lisbon.notes)).toBeInTheDocument();
    expect(
      screen.queryByRole("textbox", { name: "Notes" }),
      "back in view",
    ).not.toBeInTheDocument();
    expect(sent).toEqual([]);
  });

  it("deletes the workout after confirmation and opens Today", async () => {
    const sent = serve(lisbonWorkout(), profileIn("Europe/Istanbul"));
    const user = userEvent.setup();
    const { router } = await renderWorkout();
    await user.click(
      await screen.findByRole("button", { name: "Delete workout" }),
    );
    const dialog = screen.getByRole("dialog", { name: "Delete workout" });
    expect(dialog).toHaveTextContent(
      "Delete this workout? Its sets are deleted too. This can't be undone.",
    );
    expect(sent, "nothing is deleted before the owner confirms").toEqual([]);
    await user.click(
      within(dialog).getByRole("button", { name: "Delete workout" }),
    );
    await waitFor(() =>
      expect(router.currentRoute.value.name, "Today opens").toBe("today"),
    );
    expect(sent).toEqual([
      { method: "DELETE", path: `workouts/${lisbon.id}`, body: null },
    ]);
  });

  it("corrects a timed set in 5 s steps under its own id", async () => {
    const sent = serve(workoutOf(plankDay), profileIn("Europe/Istanbul"));
    const user = userEvent.setup();
    await renderWorkout(plankDay.id);
    const first = plankDay.exercises[1]!.sets[0]!;
    await user.click(await screen.findByRole("button", { name: "Edit" }));
    const plank = within(screen.getByRole("region", { name: "Plank" }));
    expect(
      plank.getByRole("spinbutton", { name: "Plank set 1 time" }),
      "54 000 ms opens as m:ss",
    ).toHaveTextContent("0:54");
    await user.click(
      plank.getAllByRole("button", { name: "Five seconds more" })[0]!,
    );
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(sent).toHaveLength(1));
    const { id, ...stored } = first;
    expect(sent[0], "I-07: a duration 5 s longer and still no reps").toEqual({
      method: "PUT",
      path: `sets/${id}`,
      body: { ...stored, reps: null, duration_ms: 59_000 },
    });
  });

  it("adds a timed set in Edit at the seconds of the set before it", async () => {
    const sent = serve(workoutOf(plankDay), profileIn("Europe/Istanbul"));
    const user = userEvent.setup();
    await renderWorkout(plankDay.id);
    await user.click(await screen.findByRole("button", { name: "Edit" }));
    const plank = within(screen.getByRole("region", { name: "Plank" }));
    await user.click(plank.getByRole("button", { name: "Add set" }));
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0]!.body).toMatchObject({
      position: 3,
      reps: null,
      duration_ms: plankDay.exercises[1]!.sets[2]!.duration_ms,
      completed_at: null,
    });
    await waitFor(() =>
      expect(
        within(screen.getByRole("list", { name: "Plank sets" }))
          .getAllByRole("listitem")
          .map((r) => r.textContent),
      ).toEqual(["Set 10:54", "Set 20:53", "Set 30:53", "Set 40:53"]),
    );
  });

  describe("summary", () => {
    function summaryItems(): string[] {
      const panel = screen.getByRole("region", {
        name: "Compared with last time",
      });
      // Each item's parts: the name, the change and the badge.
      return within(panel)
        .getAllByRole("listitem")
        .map((r) =>
          Array.from(r.children, (c) => c.textContent?.trim()).join(" "),
        );
    }

    it("reads 40 reps, +1 vs last time with New best", async () => {
      const workout = lisbonWorkout();
      // The criterion's Pull-up: 8, 8, 8, 8, 8 after the fixture's 39, its best.
      serve(workout, profileIn("Europe/Istanbul"), {
        summary: summaryOf(workout, [
          {
            exercise_id: idOf("pull-up"),
            name: "Pull-up",
            value: 40,
            previous_value: 39,
            delta: 1,
            previous_best: 39,
            is_pr: true,
          },
        ]),
      });
      await renderWorkout();
      await screen.findByRole("region", { name: "Compared with last time" });
      await waitFor(() =>
        expect(summaryItems(), "the change and the new best").toEqual([
          "Pull-up 40 reps, +1 vs last time New best",
        ]),
      );
    });

    it("words a timed change in m:ss, after the one-sided exercise before it", async () => {
      const workout = workoutOf(plankDay);
      serve(workout, profileIn("Europe/Istanbul"), {
        summary: summaryOf(workout, [
          lastSessionVsLast("pistol-squat"),
          lastSessionVsLast("plank"),
        ]),
      });
      await renderWorkout(plankDay.id);
      await screen.findByRole("region", { name: "Compared with last time" });
      const pistol = reference.analytics.exercises["pistol-squat"];
      await waitFor(() =>
        expect(summaryItems(), "reference.json's M-10 for 2026-12-09").toEqual([
          `Pistol squat ${pistol.last.value} reps, +${pistol.last_vs_previous.delta} vs last time New best`,
          // Plank's 160 s after 150 s.
          "Plank 2:40, +0:10 vs last time New best",
        ]),
      );
    });

    it("states a fall with a true minus and no badge", async () => {
      const workout = workoutOf(barDipDay);
      serve(workout, profileIn("Europe/Istanbul"), {
        summary: summaryOf(workout, [lastSessionVsLast("bar-dip")]),
      });
      await renderWorkout(barDipDay.id);
      await screen.findByRole("region", { name: "Compared with last time" });
      const barDip = reference.analytics.exercises["bar-dip"];
      await waitFor(() =>
        expect(summaryItems(), "49 after 50 is no new best").toEqual([
          `Bar dip ${barDip.last.value} reps, \u2212${-barDip.last_vs_previous.delta} vs last time`,
        ]),
      );
    });

    it("says First session when nothing came before", async () => {
      const workout = lisbonWorkout();
      serve(workout, profileIn("Europe/Istanbul"), {
        summary: summaryOf(workout, [
          {
            exercise_id: idOf("pull-up"),
            name: "Pull-up",
            value: 30,
            previous_value: null,
            delta: null,
            previous_best: null,
            is_pr: false,
          },
        ]),
      });
      await renderWorkout();
      await screen.findByRole("region", { name: "Compared with last time" });
      await waitFor(() =>
        expect(summaryItems(), "a baseline, not a change").toEqual([
          "Pull-up 30 reps First session",
        ]),
      );
    });

    it("leaves out an exercise with no value, and the panel when none has one", async () => {
      const workout = lisbonWorkout();
      serve(workout, profileIn("Europe/Istanbul"), {
        summary: summaryOf(workout, [
          {
            exercise_id: idOf("pull-up"),
            name: "Pull-up",
            value: null,
            previous_value: null,
            delta: null,
            previous_best: null,
            is_pr: false,
          },
        ]),
      });
      await renderWorkout();
      await screen.findByRole("list", { name: "Pull-up sets" });
      await waitFor(() =>
        expect(
          screen.queryByRole("region", { name: "Compared with last time" }),
          "nothing to compare, nothing shown once the summary is in",
        ).not.toBeInTheDocument(),
      );
    });

    it("keeps the workout on screen when the summary fails", async () => {
      serve(lisbonWorkout(), profileIn("Europe/Istanbul"), {
        summary: "error",
      });
      await renderWorkout();
      const panel = await screen.findByRole("region", {
        name: "Compared with last time",
      });
      expect(
        await within(panel).findByRole("button", { name: "Try again" }),
        "the summary panel offers a retry",
      ).toBeInTheDocument();
      expect(
        screen.getByRole("list", { name: "Pull-up sets" }),
        "the sets still show",
      ).toBeInTheDocument();
    });
  });
});
