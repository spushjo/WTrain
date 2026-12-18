import type { Prefill, PrefillSet } from "@/shared/api";
import { gramsOf, massValue } from "@/shared/lib";
import type { LoggedSet, QueueState } from "./queued";

// value is reps, or seconds for a timed exercise: what the stepper and the list show.
export interface SetRow {
  position: number;
  value: number | null;
  loadG: number | null;
  side: string;
  status: "saved" | QueueState | "current" | "upcoming";
}

export interface SetStart {
  value: number;
  loadG: number | null;
  side: string;
}

// A set has reps or a duration, never both (I-06, I-07); a planned set without a target has neither.
export function measured(
  set: Pick<PrefillSet, "reps" | "duration_ms">,
): number | null {
  if (set.reps !== null) return set.reps;
  return set.duration_ms === null ? null : Math.round(set.duration_ms / 1000);
}

// Every planned and logged set, and the current one past the plan when "Add another set" opened it;
// current is null while the owner is about to finish. A set not logged shows its target.
export function setRows(
  prefill: Prefill,
  logged: LoggedSet[],
  current: number | null,
  queued: (set: LoggedSet) => QueueState | null,
): SetRow[] {
  const next = logged.reduce((n, s) => Math.max(n, s.position + 1), 0);
  const planned = Math.max(prefill.sets.length, next, (current ?? -1) + 1);
  return Array.from({ length: planned }, (_, position) => {
    const set = logged.find((s) => s.position === position);
    let status: SetRow["status"] = "upcoming";
    if (position === current) status = "current";
    else if (set) status = queued(set) ?? "saved";
    const shown = set ?? prefill.sets[position];
    return {
      position,
      value: shown ? measured(shown) : null,
      loadG: shown?.load_g ?? null,
      side: shown?.side ?? "none",
      status,
    };
  });
}

// The set's target; without one, the set before it, as the owner is likely to repeat it. side is the
// default the exercise's laterality gives (I-05).
export function startSet(
  prefill: Prefill | undefined,
  logged: LoggedSet[],
  position: number,
  side: string,
): SetStart {
  const planned = prefill?.sets[position];
  const before = logged.find((s) => s.position === position - 1);
  return {
    value: (planned && measured(planned)) ?? (before && measured(before)) ?? 0,
    loadG: planned?.load_g ?? before?.load_g ?? null,
    side: planned?.side ?? before?.side ?? side,
  };
}

// One decimal of a pound is 45 g, so a stored or planned load goes back as its own grams unless the
// owner moved it. No added load on a bodyweight set is null (01, "set_entry").
export function loadToSend(
  shown: number,
  start: number | null,
  unitSystem: string,
  external: boolean,
): number | null {
  if (start !== null && shown === massValue(start, unitSystem)) return start;
  return external || shown > 0 ? gramsOf(shown, unitSystem) : null;
}
