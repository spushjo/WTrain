import type { Exercise } from "@/shared/api";

// The picker's order (05, "exercise-picker"): longest since last trained first, never trained last.
// The sort is stable, so ties keep the list's name order.
export function byDaysSince(exercises: readonly Exercise[]): Exercise[] {
  const rank = (e: Exercise) => e.last_trained_local_date ?? "9999-12-31";
  return [...exercises].sort((a, b) => rank(a).localeCompare(rank(b)));
}
