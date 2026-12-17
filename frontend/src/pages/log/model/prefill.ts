import type { Prefill, SetEntry } from "@/shared/api";

export interface SetRow {
  position: number;
  reps: number | null;
  status: "saved" | "pending" | "current" | "upcoming";
}

// Every planned and logged set, and the current one past the plan when "Add another set" opened it;
// current is null while the owner is about to finish. A set not logged shows its target.
export function setRows(
  prefill: Prefill,
  logged: SetEntry[],
  current: number | null,
  waiting: (set: SetEntry) => boolean,
): SetRow[] {
  const next = logged.reduce((n, s) => Math.max(n, s.position + 1), 0);
  const planned = Math.max(prefill.sets.length, next, (current ?? -1) + 1);
  return Array.from({ length: planned }, (_, position) => {
    const set = logged.find((s) => s.position === position);
    let status: SetRow["status"] = "upcoming";
    if (position === current) status = "current";
    else if (set && waiting(set)) status = "pending";
    else if (set) status = "saved";
    const reps = set ? set.reps : (prefill.sets[position]?.reps ?? null);
    return { position, reps, status };
  });
}

// The set's target; without one, the value of the set before it, as the owner is likely to repeat it.
export function startValue(
  prefill: Prefill | undefined,
  logged: SetEntry[],
  position: number,
): number {
  return (
    prefill?.sets[position]?.reps ??
    logged.find((s) => s.position === position - 1)?.reps ??
    0
  );
}
