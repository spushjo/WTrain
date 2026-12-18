import "@testing-library/jest-dom/vitest";
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { cleanup, render, screen, waitFor, within } from "@testing-library/vue";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { createPinia } from "pinia";
import {
  afterAll,
  afterEach,
  beforeAll,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";
import { createMemoryHistory, createRouter } from "vue-router";
import {
  type Exercise,
  type Prefill,
  type SetEntry,
  type SetPut,
  useOutbox,
  type Workout,
} from "@/shared/api";
import { i18n } from "@/shared/i18n";
import reference from "../../../../../tools/reference/expected/reference.json";
import { useRestTimer } from "../model/useRestTimer";
import LogPage from "./LogPage.vue";

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
beforeEach(() => {
  vi.useFakeTimers({ toFake: ["Date", "setInterval", "clearInterval"] });
  vi.setSystemTime(new Date("2026-12-13T08:24:10.000Z"));
});
// A write still queued when a test ends would reach the next test's server.
let outbox: ReturnType<typeof useOutbox> | undefined;
afterEach(async () => {
  if (outbox)
    await vi.waitFor(() =>
      expect(outbox!.status.pending, "every write was sent").toEqual([]),
    );
  outbox = undefined;
  vi.useRealTimers();
  server.resetHandlers();
  cleanup();
});
afterAll(() => server.close());

const pullUp: Exercise = {
  id: "019a0f3f-0000-7000-8000-000000000001",
  name: "Pull-up",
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

const entryId = "019a0f41-0000-7000-8000-000000000001";

function startedWorkout(restTarget: number | null = null): Workout {
  return {
    id: "019a0f40-0000-7000-8000-000000000001",
    started_at: "2026-12-13T08:20:00.000Z",
    time_zone: "Europe/Istanbul",
    local_date: "2026-12-13",
    ended_at: null,
    bodyweight_g: null,
    notes: "",
    exercises: [
      {
        id: entryId,
        workout_id: "019a0f40-0000-7000-8000-000000000001",
        exercise_id: pullUp.id,
        exercise_name: "Pull-up",
        position: 0,
        rest_target_s: restTarget,
        notes: "",
        sets: [],
        session_value: null,
      },
    ],
    created_at: "2026-12-13T08:20:00.000Z",
    updated_at: "2026-12-13T08:20:00.000Z",
  };
}

type Put = { id: string; body: Record<string, unknown>; status: number };
type Patch = { id: string; body: Record<string, unknown> };

const next = reference.analytics.next_session;

// Pull-up's prefill as of the reference's as-of instant: NS-2's target over its 5 sets.
function targetPrefill(): Prefill {
  return {
    source: "target",
    last: null,
    sets: next.per_set.map((reps, position) => ({
      position,
      reps,
      duration_ms: null,
      load_g: null,
      side: "none",
    })),
    rest_target_s: 120,
    target: {
      exercise_id: pullUp.id,
      name: "Pull-up",
      days_since_last: next.days_since_last,
      last_value: next.last_value,
      target_total: next.total,
      per_set: next.per_set,
      reason_key: "ns.reason.last_plus_one",
      not_trained_yet: [],
    },
  };
}

// A Pull-up never trained: its default sets without targets.
function defaultsPrefill(): Prefill {
  return {
    ...targetPrefill(),
    source: "defaults",
    sets: targetPrefill().sets.map((s) => ({ ...s, reps: null })),
    target: null,
  };
}

// A server that keeps the sets it is sent, as 04 specifies PUT /sets/{id}: 201 creates, 200 replaces.
// asOf collects the as_of of each prefill request. Once a set is logged, a workout GET waits for
// refetched and then names the exercise Chin-up, so a test can see that it arrived.
function serve(
  prefill = targetPrefill(),
  {
    asOf = [],
    exercise = pullUp,
    refetched,
    restTarget = null,
    patches = [],
    unitSystem = "metric",
  }: {
    asOf?: string[];
    exercise?: Exercise;
    refetched?: Promise<void>;
    restTarget?: number | null;
    patches?: Patch[];
    unitSystem?: string;
  } = {},
): Put[] {
  const workout = startedWorkout(restTarget);
  const sets = workout.exercises[0]!.sets;
  const puts: Put[] = [];
  server.use(
    http.get("*/api/v1/workouts/:id", async () => {
      if (!refetched || puts.length === 0) return HttpResponse.json(workout);
      await refetched;
      return HttpResponse.json({
        ...workout,
        exercises: workout.exercises.map((e) => ({
          ...e,
          exercise_name: "Chin-up",
        })),
      });
    }),
    http.get("*/api/v1/exercises/:id/prefill", ({ request }) => {
      asOf.push(new URL(request.url).searchParams.get("as_of") ?? "none");
      return HttpResponse.json(prefill);
    }),
    http.get("*/api/v1/exercises/:id", () => HttpResponse.json(exercise)),
    http.get("*/api/v1/exercises", () =>
      HttpResponse.json({ items: [exercise] }),
    ),
    http.get("*/api/v1/profile", () =>
      HttpResponse.json({
        id: "019a0f3e-0000-7000-8000-000000000001",
        username: "owner",
        time_zone: "Europe/Istanbul",
        unit_system: unitSystem,
        locale: "en-US",
        theme: "system",
        setup_completed_at: "2026-12-13T08:00:00.000Z",
      }),
    ),
    http.patch("*/api/v1/workouts/:id", async ({ request, params }) => {
      const body = (await request.json()) as Record<string, unknown>;
      patches.push({ id: String(params.id), body });
      return HttpResponse.json({ ...workout, ...body });
    }),
    http.put("*/api/v1/sets/:id", async ({ request, params }) => {
      const body = (await request.json()) as Omit<
        SetEntry,
        "id" | "created_at" | "updated_at"
      >;
      const id = String(params.id);
      const stored: SetEntry = {
        ...body,
        id,
        created_at: "2026-12-13T08:24:10.000Z",
        updated_at: "2026-12-13T08:24:10.000Z",
      };
      const at = sets.findIndex((s) => s.id === id);
      const status = at < 0 ? 201 : 200;
      if (at < 0) sets.push(stored);
      else sets[at] = stored;
      puts.push({ id, body, status });
      return HttpResponse.json(stored, { status });
    }),
  );
  return puts;
}

async function renderLog(
  at = "/workouts/019a0f40-0000-7000-8000-000000000001/log",
) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/workouts/:id/log", name: "log", component: LogPage },
      { path: "/workouts/:id", name: "workout", component: { template: "" } },
    ],
  });
  await router.push(at);
  const pinia = createPinia();
  const queryClient = new QueryClient();
  render(LogPage, {
    global: {
      plugins: [i18n, router, pinia, [VueQueryPlugin, { queryClient }]],
    },
  });
  outbox = useOutbox(pinia);
  return { router, queryClient, timer: useRestTimer(pinia) };
}

// Logs every planned set at its target in one tap each.
async function logThePlan(user: ReturnType<typeof userEvent.setup>) {
  for (const [i, reps] of next.per_set.entries())
    await user.click(
      await screen.findByRole("button", {
        name: `Log set ${i + 1} · ${reps} reps`,
      }),
    );
}

const uuid =
  /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;

function rows(): HTMLElement[] {
  return within(screen.getByRole("list", { name: "Sets" })).getAllByRole(
    "listitem",
  );
}

// The stepper at 8, typed by the owner when there is no target.
async function stepperAt8(user: ReturnType<typeof userEvent.setup>) {
  await user.click(
    await screen.findByRole("spinbutton", { name: /^Set 1 reps/ }),
  );
  await user.keyboard("8");
}

// The browser's view of the network, which the outbox and TanStack Query both follow.
function goOffline() {
  vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
  window.dispatchEvent(new Event("offline"));
}
function goOnline() {
  vi.spyOn(navigator, "onLine", "get").mockReturnValue(true);
  window.dispatchEvent(new Event("online"));
}
afterEach(() => {
  vi.restoreAllMocks();
});

const envelope = (code: string) => ({
  error: { code, message_key: `api.error.${code}`, fields: [] },
});

describe("LogPage offline", () => {
  it("keeps sets logged offline as Waiting to sync and sends them in order", async () => {
    const puts = serve();
    const user = userEvent.setup();
    await renderLog();
    await screen.findByRole("list", { name: "Sets" });
    goOffline();
    for (const n of [1, 2])
      await user.click(
        await screen.findByRole("button", {
          name: `Log set ${n} · ${next.per_set[n - 1]} reps`,
        }),
      );
    expect(
      rows()
        .slice(0, 3)
        .map((r) => r.textContent),
      "both sets show at once, waiting, and set 3 is next",
    ).toEqual([
      `Set 1${next.per_set[0]}repsWaiting to sync`,
      `Set 2${next.per_set[1]}repsWaiting to sync`,
      `Set 3${next.per_set[2]}repsNow`,
    ]);
    expect(puts, "nothing leaves while offline").toEqual([]);

    goOnline();
    await waitFor(() =>
      expect(rows()[1]).toHaveTextContent(/^Set 2\d+repsSaved$/),
    );
    expect(rows()[0]).toHaveTextContent(/^Set 1\d+repsSaved$/);
    expect(
      puts.map((p) => [p.body.position, p.status]),
      "sent once each, in the order logged",
    ).toEqual([
      [0, 201],
      [1, 201],
    ]);
  });

  it("keeps a set waiting to sync when the workout refetches without it", async () => {
    const puts = serve();
    let answer = () => {};
    const held = new Promise<void>((resolve) => (answer = resolve));
    // Returning nothing passes the PUT on to serve()'s handler once it is let go.
    server.use(
      http.put("*/api/v1/sets/:id", async () => {
        await held;
      }),
    );
    const user = userEvent.setup();
    const { queryClient } = await renderLog();
    await user.click(
      await screen.findByRole("button", {
        name: `Log set 1 · ${next.per_set[0]} reps`,
      }),
    );
    await queryClient.refetchQueries();
    expect(
      rows()[0],
      "the server has not got it yet, but the outbox has",
    ).toHaveTextContent(/^Set 1\d+repsWaiting to sync$/);
    answer();
    await waitFor(() =>
      expect(rows()[0]).toHaveTextContent(/^Set 1\d+repsSaved$/),
    );
    expect(puts.map((p) => p.status)).toEqual([201]);
  });

  it("shows a set refused with 400 as Not saved, sends the next, and retries it", async () => {
    const puts = serve();
    let refuse = true;
    server.use(
      http.put("*/api/v1/sets/:id", () => {
        if (!refuse) return;
        refuse = false;
        return HttpResponse.json(envelope("bad_request"), { status: 400 });
      }),
    );
    const user = userEvent.setup();
    await renderLog();
    await user.click(
      await screen.findByRole("button", {
        name: `Log set 1 · ${next.per_set[0]} reps`,
      }),
    );
    await waitFor(() => expect(rows()[0]).toHaveTextContent(/Not saved/));
    await user.click(
      await screen.findByRole("button", {
        name: `Log set 2 · ${next.per_set[1]} reps`,
      }),
    );
    await waitFor(() =>
      expect(rows()[1]).toHaveTextContent(/^Set 2\d+repsSaved$/),
    );
    expect(
      rows()[0],
      "the refused set stays in the list, not saved (ADR-0007)",
    ).toHaveTextContent(/^Set 1\d+repsNot saved/);

    await user.click(
      within(rows()[0]!).getByRole("button", { name: "Retry set 1" }),
    );
    await waitFor(() =>
      expect(rows()[0]).toHaveTextContent(/^Set 1\d+repsSaved$/),
    );
    expect(
      puts.map((p) => [p.body.position, p.status]),
      "set 2 went while set 1 waited for Retry",
    ).toEqual([
      [1, 201],
      [0, 201],
    ]);
  });
});

describe("LogPage", () => {
  it("opens with the targets of the prefill", async () => {
    const asOf: string[] = [];
    serve(targetPrefill(), { asOf });
    await renderLog();
    await screen.findByRole("list", { name: "Sets" });
    expect(
      rows().map((r) => r.textContent),
      "every planned set shows next_session.per_set, set 1 current",
    ).toEqual(
      next.per_set.map((n, i) => `Set ${i + 1}${n}reps${i === 0 ? "Now" : ""}`),
    );
    expect(
      screen.getByRole("spinbutton", { name: /^Set 1 reps/ }),
      "the stepper starts at set 1's target",
    ).toHaveAttribute("aria-valuenow", String(next.per_set[0]));
    expect(
      screen.getByText(`Workout · target ${next.total} reps`),
    ).toBeInTheDocument();
    expect(
      screen.getByText(`Last time ${next.last_value} in total`),
    ).toBeInTheDocument();
    expect(asOf, "as_of is the browser's clock").toEqual([
      "2026-12-13T08:24:10.000Z",
    ]);
  });

  it("with no target, starts each set at the one before it", async () => {
    serve(defaultsPrefill());
    const user = userEvent.setup();
    await renderLog();
    await screen.findByRole("list", { name: "Sets" });
    expect(rows()[1], "no target to show").toHaveTextContent(/^Set 2$/);
    expect(screen.getByText("Workout")).toBeInTheDocument();
    await stepperAt8(user);
    await user.click(
      screen.getByRole("button", { name: "Log set 1 · 8 reps" }),
    );
    expect(
      await screen.findByRole("spinbutton", { name: /^Set 2 reps/ }),
    ).toHaveAttribute("aria-valuenow", "8");
  });

  it("logs each set on the side the plan gives it", async () => {
    // After a long gap the plan repeats last session's sets, one side at a time.
    const repeat = targetPrefill();
    repeat.source = "last_session";
    repeat.sets = repeat.sets.map((s, i) => ({
      ...s,
      side: i % 2 ? "right" : "left",
    }));
    const puts = serve(repeat, {
      exercise: { ...pullUp, laterality: "unilateral" },
    });
    const user = userEvent.setup();
    await renderLog();
    for (const n of [1, 2]) {
      await user.click(
        await screen.findByRole("button", { name: `Log set ${n} · 8 reps` }),
      );
    }
    await waitFor(() => expect(puts).toHaveLength(2));
    expect(puts.map((p) => p.body.side)).toEqual(["left", "right"]);
  });

  it("keeps the stepper where the owner put it when the workout refetches", async () => {
    let release = () => {};
    const refetched = new Promise<void>((resolve) => (release = resolve));
    serve(targetPrefill(), { refetched });
    const user = userEvent.setup();
    await renderLog();
    await user.click(
      await screen.findByRole("button", { name: "Log set 1 · 8 reps" }),
    );
    await user.click(screen.getByRole("button", { name: "One rep fewer" }));
    release();
    await screen.findByRole("heading", { level: 1, name: "Chin-up" });
    expect(
      screen.getByRole("spinbutton", { name: /^Set 2 reps/ }),
      "the refetch after set 1 left set 2 at the value the owner chose",
    ).toHaveAttribute("aria-valuenow", String(next.per_set[1]! - 1));
  });

  it("logs the current set in one tap", async () => {
    const puts = serve();
    const user = userEvent.setup();
    await renderLog();
    await screen.findByRole("list", { name: "Sets" });
    expect(rows(), "the five planned sets of the exercise").toHaveLength(5);
    expect(rows()[0], "set 1 is current").toHaveTextContent(/Now$/);

    await user.click(
      screen.getByRole("button", { name: "Log set 1 · 8 reps" }),
    );
    await waitFor(() => expect(puts).toHaveLength(1));
    expect(puts[0]!.id, "the client chooses a UUIDv7 id").toMatch(uuid);
    expect(puts[0]!.body).toEqual({
      workout_exercise_id: entryId,
      position: 0,
      kind: "work",
      reps: 8,
      duration_ms: null,
      load_g: null,
      side: "none",
      rir: null,
      completed_at: "2026-12-13T08:24:10.000Z",
    });
    expect(puts[0]!.status).toBe(201);
    await waitFor(() =>
      expect(rows()[0], "set 1 shows its value and Saved").toHaveTextContent(
        "Set 18repsSaved",
      ),
    );
    expect(rows()[1], "set 2 becomes current").toHaveTextContent(
      `Set 2${next.per_set[1]}repsNow`,
    );
    expect(
      screen.getByRole("spinbutton", { name: /^Set 2 reps/ }),
      "set 2 starts at its target",
    ).toHaveAttribute("aria-valuenow", String(next.per_set[1]));
  });

  it("saves 6 after minus twice, in three interactions", async () => {
    const puts = serve();
    const user = userEvent.setup();
    await renderLog();
    await user.click(
      await screen.findByRole("button", { name: "Log set 1 · 8 reps" }),
    );
    await screen.findByRole("spinbutton", { name: /^Set 2 reps/ });

    await user.click(screen.getByRole("button", { name: "One rep fewer" }));
    await user.click(screen.getByRole("button", { name: "One rep fewer" }));
    await user.click(
      screen.getByRole("button", { name: "Log set 2 · 6 reps" }),
    );
    await waitFor(() => expect(puts).toHaveLength(2));
    expect(puts[1]!.body).toMatchObject({ position: 1, reps: 6, rir: null });
    expect(
      await screen.findByRole("spinbutton", { name: /^Set 3 reps/ }),
      "set 3 starts at its target, not at the 6 just logged",
    ).toHaveAttribute("aria-valuenow", String(next.per_set[2]));
  });

  it("corrects a logged set under the same id", async () => {
    const puts = serve();
    const user = userEvent.setup();
    await renderLog();
    await user.click(
      await screen.findByRole("button", { name: "Log set 1 · 8 reps" }),
    );
    await screen.findByRole("spinbutton", { name: /^Set 2 reps/ });

    await user.click(screen.getByRole("button", { name: /^Set 1/ }));
    const stepper = screen.getByRole("spinbutton", { name: /^Set 1 reps/ });
    expect(stepper, "the logged value opens in the stepper").toHaveAttribute(
      "aria-valuenow",
      "8",
    );
    await user.click(screen.getByRole("button", { name: "One rep more" }));
    await user.click(screen.getByRole("radio", { name: "2" }));
    await user.click(
      screen.getByRole("button", { name: "Log set 1 · 9 reps" }),
    );
    await waitFor(() => expect(puts).toHaveLength(2));
    expect(puts[1]!.id, "a correction sends the same id").toBe(puts[0]!.id);
    expect(puts[1]!.body).toMatchObject({
      position: 0,
      reps: 9,
      rir: 2,
      completed_at: "2026-12-13T08:24:10.000Z",
    });
    expect(puts[1]!.status).toBe(200);
    await waitFor(() => expect(rows()[0]).toHaveTextContent("Set 19repsSaved"));
    expect(
      screen.getByRole("spinbutton", { name: /^Set 2 reps/ }),
      "after a correction the next set is current again",
    ).toBeInTheDocument();
  });
  it("counts down the exercise's rest after set 1, +30 s and Skip", async () => {
    // Pull-up's default_rest_s is 120 and its workout exercise has rest_target_s = null.
    serve();
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    await renderLog();
    await screen.findByRole("list", { name: "Sets" });
    expect(
      screen.queryByRole("timer"),
      "no rest before the first set",
    ).not.toBeInTheDocument();
    await user.click(
      screen.getByRole("button", { name: "Log set 1 · 8 reps" }),
    );
    const timer = await screen.findByRole("timer", {
      name: "Rest after set 1",
    });
    expect(timer, "the rest starts at the exercise's 2:00").toHaveTextContent(
      "2:00",
    );
    await vi.advanceTimersByTimeAsync(10_000);
    expect(timer).toHaveTextContent("1:50");
    await user.click(within(timer).getByRole("button", { name: "+30 s" }));
    expect(timer, "+30 s grows the rest by 30 s").toHaveTextContent("2:20");
    await user.click(within(timer).getByRole("button", { name: "Skip" }));
    expect(
      screen.queryByRole("timer"),
      "Skip closes it",
    ).not.toBeInTheDocument();
  });

  it("restarts the rest when the next set is logged early", async () => {
    const puts = serve();
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    await renderLog();
    await user.click(
      await screen.findByRole("button", { name: "Log set 1 · 8 reps" }),
    );
    await vi.advanceTimersByTimeAsync(45_000);
    expect(screen.getByRole("timer")).toHaveTextContent("1:15");
    await user.click(
      screen.getByRole("button", {
        name: `Log set 2 · ${next.per_set[1]} reps`,
      }),
    );
    await waitFor(() => expect(puts, "the early set is saved").toHaveLength(2));
    expect(
      screen.getByRole("timer", { name: "Rest after set 2" }),
      "and the rest starts again from the target",
    ).toHaveTextContent("2:00");
  });

  it("rests for the workout exercise's own target when it has one", async () => {
    serve(targetPrefill(), { restTarget: 90 });
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    await renderLog();
    await user.click(
      await screen.findByRole("button", { name: "Log set 1 · 8 reps" }),
    );
    expect(
      await screen.findByRole("timer", { name: "Rest after set 1" }),
      "rest_target_s = 90 wins over the exercise's 120",
    ).toHaveTextContent("1:30");
  });

  it("keeps the rest running while a logged set is corrected", async () => {
    const puts = serve();
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    await renderLog();
    await user.click(
      await screen.findByRole("button", { name: "Log set 1 · 8 reps" }),
    );
    await vi.advanceTimersByTimeAsync(20_000);
    await user.click(screen.getByRole("button", { name: /^Set 1/ }));
    await user.click(
      screen.getByRole("button", { name: "Log set 1 · 8 reps" }),
    );
    await waitFor(() => expect(puts).toHaveLength(2));
    expect(
      screen.getByRole("timer", { name: "Rest after set 1" }),
      "a correction is not a new set, so the rest goes on",
    ).toHaveTextContent("1:40");
  });
  it("finishes the workout after the last planned set", async () => {
    const patches: Patch[] = [];
    const puts = serve(targetPrefill(), { patches });
    const user = userEvent.setup();
    const { router, timer } = await renderLog();
    await logThePlan(user);
    await waitFor(() => expect(puts).toHaveLength(next.per_set.length));

    const finish = await screen.findByRole("button", {
      name: "Finish pull-up",
    });
    expect(
      screen.getByRole("button", { name: "Add another set" }),
      "the plan is done, so a set past it is offered",
    ).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: /^Log set/ }),
      "no set is left to log",
    ).not.toBeInTheDocument();
    expect(rows(), "no empty row past the plan").toHaveLength(
      next.per_set.length,
    );
    expect(timer.visible, "the rest after set 5 runs").toBe(true);

    await user.click(finish);
    await waitFor(() =>
      expect(router.currentRoute.value.name, "the Workout screen opens").toBe(
        "workout",
      ),
    );
    expect(patches).toEqual([
      {
        id: "019a0f40-0000-7000-8000-000000000001",
        body: { ended_at: "2026-12-13T08:24:10.000Z" },
      },
    ]);
    expect(router.currentRoute.value.params.id).toBe(
      "019a0f40-0000-7000-8000-000000000001",
    );
    expect(
      timer.visible,
      "a finished workout leaves no rest running for the next one (I18-4)",
    ).toBe(false);
  });

  it("logs a set past the plan with Add another set", async () => {
    const puts = serve();
    const user = userEvent.setup();
    await renderLog();
    await logThePlan(user);
    await user.click(
      await screen.findByRole("button", { name: "Add another set" }),
    );
    expect(rows()[5], "set 6 is current, past the plan").toHaveTextContent(
      /^Set 6.*Now$/,
    );
    await user.click(
      screen.getByRole("button", {
        name: `Log set 6 · ${next.per_set[4]} reps`,
      }),
    );
    await waitFor(() => expect(puts).toHaveLength(6));
    expect(puts[5]!.body).toMatchObject({
      position: 5,
      reps: next.per_set[4],
    });
    expect(
      await screen.findByRole("button", { name: "Finish pull-up" }),
      "after the extra set, Finish is offered again",
    ).toBeInTheDocument();
  });

  it("finishes early from the header", async () => {
    const patches: Patch[] = [];
    serve(targetPrefill(), { patches });
    const user = userEvent.setup();
    const { router } = await renderLog();
    await screen.findByRole("list", { name: "Sets" });
    await user.click(screen.getByRole("button", { name: "Finish" }));
    await waitFor(() => expect(router.currentRoute.value.name).toBe("workout"));
    expect(patches.map((p) => p.body)).toEqual([
      { ended_at: "2026-12-13T08:24:10.000Z" },
    ]);
  });
});

// 01, "set_entry" and I-05 to I-08: what a set records depends on how its exercise is done.
describe("LogPage for timed, loaded and one-sided exercises", () => {
  const plank = reference.analytics.exercises.plank;

  // Plank's plan as of the reference's as-of instant: NS-2's per-set seconds.
  function plankPrefill(): Prefill {
    return {
      source: "target",
      last: null,
      sets: plank.next_target.per_set.map((s, position) => ({
        position,
        reps: null,
        duration_ms: s * 1000,
        load_g: null,
        side: "none",
      })),
      rest_target_s: 60,
      target: {
        exercise_id: pullUp.id,
        name: "Plank",
        days_since_last: plank.days_since_last,
        last_value: plank.last.value,
        target_total: plank.next_target.total,
        per_set: plank.next_target.per_set,
        reason_key: "ns.reason.last_plus_one",
        not_trained_yet: [],
      },
    };
  }

  it("logs a 45 s plank set with the stepper in 5 s steps", async () => {
    const puts = serve(plankPrefill(), {
      exercise: { ...pullUp, name: "Plank", measure: "time" },
    });
    const user = userEvent.setup();
    await renderLog();
    const stepper = await screen.findByRole("spinbutton", {
      name: /^Set 1 time/,
    });
    // m:ss of reference.json's Plank target total (165 s) and last session value (160 s).
    expect(screen.getByText("Workout · target 2:45")).toBeInTheDocument();
    expect(screen.getByText("Last time 2:40 in total")).toBeInTheDocument();
    expect(stepper, "set 1 starts at its target in seconds").toHaveAttribute(
      "aria-valuenow",
      String(plank.next_target.per_set[0]),
    );
    expect(rows()[0], "the planned seconds read m:ss").toHaveTextContent(
      "Set 10:55Now",
    );

    await user.click(screen.getByRole("button", { name: "Five seconds less" }));
    await user.click(screen.getByRole("button", { name: "Five seconds less" }));
    expect(stepper, "two 5 s steps down from 55 s").toHaveTextContent("0:45");
    await user.click(screen.getByRole("button", { name: "Log set 1 · 0:45" }));
    await waitFor(() => expect(puts).toHaveLength(1));
    expect(puts[0]!.body, "I-07: a duration and no reps").toMatchObject({
      reps: null,
      duration_ms: 45_000,
      load_g: null,
      side: "none",
    });
    await waitFor(() => expect(rows()[0]).toHaveTextContent("Set 10:45Saved"));
  });

  it("stores +10 lb of added load as 4536 g and shows 10.0 lb again", async () => {
    const puts = serve(targetPrefill(), { unitSystem: "imperial" });
    const user = userEvent.setup();
    await renderLog();
    const load = await screen.findByRole("spinbutton", { name: /^Added load/ });
    expect(load, "a bodyweight set starts with no added load").toHaveAttribute(
      "aria-valuenow",
      "0",
    );
    await user.click(screen.getByRole("button", { name: "More load" }));
    await user.click(screen.getByRole("button", { name: "More load" }));
    expect(load, "two 5 lb steps").toHaveTextContent("10.0lb");
    await user.click(
      screen.getByRole("button", { name: "Log set 1 · 8 reps" }),
    );
    await waitFor(() => expect(puts).toHaveLength(1));
    expect(puts[0]!.body.load_g, "10 lb in whole grams").toBe(4_536);
    await waitFor(() =>
      expect(rows()[0], "the row shows the added load").toHaveTextContent(
        "Set 18reps+10.0 lbSaved",
      ),
    );

    await user.click(screen.getByRole("button", { name: /^Set 1/ }));
    expect(
      screen.getByRole("spinbutton", { name: /^Added load/ }),
      "the correction opens with the stored load in lb",
    ).toHaveTextContent("10.0lb");
  });

  it("starts an external exercise's load from the plan and sends it", async () => {
    const squat: Exercise = { ...pullUp, name: "Squat", load_mode: "external" };
    const plan = targetPrefill();
    plan.sets = plan.sets.map((s) => ({ ...s, load_g: 60_000 }));
    const puts = serve(plan, { exercise: squat });
    const user = userEvent.setup();
    await renderLog();
    const load = await screen.findByRole("spinbutton", { name: /^Load/ });
    expect(load, "the planned 60 kg").toHaveTextContent("60.0kg");
    await user.click(screen.getByRole("button", { name: "More load" }));
    expect(load, "one 2.5 kg step").toHaveTextContent("62.5kg");
    await user.click(
      screen.getByRole("button", { name: "Log set 1 · 8 reps" }),
    );
    await waitFor(() => expect(puts).toHaveLength(1));
    expect(puts[0]!.body.load_g, "I-08: the load is sent").toBe(62_500);
    await waitFor(() =>
      expect(
        rows()[0],
        "an external load reads without a plus",
      ).toHaveTextContent("Set 18reps62.5 kgSaved"),
    );
  });

  it("logs each side, then Left and Right as two rows", async () => {
    const plan = targetPrefill();
    plan.sets = plan.sets.map((s) => ({ ...s, side: "each" }));
    const puts = serve(plan, {
      exercise: { ...pullUp, name: "Pistol squat", laterality: "unilateral" },
    });
    const user = userEvent.setup();
    await renderLog();
    expect(
      await screen.findByRole("radio", { name: "Each side" }),
      "05: Each side is the default",
    ).toBeChecked();
    expect(
      screen
        .getAllByRole("radio")
        .map((r) => r.textContent?.trim())
        .slice(0, 3),
    ).toEqual(["Each side", "Left", "Right"]);
    await user.click(
      screen.getByRole("button", { name: "Log set 1 · 8 reps" }),
    );
    await user.click(screen.getByRole("radio", { name: "Left" }));
    await user.click(
      screen.getByRole("button", { name: "Log set 2 · 8 reps" }),
    );
    await user.click(screen.getByRole("radio", { name: "Right" }));
    await user.click(
      screen.getByRole("button", { name: "Log set 3 · 8 reps" }),
    );
    await waitFor(() => expect(puts).toHaveLength(3));
    expect(puts.map((p) => p.body.side)).toEqual(["each", "left", "right"]);
    await waitFor(() =>
      expect(
        rows()
          .slice(0, 3)
          .map((r) => r.textContent),
        "one row per side, each named; Each side needs no word",
      ).toEqual([
        "Set 18repsSaved",
        "Set 28repsLeftSaved",
        "Set 38repsRightSaved",
      ]),
    );
    expect(
      screen.getByRole("radio", { name: "Each side" }),
      "set 4 starts on its planned side again",
    ).toBeChecked();
  });
});

// 05, "Log session": one workout holds each exercise the owner adds, logged one at a time.
describe("LogPage with several exercises", () => {
  const dip = reference.analytics.exercises["bar-dip"];
  const workoutId = "019a0f40-0000-7000-8000-000000000001";
  const barDip: Exercise = {
    ...pullUp,
    id: "019a0f3f-0000-7000-8000-000000000002",
    name: "Bar dip",
    default_rest_s: 90,
  };
  const plank: Exercise = {
    ...pullUp,
    id: "019a0f3f-0000-7000-8000-000000000003",
    name: "Plank",
    measure: "time",
  };
  const dipEntryId = "019a0f41-0000-7000-8000-000000000002";

  // Bar dip's plan as of the reference's as-of instant: NS-2's target of 5 × 10.
  function dipPrefill(): Prefill {
    return {
      source: "target",
      last: null,
      sets: dip.next_target.per_set.map((reps, position) => ({
        position,
        reps,
        duration_ms: null,
        load_g: null,
        side: "none",
      })),
      rest_target_s: 90,
      target: {
        exercise_id: barDip.id,
        name: "Bar dip",
        days_since_last: dip.days_since_last,
        last_value: dip.last.value,
        target_total: dip.next_target.total,
        per_set: dip.next_target.per_set,
        reason_key: "ns.reason.last_plus_one",
        not_trained_yet: [],
      },
    };
  }

  function loggedSet(entry: string, position: number, reps: number): SetEntry {
    return {
      id: `019a0f42-0000-7000-8000-0000000000${entry === entryId ? 1 : 2}${position}`,
      workout_exercise_id: entry,
      position,
      kind: "work",
      reps,
      duration_ms: null,
      load_g: null,
      side: "none",
      rir: null,
      completed_at: "2026-12-13T08:22:00.000Z",
      created_at: "2026-12-13T08:22:00.000Z",
      updated_at: "2026-12-13T08:22:00.000Z",
    };
  }

  // Pull-up with the first `pullUpSets` sets of its plan logged, then Bar dip if withDip.
  function workoutOf(pullUpSets: number, withDip: boolean): Workout {
    const workout = startedWorkout();
    const [pull] = workout.exercises;
    pull!.sets = next.per_set
      .slice(0, pullUpSets)
      .map((reps, i) => loggedSet(entryId, i, reps));
    if (withDip)
      workout.exercises.push({
        ...pull!,
        id: dipEntryId,
        exercise_id: barDip.id,
        exercise_name: "Bar dip",
        position: 1,
        sets: [],
      });
    return workout;
  }

  type Write = { method: string; path: string; body: unknown; status: number };

  // A server that keeps the workout exercises and sets it is sent (04), in the order they arrive.
  function serveWorkout(workout: Workout, patches: Patch[] = []): Write[] {
    const writes: Write[] = [];
    const exercises = [pullUp, barDip, plank];
    const prefills: Record<string, Prefill> = {
      [pullUp.id]: targetPrefill(),
      [barDip.id]: dipPrefill(),
      [plank.id]: defaultsPrefill(),
    };
    server.use(
      http.get("*/api/v1/workouts/:id", () => HttpResponse.json(workout)),
      http.get("*/api/v1/exercises", () =>
        HttpResponse.json({ items: exercises }),
      ),
      http.get("*/api/v1/exercises/:id/prefill", ({ params }) =>
        HttpResponse.json(prefills[String(params.id)]),
      ),
      http.get("*/api/v1/exercises/:id", ({ params }) =>
        HttpResponse.json(exercises.find((e) => e.id === params.id)),
      ),
      http.get("*/api/v1/profile", () =>
        HttpResponse.json({
          id: "019a0f3e-0000-7000-8000-000000000001",
          username: "owner",
          time_zone: "Europe/Istanbul",
          unit_system: "metric",
          locale: "en-US",
          theme: "system",
          setup_completed_at: "2026-12-13T08:00:00.000Z",
        }),
      ),
      http.put(
        "*/api/v1/workout-exercises/:id",
        async ({ request, params }) => {
          const body = (await request.json()) as {
            exercise_id: string;
            position: number;
          };
          const id = String(params.id);
          const known = workout.exercises.some((e) => e.id === id);
          const entry = {
            ...workout.exercises[0]!,
            ...body,
            id,
            exercise_name: exercises.find((e) => e.id === body.exercise_id)!
              .name,
            rest_target_s: null,
            sets: [],
          };
          if (!known) workout.exercises.push(entry);
          const status = known ? 200 : 201;
          writes.push({
            method: "PUT",
            path: `workout-exercises/${id}`,
            body,
            status,
          });
          return HttpResponse.json(entry, { status });
        },
      ),
      http.put("*/api/v1/sets/:id", async ({ request, params }) => {
        const body = (await request.json()) as SetPut;
        const id = String(params.id);
        const stored: SetEntry = {
          ...body,
          id,
          created_at: "2026-12-13T08:24:10.000Z",
          updated_at: "2026-12-13T08:24:10.000Z",
        };
        workout.exercises
          .find((e) => e.id === body.workout_exercise_id)
          ?.sets.push(stored);
        writes.push({ method: "PUT", path: `sets/${id}`, body, status: 201 });
        return HttpResponse.json(stored, { status: 201 });
      }),
      http.patch("*/api/v1/workouts/:id", async ({ request, params }) => {
        const body = (await request.json()) as Record<string, unknown>;
        patches.push({ id: String(params.id), body });
        return HttpResponse.json({ ...workout, ...body });
      }),
    );
    return writes;
  }

  function exerciseRow() {
    return screen.queryByRole("radiogroup", { name: "Exercise" });
  }

  it("adds a second exercise to the same workout", async () => {
    const writes = serveWorkout(workoutOf(next.per_set.length, false));
    const user = userEvent.setup();
    const { router } = await renderLog();
    await screen.findByRole("button", { name: "Finish pull-up" });
    expect(exerciseRow(), "one exercise needs no switch").toBeNull();

    await user.click(screen.getByRole("button", { name: "Add exercise" }));
    await user.click(
      within(
        await screen.findByRole("dialog", { name: "Choose an exercise" }),
      ).getByRole("button", { name: "Bar dip" }),
    );

    await waitFor(() => expect(writes).toHaveLength(1));
    const [put] = writes;
    const id = put!.path.replace("workout-exercises/", "");
    expect(id, "the client makes the workout exercise's id").toMatch(uuid);
    expect(
      put,
      "Bar dip joins this workout after Pull-up, and is created",
    ).toEqual({
      method: "PUT",
      path: `workout-exercises/${id}`,
      body: { workout_id: workoutId, exercise_id: barDip.id, position: 1 },
      status: 201,
    });
    expect(
      await screen.findByRole("heading", { level: 1, name: "Bar dip" }),
    ).toBeInTheDocument();
    await waitFor(() =>
      expect(
        rows().map((r) => r.textContent),
        "Bar dip's planned sets from its prefill, set 1 current",
      ).toEqual(
        dip.next_target.per_set.map(
          (n, i) => `Set ${i + 1}${n}reps${i === 0 ? "Now" : ""}`,
        ),
      ),
    );
    expect(
      screen.getByText(`Workout · target ${dip.next_target.total} reps`),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("spinbutton", { name: /^Set 1 reps/ }),
      "Bar dip's set 1 starts at its target",
    ).toHaveAttribute("aria-valuenow", String(dip.next_target.per_set[0]));
    expect(
      router.currentRoute.value.query,
      "the new exercise is the one chosen",
    ).toEqual({ exercise: id });
    expect(
      within(exerciseRow()!).getByRole("radio", { name: "Bar dip" }),
    ).toBeChecked();
  });

  it("offers only the exercises not yet in the workout", async () => {
    serveWorkout(workoutOf(next.per_set.length, true));
    const user = userEvent.setup();
    await renderLog(`/workouts/${workoutId}/log?exercise=${entryId}`);
    await user.click(
      await screen.findByRole("button", { name: "Add exercise" }),
    );
    const dialog = await screen.findByRole("dialog", {
      name: "Choose an exercise",
    });
    expect(
      within(dialog)
        .getAllByRole("listitem")
        .map((o) => o.textContent?.trim()),
      "Pull-up and Bar dip are in the workout already",
    ).toEqual(["Plank"]);

    await user.click(within(dialog).getByRole("button", { name: "Plank" }));
    await user.click(
      within(
        await screen.findByRole("radiogroup", { name: "Exercise" }),
      ).getByRole("radio", { name: "Pull-up" }),
    );
    await screen.findByRole("button", { name: "Finish workout" });
    expect(
      screen.queryByRole("button", { name: "Add exercise" }),
      "every exercise is in the workout, so none is left to add",
    ).toBeNull();
  });

  it("shows Finish, Add another set and Add exercise once the plan is logged", async () => {
    serveWorkout(workoutOf(next.per_set.length - 1, false));
    const user = userEvent.setup();
    await renderLog();
    expect(
      screen.queryByRole("button", { name: "Add exercise" }),
      "not while a planned set is left",
    ).toBeNull();
    await user.click(
      await screen.findByRole("button", {
        name: `Log set ${next.per_set.length} · ${next.per_set.at(-1)} reps`,
      }),
    );
    const bar = (await screen.findByRole("button", { name: "Finish pull-up" }))
      .parentElement!;
    expect(
      within(bar)
        .getAllByRole("button")
        .map((b) => b.textContent?.trim()),
      "Finish first, then the two ways to go on",
    ).toEqual(["Finish pull-up", "Add another set", "Add exercise"]);
  });

  it("switches between the workout's exercises", async () => {
    serveWorkout(workoutOf(2, true));
    const user = userEvent.setup();
    const { router } = await renderLog();
    const choice = await screen.findByRole("radiogroup", { name: "Exercise" });
    expect(
      screen.getByRole("heading", { level: 1, name: "Bar dip" }),
    ).toBeInTheDocument();
    expect(
      within(choice)
        .getAllByRole("radio")
        .map((r) => [r.textContent?.trim(), r.getAttribute("aria-checked")]),
      "in position order, the latest selected",
    ).toEqual([
      ["Pull-up", "false"],
      ["Bar dip", "true"],
    ]);

    await user.click(within(choice).getByRole("radio", { name: "Pull-up" }));
    await screen.findByRole("heading", { level: 1, name: "Pull-up" });
    await waitFor(() =>
      expect(
        rows()
          .slice(0, 3)
          .map((r) => r.textContent),
        "Pull-up's logged sets, and its next set current",
      ).toEqual([
        `Set 1${next.per_set[0]}repsSaved`,
        `Set 2${next.per_set[1]}repsSaved`,
        `Set 3${next.per_set[2]}repsNow`,
      ]),
    );
    expect(
      screen.getByRole("spinbutton", { name: /^Set 3 reps/ }),
      "Pull-up goes on at set 3's target",
    ).toHaveAttribute("aria-valuenow", String(next.per_set[2]));
    expect(
      router.currentRoute.value.query,
      "the choice is in the query string",
    ).toEqual({ exercise: entryId });

    // A reload: the same address in a new app.
    const address = router.currentRoute.value.fullPath;
    cleanup();
    await renderLog(address);
    expect(
      within(
        await screen.findByRole("radiogroup", { name: "Exercise" }),
      ).getByRole("radio", { name: "Pull-up" }),
      "a reload keeps the choice",
    ).toBeChecked();
    expect(
      screen.getByRole("heading", { level: 1, name: "Pull-up" }),
    ).toBeInTheDocument();
  });

  it("leaves a correction open on one exercise behind on another", async () => {
    const writes = serveWorkout(workoutOf(2, true));
    const user = userEvent.setup();
    await renderLog(`/workouts/${workoutId}/log?exercise=${entryId}`);
    await user.click(await screen.findByRole("button", { name: /^Set 1/ }));
    await user.click(
      within(screen.getByRole("radiogroup", { name: "Exercise" })).getByRole(
        "radio",
        { name: "Bar dip" },
      ),
    );
    await user.click(
      await screen.findByRole("button", {
        name: `Log set 1 · ${dip.next_target.per_set[0]} reps`,
      }),
    );
    await waitFor(() => expect(writes).toHaveLength(1));
    expect(
      writes[0]!.path,
      "a new set, not Pull-up's set 1 moved to Bar dip",
    ).not.toBe(`sets/${loggedSet(entryId, 0, 0).id}`);
    expect(writes[0]!.body).toMatchObject({
      workout_exercise_id: dipEntryId,
      position: 0,
    });
  });

  it("finishes a workout of two exercises with Finish workout", async () => {
    const patches: Patch[] = [];
    const workout = workoutOf(next.per_set.length, true);
    workout.exercises[1]!.sets = dip.next_target.per_set.map((reps, i) =>
      loggedSet(dipEntryId, i, reps),
    );
    const writes = serveWorkout(workout, patches);
    const user = userEvent.setup();
    const { router } = await renderLog();
    expect(screen.queryByRole("button", { name: "Finish bar dip" })).toBeNull();
    await user.click(
      await screen.findByRole("button", { name: "Finish workout" }),
    );
    await waitFor(() => expect(router.currentRoute.value.name).toBe("workout"));
    expect(patches, "one PATCH ends the whole workout").toEqual([
      { id: workoutId, body: { ended_at: "2026-12-13T08:24:10.000Z" } },
    ]);
    expect(writes, "nothing else is written").toEqual([]);
  });

  it("keeps a set of another exercise that syncs while it is not shown", async () => {
    const writes = serveWorkout(workoutOf(2, true));
    const user = userEvent.setup();
    const { queryClient } = await renderLog(
      `/workouts/${workoutId}/log?exercise=${entryId}`,
    );
    const log3 = await screen.findByRole("button", {
      name: `Log set 3 · ${next.per_set[2]} reps`,
    });
    goOffline();
    await user.click(log3);
    const choice = screen.getByRole("radiogroup", { name: "Exercise" });
    await user.click(within(choice).getByRole("radio", { name: "Bar dip" }));
    await screen.findByRole("heading", { level: 1, name: "Bar dip" });

    // Back online, the workout refetches before the server has Pull-up's set 3.
    let answer = () => {};
    const held = new Promise<void>((resolve) => (answer = resolve));
    server.use(
      http.put("*/api/v1/sets/:id", async () => {
        await held;
      }),
    );
    goOnline();
    await queryClient.refetchQueries({ queryKey: ["workouts"] });
    answer();
    await waitFor(() => expect(writes).toHaveLength(1));
    await user.click(within(choice).getByRole("radio", { name: "Pull-up" }));
    await waitFor(() =>
      expect(
        rows()[2],
        "set 3 synced while Bar dip was shown, and Pull-up still has it",
      ).toHaveTextContent(/^Set 3\d+repsSaved$/),
    );
  });

  it("adds an exercise offline and sends it before its sets", async () => {
    const writes = serveWorkout(workoutOf(next.per_set.length, false));
    const user = userEvent.setup();
    const { queryClient } = await renderLog();
    await screen.findByRole("button", { name: "Finish pull-up" });
    goOffline();
    await user.click(screen.getByRole("button", { name: "Add exercise" }));
    await user.click(
      within(
        await screen.findByRole("dialog", { name: "Choose an exercise" }),
      ).getByRole("button", { name: "Bar dip" }),
    );
    await user.click(
      await screen.findByRole("button", {
        name: `Log set 1 · ${dip.next_target.per_set[0]} reps`,
      }),
    );
    expect(rows()[0]).toHaveTextContent(/^Set 1\d+repsWaiting to sync$/);
    expect(writes, "nothing leaves while offline").toEqual([]);

    // Back online, the workout refetches before the server has the workout exercise.
    let answer = () => {};
    const held = new Promise<void>((resolve) => (answer = resolve));
    server.use(
      http.put("*/api/v1/workout-exercises/:id", async () => {
        await held;
      }),
    );
    goOnline();
    await queryClient.refetchQueries({ queryKey: ["workouts"] });
    expect(
      screen.getByRole("heading", { level: 1, name: "Bar dip" }),
      "a workout exercise still in the outbox stays on screen",
    ).toBeInTheDocument();
    // The workout's refetch after the exercise is sent answers only once the test lets it.
    let reply = () => {};
    const replied = new Promise<void>((resolve) => (reply = resolve));
    server.use(
      http.get("*/api/v1/workouts/:id", async () => {
        await replied;
      }),
    );
    answer();
    await waitFor(() => expect(writes.length).toBeGreaterThanOrEqual(1));
    expect(
      screen.getByRole("heading", { level: 1, name: "Bar dip" }),
      "sent, it stays under its name until the server's copy arrives",
    ).toBeInTheDocument();
    reply();
    await waitFor(() =>
      expect(rows()[0]).toHaveTextContent(/^Set 1\d+repsSaved$/),
    );
    expect(
      writes.map((w) => [w.path.split("/")[0], w.status]),
      "the workout exercise first, then its set, each once",
    ).toEqual([
      ["workout-exercises", 201],
      ["sets", 201],
    ]);
    expect(
      screen.getByRole("heading", { level: 1, name: "Bar dip" }),
    ).toBeInTheDocument();
  });
});
