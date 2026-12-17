import { describe, expect, it } from "vitest";
import type { Prefill, SetEntry } from "@/shared/api";
import reference from "../../../../../tools/reference/expected/reference.json";
import { setRows, startValue } from "./prefill";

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

function logged(position: number, reps: number): SetEntry {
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
  };
}

describe("prefill", () => {
  it("maps Prefill to the set list", () => {
    const sets = [logged(0, 9), logged(1, 7)];
    const waiting = (s: SetEntry) => s.position === 1;
    expect(
      setRows(prefillOf(perSet), sets, 2, waiting),
      "logged sets keep their value, the rest show next_session.per_set",
    ).toEqual([
      { position: 0, reps: 9, status: "saved" },
      { position: 1, reps: 7, status: "pending" },
      { position: 2, reps: perSet[2], status: "current" },
      { position: 3, reps: perSet[3], status: "upcoming" },
      { position: 4, reps: perSet[4], status: "upcoming" },
    ]);
  });

  it("adds a row past the plan and shows no target where there is none", () => {
    const sets = [0, 1, 2].map((p) => logged(p, 5));
    expect(
      setRows(prefillOf([null, null, null]), sets, 3, () => false).map((r) => [
        r.reps,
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
      setRows(prefillOf([5, 5, 5]), planned, null, () => false).map(
        (r) => r.status,
      ),
      "the plan is logged and the owner is about to finish: no empty fourth row",
    ).toEqual(["saved", "saved", "saved"]);
    expect(
      setRows(prefillOf([5, 5]), planned, null, () => false),
      "a set added past the plan stays listed",
    ).toHaveLength(3);
  });

  it("starts the stepper at the set's target, else at the set before it", () => {
    expect(startValue(prefillOf(perSet), [logged(0, 6)], 1)).toBe(perSet[1]);
    expect(
      startValue(prefillOf([null, null]), [logged(0, 6)], 1),
      "no target: the value of set 1",
    ).toBe(6);
    expect(startValue(prefillOf([null]), [], 0), "nothing to go by").toBe(0);
    expect(
      startValue(undefined, [logged(0, 6)], 1),
      "before the prefill arrives",
    ).toBe(6);
  });
});
