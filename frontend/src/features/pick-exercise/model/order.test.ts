import { describe, expect, it } from "vitest";
import type { Exercise } from "@/shared/api";
import { byDaysSince } from "./order";

function trained(name: string, last: string | null): Exercise {
  return {
    id: name,
    name,
    laterality: "bilateral",
    measure: "reps",
    load_mode: "bodyweight",
    default_sets: 5,
    default_rest_s: 120,
    archived: false,
    session_count: last ? 1 : 0,
    last_trained_local_date: last,
    created_at: "2026-12-13T08:20:00.000Z",
    updated_at: "2026-12-13T08:20:00.000Z",
  };
}

describe("byDaysSince", () => {
  it("puts the longest untrained first and never-trained ones last, by name", () => {
    const byName = [
      trained("Bar dip", "2026-12-10"),
      trained("L-sit", null),
      trained("Pistol squat", "2026-12-09"),
      trained("Plank", null),
      trained("Pull-up", "2026-12-04"),
    ];
    expect(byDaysSince(byName).map((e) => e.name)).toEqual([
      "Pull-up",
      "Pistol squat",
      "Bar dip",
      "L-sit",
      "Plank",
    ]);
  });
});
