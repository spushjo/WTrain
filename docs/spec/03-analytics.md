# 03 Analytics

Summary: every metric, insight and suggestion WTrain shows, with its precise definition, formula, inputs, edge cases and the minimum data before it is shown, each with a worked example generated from the training history fixture `tests/testdata/history/history.json` by an independent Python reference implementation.
Read this when: you work on `internal/analytics`, the analytics or suggestion endpoints, the dashboard, the exercise progress screen or the workout summary, or you change a threshold.

## Principles

Analytics are pure functions of stored facts (`workout`, `workout_exercise`, `set_entry`, `exercise`) plus an "as of" instant and the owner's time zone. Nothing derived is stored (01-domain-model.md, "Derived values"). Every function lives in `internal/analytics`, takes plain Go values (no database handle, no `time.Now()`), and is tested against golden values from `tools/reference/reference.py`, never against values computed by the Go code itself (07-testing-strategy.md, "Analytics golden tests").

Seven to nine data points per exercise is thin. The interface therefore never draws a fitted line through the data, never extrapolates, always shows the number of sessions behind a statement, labels every trend "tentative" until ten sessions, and hides a metric entirely below its minimum. Copy states what happened, never why it happened.

Worked examples are evaluated as of 2026-12-13 12:00 in Europe/Istanbul, the fixture's profile time zone (assumption A-06). The fixture is described in 07-testing-strategy.md, "Fixtures": 27 workouts of four exercises (one one-sided, one timed) with every set recorded, including a warm-up set, sets with added load, a workout logged in another time zone and a 17-day break. Values in the tables are rounded for display; golden tests compare unrounded Go results with the reference values within half a unit of the last decimal the reference stores (0.0005 for three decimals).

## Thresholds

All thresholds are constants in `internal/analytics/thresholds.go`, mirrored in the reference script. They are not owner settings.

| Constant | Value | Used by |
| --- | --- | --- |
| `MinSessionsTrend` | 6 | M-03 |
| `MinSpanDaysTrend` | 21 | M-03 |
| `EstablishedSessions` | 10 | M-03 reliability label |
| `PlateauWindow` | 3 | M-07 |
| `PlateauMinSessions` | 4 | M-07 |
| `LongGapDays` | 14 | M-08, NS-2, dashboard long-break card |
| `GapEffectMinEvents` | 3 | M-08 aggregate statement |
| `ConsistencyWeeks` | 4 | M-06 |
| `RotationMinEligible` | 6 | M-09 |
| `RecentPRDays` | 14 | dashboard PR card |

## The series every metric reads

For an exercise E, a session is one `workout_exercise` of E. Sessions are ordered by `workout.started_at_ms`, then `workout_exercise.position`, then `id`. Only `set_entry.kind = work` rows count. The local date of a session is the calendar date of `started_at_ms` in the workout's own `time_zone`, so a workout logged while travelling keeps the date it had where it happened. ISO weeks (Monday start) are computed from those local dates. The local date of "as of" is computed in the owner's profile `time_zone`.

## M-01 Session value

Definition: the single number that represents how much of E was done in a session.

Formula, for `measure = reps`: per side s in the session, total(s) = Σ reps over work rows of that side, where a row with `side = each` counts for both left and right and `none` is its own side. The session value is total(none) for bilateral exercises and min(total(left), total(right)) for unilateral exercises (the weaker side). For `measure = time` the same with `duration_ms`, displayed in seconds. If any work row of the session has a NULL in the measured field, the session value is undefined.

Inputs: work `set_entry` rows of the session, `exercise.laterality`, `exercise.measure`.

Edge cases: a session with no work sets is undefined, not zero. Sessions with an undefined value are skipped by M-02, M-03, M-07, M-08 and NS-2, and the progress chart says how many were skipped. Loaded sets (weighted pull-ups) still use reps as the session value; load appears in M-05.

Minimum data: one session.

Worked example: the pull-up session of 2026-12-04 has work sets 8, 8, 8, 8 and 7, so the value is 39. The pull-up session of 2026-11-30 starts with a 5-rep warm-up set that does not count, so its work sets 8, 8, 7, 7 and 7 give 37. The pistol-squat session of 2026-12-09 has left sets 8, 7, 7 and right sets 8, 8, 7, so total(left) = 22, total(right) = 23 and the value is the weaker side, 22. The plank session of the same day has 54, 53 and 53 s, so the value is 160 s (the values are listed per exercise under M-02 and in the summary at the end).

## M-02 Personal records

Definition: a PR event is a session whose value is strictly greater than every earlier session value of the same exercise. The first session is the baseline and is listed but never celebrated. The current PR is the latest PR event. A best-single-set record (the maximum `reps`, or `duration_ms` for a timed exercise, over single work sets; for a one-sided exercise, per side) is shown separately on the exercise screen.

Inputs: M-01 series.

Edge cases: equal values are not PRs. Deleting a workout can remove a PR; PRs are recomputed on read.

Minimum data: two sessions for a PR event to be celebrated.

Worked example:

<!-- BEGIN GENERATED: prs -->
| Exercise | PR events (date: value) |
| --- | --- |
| Pull-up | 2026-09-28: 30 (first), 2026-10-02: 31, 2026-10-07: 32, 2026-10-16: 34, 2026-10-21: 35, 2026-10-30: 36, 2026-11-04: 37, 2026-11-09: 38, 2026-12-04: 39 |
| Bar dip | 2026-09-30: 40 (first), 2026-10-05: 42, 2026-10-09: 43, 2026-10-14: 45, 2026-10-19: 46, 2026-10-23: 48, 2026-11-02: 50, 2026-11-06: 51 |
| Pistol squat | 2026-09-28: 15 (first), 2026-10-02: 16, 2026-10-12: 17, 2026-10-16: 18, 2026-10-26: 19, 2026-10-30: 20, 2026-11-09: 21, 2026-12-09: 22 |
| Plank | 2026-09-30: 90 (first), 2026-10-05: 100, 2026-10-09: 105, 2026-10-14: 110, 2026-10-19: 120, 2026-10-28: 130, 2026-11-02: 135, 2026-11-06: 140, 2026-11-11: 150, 2026-12-09: 160 |
<!-- END GENERATED -->

## M-03 Trend and rate of progression

Definition: the typical change in session value per week, estimated robustly, with its spread.

Formula: let x_i be the number of local calendar days from the first session's local date to session i, and v_i its value. Over all pairs i < j with x_j ≠ x_i, compute the pairwise slope (v_j − v_i) / (x_j − x_i). The trend is 7 × the median of these slopes (Theil–Sen estimator; the mean of the two middle values when the count is even). The spread shown is 7 × the 25th and 75th percentiles of the same slopes, using linear interpolation between closest ranks (Hyndman–Fan type 7: h = (N − 1)p, value = s[⌊h⌋] + (h − ⌊h⌋)(s[⌈h⌉] − s[⌊h⌋]) over the sorted slopes s). The relative rate is 100 × trend / median(v), in percent per week.

Inputs: M-01 series with local dates.

Minimum data: n ≥ `MinSessionsTrend` (6) sessions with defined values, spanning ≥ `MinSpanDaysTrend` (21) days. Below that the trend is not computed and the interface says "Trend appears after 6 sessions over 3 weeks (you have {n})." From 6 to 9 sessions the reliability is `tentative`; from 10 it is `established`.

Presentation: the chart shows the session values, the PR markers and the long breaks only, never a regression line. The trend is a sentence with the pattern "About {trend} reps a week (typically {p25} to {p75}). {Reliability}: based on {n} sessions." The relative rate is shown on the exercise list so exercises of different sizes compare.

Edge cases: two sessions on the same local date contribute no slope between them. A constant series has trend 0 and the copy says "No change over {n} sessions."

Worked example:

<!-- BEGIN GENERATED: trend -->
| Exercise | n | Span (d) | Pairs | Slope (per week) | P25–P75 (per week) | Relative (%/week) | Reliability |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Pull-up | 13 | 67 | 78 | 1.151 | 0.714 – 1.4 | 3.29 | established |
| Bar dip | 13 | 72 | 78 | 1.5 | 0.362 – 2.0 | 3.12 | established |
| Pistol squat | 14 | 72 | 91 | 0.778 | 0.414 – 1.0 | 4.09 | established |
| Plank | 13 | 70 | 78 | 7.778 | 4.797 – 10.0 | 5.98 | established |
<!-- END GENERATED -->

The sentences for the fixture:

<!-- BEGIN GENERATED: copy-trend -->
- Pull-up: "About +1.2 reps a week (typically +0.7 to +1.4). Established: based on 13 sessions."
- Bar dip: "About +1.5 reps a week (typically +0.4 to +2.0). Established: based on 13 sessions."
- Pistol squat: "About +0.8 reps a week (typically +0.4 to +1.0). Established: based on 14 sessions."
- Plank: "About +7.8 seconds a week (typically +4.8 to +10.0). Established: based on 13 sessions."
<!-- END GENERATED -->

## M-04 Days since last trained

Definition: the number of calendar days from the local date of the exercise's latest session (in that workout's time zone) to the local date of "as of" (in the owner's profile time zone).

Inputs: latest session per active (non-archived) exercise, as-of instant, profile time zone.

Edge cases: a session today is 0 days ("today"), yesterday is 1 ("yesterday"). An exercise with no sessions shows "not trained yet". Archived exercises are excluded.

Minimum data: one session.

Worked example:

<!-- BEGIN GENERATED: days-since -->
| Exercise | Last trained (local) | Days since, as of 2026-12-13 |
| --- | --- | --- |
| Pull-up | 2026-12-04 | 9 |
| Bar dip | 2026-12-11 | 2 |
| Pistol squat | 2026-12-09 | 4 |
| Plank | 2026-12-09 | 4 |
<!-- END GENERATED -->

## M-05 Volume

Definition: per ISO week (Monday start, local dates) and exercise: total reps, which is the sum of the M-01 session values of that week (so unilateral exercises count per side, like the session value); total sets, which is the number of work rows (a `left` and a `right` row are two sets, a `side = each` row is one); and, for rows with `load_g`, load volume Σ reps × load_g, displayed in kg·reps or lb·reps. Per week overall: the number of workouts. Weeks with no workout appear with zeros so gaps are visible.

Inputs: work sets with their workout's local date.

Minimum data: one complete week for the weekly chart.

Worked example (the current week, 2026-W50, is incomplete on 2026-12-13 and is drawn with the "incomplete" pattern):

<!-- BEGIN GENERATED: weekly -->
| ISO week | Monday | Workouts | Sets | Pull-up reps | Bar dip reps | Pistol squat reps | Plank s | Load volume (kg·reps) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-W40 | 2026-09-28 | 3 | 30 | 61 | 40 | 31 | 90 | 0.0 |
| 2026-W41 | 2026-10-05 | 3 | 27 | 32 | 85 | 16 | 205 | 0.0 |
| 2026-W42 | 2026-10-12 | 3 | 30 | 66 | 45 | 35 | 110 | 0.0 |
| 2026-W43 | 2026-10-19 | 3 | 27 | 35 | 94 | 18 | 240 | 0.0 |
| 2026-W44 | 2026-10-26 | 3 | 30 | 71 | 48 | 39 | 130 | 0.0 |
| 2026-W45 | 2026-11-02 | 3 | 27 | 37 | 101 | 20 | 275 | 105.0 |
| 2026-W46 | 2026-11-09 | 3 | 30 | 76 | 51 | 42 | 150 | 55.0 |
| 2026-W47 | 2026-11-16 | 0 | 0 | 0 | 0 | 0 | 0 | 0.0 |
| 2026-W48 | 2026-11-23 | 0 | 0 | 0 | 0 | 0 | 0 | 0.0 |
| 2026-W49 | 2026-11-30 | 3 | 30 | 76 | 47 | 40 | 130 | 50.0 |
| 2026-W50 | 2026-12-07 | 3 | 22 | 0 | 99 | 22 | 310 | 100.0 |
<!-- END GENERATED -->

## M-06 Consistency

Definition: workouts per week over the last `ConsistencyWeeks` (4) complete ISO weeks before "as of", compared with the 4 complete weeks before those; plus the median and the longest gap between consecutive workouts (any exercise) and the list of complete weeks with no workout.

Formula: last4 = workouts in the 4 most recent complete weeks / 4; prev4 likewise for the 4 weeks before. The dashboard states a change only when |last4 − prev4| ≥ 0.5.

Minimum data: 4 complete weeks since the first workout for last4; 8 for the comparison.

Worked example:

<!-- BEGIN GENERATED: consistency -->
| Fact | Value |
| --- | --- |
| Complete ISO weeks before as-of | 10 |
| Last 4 complete weeks | 2026-W46, 2026-W47, 2026-W48, 2026-W49 |
| Workouts in last 4 weeks | 6 |
| Workouts per week, last 4 | 1.5 |
| Workouts per week, previous 4 | 3.0 |
| Workouts per week, all complete weeks | 2.4 |
| Median days between workouts | 2.0 |
| Longest gap between workouts | 17 days (2026-11-13 → 2026-11-30) |
| Complete weeks with zero workouts | 2026-W47, 2026-W48 |
<!-- END GENERATED -->

<!-- BEGIN GENERATED: copy-consistency -->
Copy for this case: "1.5 workouts a week over the last 4 weeks, down from 3.0."
<!-- END GENERATED -->

## M-07 Plateau

Definition: an exercise is on a plateau at session k when it has at least `PlateauMinSessions` (4) sessions up to and including k and none of the last `PlateauWindow` (3) sessions (k−2, k−1, k) set a PR (M-02). Otherwise it is `progressing`, or `insufficient` below 4 sessions. The current status is the status at the latest session.

Inputs: M-01 series.

Edge cases: one flat session after a PR is not a plateau. That is deliberate: with one session of an exercise every two to nine days, three sessions without a PR are two to four weeks of training. In the fixture, Bar dip is on a plateau as of 2026-12-13: its best, 51, dates from 2026-11-06, and none of its last three sessions beat it.

Minimum data: 4 sessions.

Worked example (every session's status):

<!-- BEGIN GENERATED: plateau -->
| Exercise | Timeline (date value status) |
| --- | --- |
| Pull-up | 2026-09-28 30 insufficient<br>2026-10-02 31 insufficient<br>2026-10-07 32 insufficient<br>2026-10-12 32 progressing<br>2026-10-16 34 progressing<br>2026-10-21 35 progressing<br>2026-10-26 35 progressing<br>2026-10-30 36 progressing<br>2026-11-04 37 progressing<br>2026-11-09 38 progressing<br>2026-11-13 38 progressing<br>2026-11-30 37 progressing<br>2026-12-04 39 progressing |
| Bar dip | 2026-09-30 40 insufficient<br>2026-10-05 42 insufficient<br>2026-10-09 43 insufficient<br>2026-10-14 45 progressing<br>2026-10-19 46 progressing<br>2026-10-23 48 progressing<br>2026-10-28 48 progressing<br>2026-11-02 50 progressing<br>2026-11-06 51 progressing<br>2026-11-11 51 progressing<br>2026-12-02 47 progressing<br>2026-12-07 50 plateau<br>2026-12-11 49 plateau |
| Pistol squat | 2026-09-28 15 insufficient<br>2026-10-02 16 insufficient<br>2026-10-07 16 insufficient<br>2026-10-12 17 progressing<br>2026-10-16 18 progressing<br>2026-10-21 18 progressing<br>2026-10-26 19 progressing<br>2026-10-30 20 progressing<br>2026-11-04 20 progressing<br>2026-11-09 21 progressing<br>2026-11-13 21 progressing<br>2026-11-30 19 progressing<br>2026-12-04 21 plateau<br>2026-12-09 22 progressing |
| Plank | 2026-09-30 90 insufficient<br>2026-10-05 100 insufficient<br>2026-10-09 105 insufficient<br>2026-10-14 110 progressing<br>2026-10-19 120 progressing<br>2026-10-23 120 progressing<br>2026-10-28 130 progressing<br>2026-11-02 135 progressing<br>2026-11-06 140 progressing<br>2026-11-11 150 progressing<br>2026-12-02 130 progressing<br>2026-12-07 150 progressing<br>2026-12-09 160 progressing |
<!-- END GENERATED -->

Copy when on a plateau: "{exercise}: no new best in the last 3 sessions (since {date of the last PR})." Never "you have plateaued because …".

## M-08 Gaps and their effect

Definition: a long gap for an exercise is a pair of consecutive sessions whose local dates are ≥ `LongGapDays` (14) apart. For each long gap the change in session value across it is reported, in the exercise's unit and in percent. The aggregate compares the median percent change across long gaps with the median percent change across all other consecutive pairs; it pools exercises, so it uses percent, because reps and seconds cannot be added together.

Formula: delta = v_after − v_before; delta_pct = 100 × delta / v_before, rounded to one decimal; long = median of delta_pct over long-gap pairs; normal = median of delta_pct over the pairs that are not long gaps, both pooled across exercises and rounded to one decimal.

Minimum data: an individual long-gap event is reported as a fact as soon as it exists, with the pattern "After {days} days off {exercise}s, you {matched | beat | dropped below} your previous total: {before} → {after}." An aggregate statement ("After long breaks your next session is typically {long}% compared with {normal}% otherwise.", both with a sign) needs at least `GapEffectMinEvents` (3) events; with fewer, the exercise page says "{count} long breaks so far; too few to see a pattern."

Worked example:

<!-- BEGIN GENERATED: gaps -->
| Exercise | Gap | Days | Before | After | Change | Change % |
| --- | --- | --- | --- | --- | --- | --- |
| pull-up | 2026-11-13 → 2026-11-30 | 17 | 38 | 37 | -1 | -2.6 |
| bar-dip | 2026-11-11 → 2026-12-02 | 21 | 51 | 47 | -4 | -7.8 |
| pistol-squat | 2026-11-13 → 2026-11-30 | 17 | 21 | 19 | -2 | -9.5 |
| plank | 2026-11-11 → 2026-12-02 | 21 | 150 | 130 | -20 | -13.3 |

Long-gap events: 4. Aggregate statement shown: true. Median change after a long gap: -8.7%; after a normal gap, all exercises: +4.2%.
<!-- END GENERATED -->

The copy for the fixture:

<!-- BEGIN GENERATED: copy-gaps -->
- "After 17 days off pull-ups, you dropped below your previous total: 38 → 37."
- "After 21 days off bar dips, you dropped below your previous total: 51 → 47."
- "After 17 days off pistol squats, you dropped below your previous total: 21 → 19."
- "After 21 days off planks, you dropped below your previous total: 150 → 130."
- "After long breaks your next session is typically −8.7% compared with +4.2% otherwise."
<!-- END GENERATED -->

## M-09 Rotation adherence

Definition: once every active exercise has been trained at least once, each later workout either trained the exercise that was least recently trained at that moment (the one whose latest `started_at_ms` is earliest; ties by `name_key` ascending) or not. A workout with several exercises counts as followed if any of them was the least recently trained. Adherence = followed / eligible, as a percentage.

Minimum data: `RotationMinEligible` (6) eligible workouts.

Worked example:

<!-- BEGIN GENERATED: rotation -->
Eligible workouts: 25. Followed the least-recently-trained rule: 23. Adherence: 92.0%.

| Date | Trained | Least recently trained | Followed |
| --- | --- | --- | --- |
| 2026-10-02 | pull-up + pistol-squat | pistol-squat | yes |
| 2026-10-05 | bar-dip + plank | bar-dip | yes |
| 2026-10-07 | pull-up + pistol-squat | pistol-squat | yes |
| 2026-10-09 | bar-dip + plank | bar-dip | yes |
| 2026-10-12 | pull-up + pistol-squat | pistol-squat | yes |
| 2026-10-14 | bar-dip + plank | bar-dip | yes |
| 2026-10-16 | pull-up + pistol-squat | pistol-squat | yes |
| 2026-10-19 | bar-dip + plank | bar-dip | yes |
| 2026-10-21 | pull-up + pistol-squat | pistol-squat | yes |
| 2026-10-23 | bar-dip + plank | bar-dip | yes |
| 2026-10-26 | pull-up + pistol-squat | pistol-squat | yes |
| 2026-10-28 | bar-dip + plank | bar-dip | yes |
| 2026-10-30 | pull-up + pistol-squat | pistol-squat | yes |
| 2026-11-02 | bar-dip + plank | bar-dip | yes |
| 2026-11-04 | pull-up + pistol-squat | pistol-squat | yes |
| 2026-11-06 | bar-dip + plank | bar-dip | yes |
| 2026-11-09 | pull-up + pistol-squat | pistol-squat | yes |
| 2026-11-11 | bar-dip + plank | bar-dip | yes |
| 2026-11-13 | pull-up + pistol-squat | pistol-squat | yes |
| 2026-11-30 | pull-up + pistol-squat | bar-dip | no |
| 2026-12-02 | bar-dip + plank | bar-dip | yes |
| 2026-12-04 | pull-up + pistol-squat | pistol-squat | yes |
| 2026-12-07 | bar-dip + plank | bar-dip | yes |
| 2026-12-09 | pistol-squat + plank | pistol-squat | yes |
| 2026-12-11 | bar-dip | pull-up | no |
<!-- END GENERATED -->

## M-10 Session versus last time

Definition: shown when a workout is finished and on the workout detail screen: for each exercise in the workout, the session value, the previous session's value, the change, the previous best and whether this session is a PR.

Worked example, the latest session of each exercise:

<!-- BEGIN GENERATED: session-summary -->
| Exercise | Last session | Previous | Change | Previous best | New PR |
| --- | --- | --- | --- | --- | --- |
| Pull-up | 39 (2026-12-04) | 37 | +2 | 38 | yes |
| Bar dip | 49 (2026-12-11) | 50 | -1 | 51 | no |
| Pistol squat | 22 (2026-12-09) | 21 | +1 | 21 | yes |
| Plank | 160 (2026-12-09) | 150 | +10 | 150 | yes |
<!-- END GENERATED -->

## NS-1 Which exercise next

Rule: among active exercises that have at least one session, suggest the one with the largest M-04 days since last trained; ties are broken by the earlier latest `started_at_ms`, then by `name_key` ascending. Exercises never trained are listed after the suggestion as "not trained yet" and never chosen automatically. The owner can always pick another exercise.

## NS-2 Target for the next session

Rule, for the chosen exercise E with latest session value L and best value B3 among its last three sessions:

1. If days since last trained ≥ `LongGapDays` (14): target = L, with the reason "re-entry after a long gap: repeat the last total".
2. Otherwise target = max(L + 1, B3), with the reason "last total + 1" when L + 1 ≥ B3, else "best of the last 3 sessions".

The per-set targets split the total over `exercise.default_sets` sets as evenly as possible, giving the extra reps to the earliest sets: base = ⌊target / sets⌋, and the first (target mod sets) sets get base + 1. Prefill on the log screen (F-016) uses these per-set targets, with `side = each` for a unilateral exercise (the owner can switch a set to `left` or `right`) and the load of the previous session's work set at the same position; after a re-entry gap it repeats the previous session's work sets exactly instead.

For a `time` exercise the same rule applies in seconds with +5 s instead of +1. For unilateral exercises the targets are per side.

Minimum data: one session of E.

Latency target: `GET /api/v1/suggestions/next` responds in under 200 ms of server time for 5 000 workouts, so the dashboard shows it in under one second (00-product.md, success metrics).

Worked example:

<!-- BEGIN GENERATED: next-session -->
| Fact | Value |
| --- | --- |
| As of | 2026-12-13 12:00 Europe/Istanbul |
| Ranking by days since last (desc) | pull-up 9 d, pistol-squat 4 d, plank 4 d, bar-dip 2 d |
| Suggested exercise | Pull-up |
| Last total | 39 |
| Target total | 40 |
| Per-set targets | 8 / 8 / 8 / 8 / 8 |
| Reason | last total + 1 |

Targets each exercise would get if chosen:

| Exercise | Last | Days since | Target | Per set | Reason |
| --- | --- | --- | --- | --- | --- |
| Pull-up | 39 | 9 | 40 | 8 / 8 / 8 / 8 / 8 | last total + 1 |
| Bar dip | 49 | 2 | 50 | 10 / 10 / 10 / 10 / 10 | last total + 1 |
| Pistol squat | 22 | 4 | 23 | 8 / 8 / 7 | last total + 1 |
| Plank | 160 | 4 | 165 | 55 / 55 / 55 | last total + 1 |
<!-- END GENERATED -->

## Exercise summary

All exercises side by side, as the reference computes them:

<!-- BEGIN GENERATED: exercise-summary -->
| Exercise | Sessions | First | Last | Change | Current PR | Days since last | Median gap (d) | Max gap (d) | Plateau now |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Pull-up | 13 | 30 (2026-09-28) | 39 (2026-12-04) | +9 (+30.0%) | 39 (2026-12-04) | 9 | 5.0 | 17 | progressing |
| Bar dip | 13 | 40 (2026-09-30) | 49 (2026-12-11) | +9 (+22.5%) | 51 (2026-11-06) | 2 | 5.0 | 21 | plateau |
| Pistol squat | 14 | 15 (2026-09-28) | 22 (2026-12-09) | +7 (+46.7%) | 22 (2026-12-09) | 4 | 5 | 17 | progressing |
| Plank | 13 | 90 (2026-09-30) | 160 (2026-12-09) | +70 (+77.8%) | 160 (2026-12-09) | 4 | 5.0 | 21 | progressing |
<!-- END GENERATED -->

## Insight cards

The dashboard shows insight cards in this fixed priority order, at most five, each linking to its evidence. A card whose minimum data is not met is not shown; the dashboard never shows "not enough data" cards, except for the first-run checklist (05-ux-and-design.md).

| Priority | Card | Shown when | Copy pattern (en-US) |
| --- | --- | --- | --- |
| 1 | Next session | ≥ 1 session of any exercise | "Next: {exercise} — {total} reps ({per-set targets joined by ' · '})" |
| 2 | Long break | an active exercise has days since ≥ 14 | "{days} days since {exercise}. Start with your last total, {last_value}." |
| 3 | New PR | an exercise whose current PR (not a baseline) is from the last 14 days; one card for all of them, newest first | Headline "{n} new bests in the last 14 days" ("1 new best in the last 14 days" when n = 1); detail "{exercise} {value} ({local_date})" joined with ", " |
| 4 | Plateau | an exercise's current M-07 status is plateau | "{exercise}: no new best in the last 3 sessions." |
| 5 | Consistency change | M-06 comparison available and changed by ≥ 0.5 | "{last4_per_week} workouts a week over the last 4 weeks, {up or down} from {prev4_per_week}." |

Each card except the first reaches the client as an `Insight` (04-api.md, "Shapes"); card 1 is `Dashboard.next_session`. The translation keys and parameters per kind are fixed here; the keys are added to `en-US.json` by F-042, which first renders them (F-041 only returns the key names).

| `kind` | `headline_key` (en-US) | `detail_key` (en-US) | `params` used | `link` |
| --- | --- | --- | --- | --- |
| `long_break` (one card per exercise, longest break first) | `insight.long_break.headline`: "{days} days since {exercise}." | `insight.long_break.detail`: "Start with your last total, {last_value}." | `exercise_id`, `exercise`, `days`, `last_value` | `{route: "exercise", params: {id}}` |
| `new_pr` (one card) | `insight.new_pr.headline`: "1 new best in the last 14 days \| {count} new bests in the last 14 days" | `insight.new_pr.detail`: the `items` rendered each as `insight.new_pr.item` "{exercise} {value} ({local_date})" with `local_date` formatted as the short date, joined with ", " | `count`, `items` (newest first) | `{route: "exercises", params: {}}` |
| `plateau` (one card per exercise) | `insight.plateau.headline`: "{exercise}: no new best in the last 3 sessions." | null | `exercise_id`, `exercise` | `{route: "exercise", params: {id}}` |
| `consistency` | `insight.consistency.headline_down`: "{last4_per_week} workouts a week over the last 4 weeks, down from {prev4_per_week}." or `insight.consistency.headline_up` with "up from" | `insight.consistency.detail`: "Longest break: {longest_gap_days} days ({longest_gap_from} – {longest_gap_to})." | `last4_per_week`, `prev4_per_week` (one decimal), `longest_gap_days`, `longest_gap_from`, `longest_gap_to` | `{route: "history", params: {}}` |

At most five cards are returned in total, counting card 1; extra cards of a kind are dropped from the end. Placeholders are named after the `InsightParams` fields; the client passes each value formatted (one decimal for the per-week rates, short dates through `format.ts`). `plateau` cards follow NS-1's order. The full `Dashboard` for the fixture is `analytics.dashboard` in `reference.json`.

The cards for the fixture as of 2026-12-13:

<!-- BEGIN GENERATED: insight-cards -->
1. Next session: "Next: Pull-up — 40 reps (8 · 8 · 8 · 8 · 8)"
2. Long break: not shown (no exercise at 14 days or more)
3. New PR: "3 new bests in the last 14 days" with the detail line "Pistol squat 22 (Dec 9), Plank 160 (Dec 9), Pull-up 39 (Dec 4)"
4. Plateau: Bar dip
5. Consistency change: "1.5 workouts a week over the last 4 weeks, down from 3.0."
<!-- END GENERATED -->

## Golden-test contract

`tools/reference/expected/reference.json` is the oracle. Go tests in `tests/analytics` load it with `os.ReadFile` and build their input series from `tests/testdata/history/history.json` (they convert it to `analytics` input values; the API tests in `tests/api` write it to a temp database through the services, the same path the `PUT` endpoints take). Exercises are keyed by slug in both files (`pull-up`, `bar-dip`, `pistol-squat`, `plank`), and every `exercise_id` in `analytics.dashboard` holds that key, because real exercise ids are assigned by `POST /api/v1/exercises`; a test compares a response after replacing each exercise id with the key of the exercise of the same name, and a frontend fixture uses the object as it is. Each metric above has a table-driven test whose cases are the exercises in the JSON (for example `TestTrend/pull-up`) and whose failure message names the metric, the exercise and both values. The rendered copy strings are asserted by the end-to-end journeys from the same JSON plus the generated blocks above. Changing a definition means changing `reference.py` first, running `make reference`, and committing the regenerated JSON and doc blocks together with the Go change; `make verify` fails if they disagree (`make reference-check`).
