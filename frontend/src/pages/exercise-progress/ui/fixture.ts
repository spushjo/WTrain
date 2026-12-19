import {
  type Exercise,
  type ExerciseAnalytics,
  ExerciseAnalyticsSchema,
} from "@/shared/api";
import history from "../../../../../tests/testdata/history/history.json";
import reference from "../../../../../tools/reference/expected/reference.json";

// For tests and stories only: F-041's answer for a fixture exercise, field by field from
// reference.json as of its as-of instant, so no expected number is computed here.
type Key = keyof typeof reference.analytics.exercises;
const reasonKeys: Record<string, string> = {
  "last total + 1": "ns.reason.last_plus_one",
  "best of the last 3 sessions": "ns.reason.best_of_last3",
  "re-entry after a long gap: repeat the last total": "ns.reason.reentry",
};

export function fixtureExercise(key: Key): Exercise {
  const { key: id, ...e } = history.exercises.find((x) => x.key === key)!;
  return {
    ...e,
    id,
    archived: false,
    session_count: reference.analytics.exercises[key].sessions,
    last_trained_local_date: reference.analytics.exercises[key].last.date,
    created_at: "2026-09-28T06:00:00.000Z",
    updated_at: "2026-09-28T06:00:00.000Z",
  };
}

export function fixtureAnalytics(key: Key): ExerciseAnalytics {
  const ref = reference.analytics.exercises[key];
  const gaps = reference.analytics.gap_effect;
  const celebrated = new Set(
    ref.pr_events.filter((e) => !e.first_session).map((e) => e.date),
  );
  const events = ref.pr_events.map((e) => ({
    local_date: e.date,
    value: e.value,
    first_session: e.first_session,
  }));
  return ExerciseAnalyticsSchema.parse({
    exercise: fixtureExercise(key),
    series: ref.dates.map((local_date, i) => ({
      workout_id: `${key}-${i}`,
      local_date,
      value: ref.values[i],
      work_sets: ref.work_sets[i],
      is_pr: celebrated.has(local_date),
    })),
    skipped_sessions: 0,
    prs: { events, current: events.at(-1) },
    trend: {
      shown: ref.trend.shown,
      reliability: ref.trend.reliability,
      sessions: ref.sessions,
      span_days: ref.span_days,
      slope_per_week: ref.trend.slope_per_week,
      p25_per_week: ref.trend.slope_per_week_p25,
      p75_per_week: ref.trend.slope_per_week_p75,
      relative_pct_per_week: ref.trend.relative_pct_per_week,
    },
    plateau: {
      status: ref.plateau_now,
      since_local_date:
        ref.plateau_now === "plateau" ? ref.current_pr.date : null,
    },
    gaps: {
      events: ref.long_gaps.map((g) => ({
        from: g.from,
        to: g.to,
        days: g.days,
        value_before: g.value_before,
        value_after: g.value_after,
        delta: g.delta,
        delta_pct: g.delta_pct,
      })),
      event_count: gaps.event_count,
      aggregate: gaps.aggregate_shown
        ? {
            median_pct_after_long_gap: gaps.median_pct_after_long_gap,
            median_pct_after_normal_gap: gaps.median_pct_after_normal_gap,
          }
        : null,
    },
    weekly: [],
    days_since: ref.days_since_last,
    next_target: {
      exercise_id: key,
      name: ref.name,
      days_since_last: ref.days_since_last,
      last_value: ref.last.value,
      target_total: ref.next_target.total,
      per_set: ref.next_target.per_set,
      reason_key: reasonKeys[ref.next_target.reason],
      not_trained_yet: [],
    },
  });
}

// An exercise the owner has created but never logged, as F-041 answers for it.
export function untrainedAnalytics(): ExerciseAnalytics {
  const pullUp = fixtureAnalytics("pull-up");
  return {
    ...pullUp,
    exercise: {
      ...pullUp.exercise,
      session_count: 0,
      last_trained_local_date: null,
    },
    series: [],
    prs: { events: [], current: null },
    trend: {
      shown: false,
      reliability: "insufficient",
      sessions: 0,
      span_days: 0,
      slope_per_week: null,
      p25_per_week: null,
      p75_per_week: null,
      relative_pct_per_week: null,
    },
    plateau: { status: "insufficient", since_local_date: null },
    gaps: { ...pullUp.gaps, events: [] },
    days_since: null,
    next_target: null,
  };
}
