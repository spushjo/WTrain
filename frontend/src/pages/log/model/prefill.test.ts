import { describe, expect, it } from "vitest";
import type { Prefill, SetEntry } from "@/shared/api";
import reference from "../../../../../tools/reference/expected/reference.json";
import { loadToSend, setRows, startSet } from "./prefill";

const perSet = reference.analytics.next_session.per_set;

function prefillOf(reps: (number | null)[]): Prefill {
  return {
    source: reps.includes(null) ? "defaults" : "target",
    last: null,
    sets: reps.map((n, position) => ({
      position,
      reps: n,
      duration_ms: null,
      load_g: null,
      side: "none",
    })),
    rest_target_s: 120,
    target: null,
  };
}

function logged(
  position: number,
  reps: number | null,
  more: Partial<SetEntry> = {},
): SetEntry {
  return {
    id: `019a0f42-0000-7000-8000-00000000000${position}`,
    workout_exercise_id: "019a0f41-0000-7000-8000-000000000001",
    position,
    kind: "work",
    reps,
    duration_ms: null,
    load_g: null,
    side: "none",
    rir: null,
    completed_at: "2026-12-13T09:05:00.000Z",
    created_at: "2026-12-13T09:05:00.000Z",
    updated_at: "2026-12-13T09:05:00.000Z",
    ...more,
  };
}

// Plank's plan: NS-2's per-set seconds (reference.json), stored as duration_ms.
const plankSeconds = reference.analytics.exercises.plank.next_target.per_set;
function plankPlan(): Prefill {
  return {
    ...prefillOf(plankSeconds.map(() => null)),
    sets: plankSeconds.map((s, position) => ({
      position,
      reps: null,
      duration_ms: s * 1000,
      load_g: null,
      side: "none",
    })),
  };
}

describe("prefill", () => {
  it("maps Prefill to the set list", () => {
    const sets = [logged(0, 9), logged(1, 7)];
    const waiting = (s: { position: number }) =>
      s.position === 1 ? "pending" : null;
    expect(
      setRows(prefillOf(perSet), sets, 2, waiting),
      "logged sets keep their value, the rest show next_session.per_set",
    ).toEqual([
      { position: 0, value: 9, loadG: null, side: "none", status: "saved" },
      { position: 1, value: 7, loadG: null, side: "none", status: "pending" },
      ...[2, 3, 4].map((position) => ({
        position,
        value: perSet[position],
        loadG: null,
        side: "none",
        status: position === 2 ? "current" : "upcoming",
      })),
    ]);
  });

  it("adds a row past the plan and shows no target where there is none", () => {
    const sets = [0, 1, 2].map((p) => logged(p, 5));
    expect(
      setRows(prefillOf([null, null, null]), sets, 3, () => null).map((r) => [
        r.value,
        r.status,
      ]),
      "three defaults logged, so a fourth row is current without a target",
    ).toEqual([
      [5, "saved"],
      [5, "saved"],
      [5, "saved"],
      [null, "current"],
    ]);
  });

  it("with no current set, lists what is planned and logged and nothing past it", () => {
    const planned = [0, 1, 2].map((p) => logged(p, 5));
    expect(
      setRows(prefillOf([5, 5, 5]), planned, null, () => null).map(
        (r) => r.status,
      ),
      "the plan is logged and the owner is about to finish: no empty fourth row",
    ).toEqual(["saved", "saved", "saved"]);
    expect(
      setRows(prefillOf([5, 5]), planned, null, () => null),
      "a set added past the plan stays listed",
    ).toHaveLength(3);
  });

  it("lists a timed exercise in seconds with each set's load and side", () => {
    const sets = [
      logged(0, null, { duration_ms: 45_000, load_g: 4_536, side: "left" }),
    ];
    expect(
      setRows(plankPlan(), sets, 1, () => null).slice(0, 2),
      "a logged 45 s set keeps its load and side; set 2 shows its planned seconds",
    ).toEqual([
      { position: 0, value: 45, loadG: 4_536, side: "left", status: "saved" },
      {
        position: 1,
        value: plankSeconds[1],
        loadG: null,
        side: "none",
        status: "current",
      },
    ]);
  });

  it("starts the stepper at the set's target, else at the set before it", () => {
    expect(startSet(prefillOf(perSet), [logged(0, 6)], 1, "none").value).toBe(
      perSet[1],
    );
    expect(
      startSet(prefillOf([null, null]), [logged(0, 6)], 1, "none").value,
      "no target: the value of set 1",
    ).toBe(6);
    expect(
      startSet(prefillOf([null]), [], 0, "none"),
      "nothing to go by: zero, no load, the exercise's side",
    ).toEqual({ value: 0, loadG: null, side: "none" });
    expect(
      startSet(undefined, [logged(0, 6)], 1, "none").value,
      "before the prefill arrives",
    ).toBe(6);
  });

  it("starts a timed set at its planned seconds", () => {
    expect(
      startSet(plankPlan(), [], 0, "none").value,
      "Plank's set 1 target in seconds, not milliseconds",
    ).toBe(plankSeconds[0]);
    expect(
      startSet(
        prefillOf([null, null]),
        [logged(0, null, { duration_ms: 45_000 })],
        1,
        "none",
      ).value,
      "no target: the seconds of set 1",
    ).toBe(45);
  });

  it("starts the load and side from the plan, else from the set before", () => {
    const plan = prefillOf([8, 8, null]);
    plan.sets[1] = { ...plan.sets[1]!, load_g: 10_000, side: "right" };
    const before = logged(1, 8, { load_g: 5_000, side: "left" });
    expect(
      startSet(plan, [before], 1, "each"),
      "the planned load and side of set 2",
    ).toEqual({ value: 8, loadG: 10_000, side: "right" });
    expect(
      startSet(prefillOf([null, null]), [before], 2, "each"),
      "set 3, past the plan, repeats the load and side of set 2",
    ).toEqual({ value: 8, loadG: 5_000, side: "left" });
    expect(
      startSet(undefined, [], 0, "each"),
      "nothing to go by: the side the exercise's laterality gives",
    ).toEqual({ value: 0, loadG: null, side: "each" });
  });

  it("sends the load shown in grams, keeping a load the owner left as it was", () => {
    expect(
      loadToSend(10, null, "imperial", false),
      "+10 lb of added load is 4536 g",
    ).toBe(4_536);
    expect(
      loadToSend(132.3, 60_000, "imperial", true),
      "a planned 60 kg shown as 132.3 lb stays 60 000 g, not 60 010 g",
    ).toBe(60_000);
    expect(
      loadToSend(137.3, 60_000, "imperial", true),
      "a changed load is what the owner sees",
    ).toBe(62_278);
    expect(
      loadToSend(0, null, "metric", false),
      "01: no added load on a bodyweight set is null",
    ).toBeNull();
    expect(
      loadToSend(0, null, "metric", true),
      "I-08: an external set always sends a load",
    ).toBe(0);
  });
});
