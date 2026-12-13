# 03 Analytics

Summary: every metric, insight and suggestion WTrain shows, with its precise definition, formula, inputs, edge cases and the minimum data before it is shown, each with a worked example generated from the real 24-row history by an independent Python reference implementation.
Read this when: you work on `internal/analytics`, the analytics or suggestion endpoints, the dashboard, the exercise progress screen or the workout summary, or you change a threshold.

## Principles

Analytics are pure functions of stored facts (`workout`, `workout_exercise`, `set_entry`, `exercise`) plus an "as of" instant and the owner's time zone. Nothing derived is stored (01-domain-model.md, "Derived values"). Every function lives in `internal/analytics`, takes plain Go values (no database handle, no `time.Now()`), and is tested against golden values from `tools/reference/reference.py`, never against values computed by the Go code itself (07-testing-strategy.md, "Analytics golden tests").

Seven to nine data points per exercise is thin. The interface therefore never draws a fitted line through the data, never extrapolates, always shows the number of sessions behind a statement, labels every trend "tentative" until ten sessions, and hides a metric entirely below its minimum. Copy states what happened, never why it happened.

Worked examples are evaluated as of 2026-12-13 12:00 in Europe/Istanbul with the default import options (assumptions A-01, A-02, A-05, A-09). Values in the tables are rounded for display; golden tests compare unrounded Go results with the reference values within half a unit of the last decimal the reference stores (0.0005 for three decimals).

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

Formula, for `measure = reps`: per side s in the session, total(s) = Σ reps over work rows of that side, where a row with `side = each` counts for both left and right and `none` is its own side. The session value is total(none) for bilateral exercises and min(total(left), total(right)) for unilateral exercises (the weaker side). For `measure = time` the same with `duration_ms`, displayed in seconds. If any work row of the session has `reps = NULL` (imported with basis `best_set`), the session value is undefined.

Inputs: work `set_entry` rows of the session, `exercise.laterality`, `exercise.measure`.

Edge cases: a session with no work sets is undefined, not zero. Sessions with an undefined value are skipped by M-02, M-03, M-07, M-08 and NS-2, and the progress chart says how many were skipped. Loaded sets (weighted pull-ups) still use reps as the session value; load appears in M-05.

Minimum data: one session.

Worked example: row 25, pull-up on 2026-12-10, has one row `set_count 5, reps 30, side none`, so the value is 30. Row 24, pistol squat on 2026-12-08, has one row `set_count 5, reps 13, side each`, so total(left) = total(right) = 13 and the value is 13 (the values are listed per exercise under M-02 and in the summary at the end).

## M-02 Personal records

Definition: a PR event is a session whose value is strictly greater than every earlier session value of the same exercise. The first session is the baseline and is listed but never celebrated. The current PR is the latest PR event. A best-single-set record (max `reps` over rows with `set_count = 1`) is shown separately, only when at least one such row exists, which is never the case for imported history under the default basis.

Inputs: M-01 series.

Edge cases: equal values are not PRs. Deleting a workout can remove a PR; PRs are recomputed on read.

Minimum data: two sessions for a PR event to be celebrated.

Worked example:

<!-- BEGIN GENERATED: prs -->
| Exercise | PR events (date: value) |
| --- | --- |
| Pull-up | 2026-10-07: 18 (first), 2026-10-13: 20, 2026-10-20: 22, 2026-10-25: 25, 2026-10-31: 26, 2026-11-08: 27, 2026-11-14: 29, 2026-12-10: 30 |
| Bar dip | 2026-10-09: 30 (first), 2026-10-18: 33, 2026-10-29: 35, 2026-11-06: 36, 2026-11-12: 40, 2026-12-06: 43 |
| Pistol squat | 2026-10-15: 10 (first), 2026-11-10: 12, 2026-12-08: 13 |
<!-- END GENERATED -->

## M-03 Trend and rate of progression

Definition: the typical change in session value per week, estimated robustly, with its spread.

Formula: let x_i be the number of local calendar days from the first session's local date to session i, and v_i its value. Over all pairs i < j with x_j ≠ x_i, compute the pairwise slope (v_j − v_i) / (x_j − x_i). The trend is 7 × the median of these slopes (Theil–Sen estimator; the mean of the two middle values when the count is even). The spread shown is 7 × the 25th and 75th percentiles of the same slopes, using linear interpolation between closest ranks (Hyndman–Fan type 7: h = (N − 1)p, value = s[⌊h⌋] + (h − ⌊h⌋)(s[⌈h⌉] − s[⌊h⌋]) over the sorted slopes s). The relative rate is 100 × trend / median(v), in percent per week.

Inputs: M-01 series with local dates.

Minimum data: n ≥ `MinSessionsTrend` (6) sessions with defined values, spanning ≥ `MinSpanDaysTrend` (21) days. Below that the trend is not computed and the interface says "Trend appears after 6 sessions over 3 weeks (you have {n})." From 6 to 9 sessions the reliability is `tentative`; from 10 it is `established`.

Presentation: the chart shows the points and the PR markers only, never a regression line. The trend is a sentence with the pattern "About {trend} reps a week (typically {p25} to {p75}). {Reliability}: based on {n} sessions." The relative rate is shown on the exercise list so exercises of different sizes compare.

Edge cases: two sessions on the same local date contribute no slope between them. A constant series has trend 0 and the copy says "No change over {n} sessions."

Worked example:

<!-- BEGIN GENERATED: trend -->
| Exercise | n | Span (d) | Pairs | Slope (reps/week) | P25–P75 (reps/week) | Relative (%/week) | Reliability |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Pull-up | 9 | 64 | 36 | 1.4 | 0.851 – 2.058 | 5.38 | tentative |
| Bar dip | 7 | 58 | 21 | 1.474 | 1.225 – 1.96 | 4.09 | tentative |
| Pistol squat | 8 | 54 | 28 | 0.4 | 0.0 – 0.544 | 3.64 | tentative |
<!-- END GENERATED -->

The sentences for the snapshot:

<!-- BEGIN GENERATED: copy-trend -->
- Pull-up: "About +1.4 reps a week (typically +0.9 to +2.1). Tentative: based on 9 sessions."
- Bar dip: "About +1.5 reps a week (typically +1.2 to +2.0). Tentative: based on 7 sessions."
- Pistol squat: "About +0.4 reps a week (typically +0.0 to +0.5). Tentative: based on 8 sessions."
<!-- END GENERATED -->

## M-04 Days since last trained

Definition: the number of calendar days from the local date of the exercise's latest session (in that workout's time zone) to the local date of "as of" (in the owner's profile time zone). This replaces the spreadsheet's `=NOW()` cell.

Inputs: latest session per active (non-archived) exercise, as-of instant, profile time zone.

Edge cases: a session today is 0 days ("today"), yesterday is 1 ("yesterday"). An exercise with no sessions shows "not trained yet". Archived exercises are excluded.

Minimum data: one session.

Worked example:

<!-- BEGIN GENERATED: days-since -->
| Exercise | Last trained (local) | Days since, as of 2026-12-13 |
| --- | --- | --- |
| Pull-up | 2026-12-10 | 3 |
| Bar dip | 2026-12-06 | 7 |
| Pistol squat | 2026-12-08 | 5 |
<!-- END GENERATED -->

## M-05 Volume

Definition: per ISO week (Monday start, local dates) and exercise: total reps, which is the sum of the M-01 session values of that week (so unilateral exercises count per side, like the session value); total sets, which is Σ `set_count` over work rows (a `side = each` row is one set); and, for rows with `load_g`, load volume Σ reps × load_g, displayed in kg·reps or lb·reps. Per week overall: the number of workouts. Weeks with no workout appear with zeros so gaps are visible.

Inputs: work sets with their workout's local date.

Minimum data: one complete week for the weekly chart.

Worked example (the current week, 2026-W50, is incomplete on 2026-12-13 and is drawn with the "incomplete" pattern):

<!-- BEGIN GENERATED: weekly -->
| ISO week | Monday | Workouts | Sets | Pull-up reps | Bar dip reps | Pistol squat reps |
| --- | --- | --- | --- | --- | --- | --- |
| 2026-W41 | 2026-10-05 | 2 | 10 | 18 | 30 | 0 |
| 2026-W42 | 2026-10-12 | 3 | 15 | 20 | 33 | 10 |
| 2026-W43 | 2026-10-19 | 3 | 15 | 47 | 0 | 10 |
| 2026-W44 | 2026-10-26 | 3 | 15 | 26 | 35 | 10 |
| 2026-W45 | 2026-11-02 | 3 | 15 | 27 | 36 | 10 |
| 2026-W46 | 2026-11-09 | 3 | 15 | 29 | 40 | 12 |
| 2026-W47 | 2026-11-16 | 1 | 5 | 0 | 0 | 12 |
| 2026-W48 | 2026-11-23 | 2 | 10 | 0 | 40 | 12 |
| 2026-W49 | 2026-11-30 | 2 | 10 | 29 | 43 | 0 |
| 2026-W50 | 2026-12-07 | 2 | 10 | 30 | 0 | 13 |
<!-- END GENERATED -->

## M-06 Consistency

Definition: workouts per week over the last `ConsistencyWeeks` (4) complete ISO weeks before "as of", compared with the 4 complete weeks before those; plus the median and the longest gap between consecutive workouts (any exercise) and the list of complete weeks with no workout.

Formula: last4 = workouts in the 4 most recent complete weeks / 4; prev4 likewise for the 4 weeks before. The dashboard states a change only when |last4 − prev4| ≥ 0.5.

Minimum data: 4 complete weeks since the first workout for last4; 8 for the comparison.

Worked example:

<!-- BEGIN GENERATED: consistency -->
| Fact | Value |
| --- | --- |
| Complete ISO weeks before as-of | 9 |
| Last 4 complete weeks | 2026-W46, 2026-W47, 2026-W48, 2026-W49 |
| Workouts in last 4 weeks | 8 |
| Workouts per week, last 4 | 2.0 |
| Workouts per week, previous 4 | 3.0 |
| Workouts per week, all complete weeks | 2.44 |
| Median days between workouts | 2 |
| Longest gap between workouts | 7 days (2026-11-14 → 2026-11-21) |
| Complete weeks with zero workouts | none |
<!-- END GENERATED -->

<!-- BEGIN GENERATED: copy-consistency -->
Copy for this case: "2.0 workouts a week over the last 4 weeks, down from 3.0."
<!-- END GENERATED -->

## M-07 Plateau

Definition: an exercise is on a plateau at session k when it has at least `PlateauMinSessions` (4) sessions up to and including k and none of the last `PlateauWindow` (3) sessions (k−2, k−1, k) set a PR (M-02). Otherwise it is `progressing`, or `insufficient` below 4 sessions. The current status is the status at the latest session.

Inputs: M-01 series.

Edge cases: one flat session after a PR is not a plateau. That is deliberate: with one session of an exercise every two to nine days, three sessions without a PR are two to four weeks of training. The pull-up stall at 29 after the November gap, noticed in the spreadsheet, is not a plateau under this rule (2026-11-14 was itself a PR); M-08 reports it instead.

Minimum data: 4 sessions.

Worked example (every session's status):

<!-- BEGIN GENERATED: plateau -->
| Exercise | Timeline (date value status) |
| --- | --- |
| Pull-up | 2026-10-07 18 insufficient<br>2026-10-13 20 insufficient<br>2026-10-20 22 insufficient<br>2026-10-25 25 progressing<br>2026-10-31 26 progressing<br>2026-11-08 27 progressing<br>2026-11-14 29 progressing<br>2026-12-01 29 progressing<br>2026-12-10 30 progressing |
| Bar dip | 2026-10-09 30 insufficient<br>2026-10-18 33 insufficient<br>2026-10-29 35 insufficient<br>2026-11-06 36 progressing<br>2026-11-12 40 progressing<br>2026-11-27 40 progressing<br>2026-12-06 43 progressing |
| Pistol squat | 2026-10-15 10 insufficient<br>2026-10-22 10 insufficient<br>2026-10-27 10 insufficient<br>2026-11-03 10 plateau<br>2026-11-10 12 progressing<br>2026-11-21 12 progressing<br>2026-11-29 12 progressing<br>2026-12-08 13 progressing |
<!-- END GENERATED -->

Copy when on a plateau: "{exercise}: no new best in the last 3 sessions (since {date of the last PR})." Never "you have plateaued because …".

## M-08 Gaps and their effect

Definition: a long gap for an exercise is a pair of consecutive sessions whose local dates are ≥ `LongGapDays` (14) apart. For each long gap the change in session value across it is reported. The "normal" change is the median change across all consecutive pairs of all exercises that are not long gaps.

Formula: delta = v_after − v_before; normal = median of deltas over the pairs that are not long gaps, pooled across exercises.

Minimum data: an individual long-gap event is reported as a fact as soon as it exists, with the pattern "After {days} days off {exercise}s, you {matched | beat | dropped below} your previous total: {before} → {after}." An aggregate statement ("After long breaks your next session is typically {median long} compared with {median normal} otherwise.") needs at least `GapEffectMinEvents` (3) events; with fewer, the exercise page says "{count} long breaks so far; too few to see a pattern."

Worked example:

<!-- BEGIN GENERATED: gaps -->
| Exercise | Gap | Days | Before | After | Change |
| --- | --- | --- | --- | --- | --- |
| pull-up | 2026-11-14 → 2026-12-01 | 17 | 29 | 29 | +0 |
| bar-dip | 2026-11-12 → 2026-11-27 | 15 | 40 | 40 | +0 |

Long-gap events: 2. Aggregate statement shown: false. Median change after a normal gap, all exercises: +1.
<!-- END GENERATED -->

The copy for the snapshot:

<!-- BEGIN GENERATED: copy-gaps -->
- "After 17 days off pull-ups, you matched your previous total: 29 → 29."
- "After 15 days off bar dips, you matched your previous total: 40 → 40."
- "2 long breaks so far; too few to see a pattern."
<!-- END GENERATED -->

## M-09 Rotation adherence

Definition: once every active exercise has been trained at least once, each later workout either trained the exercise that was least recently trained at that moment (the one whose latest `started_at_ms` is earliest; ties by `name_key` ascending) or not. A workout with several exercises counts as followed if any of them was the least recently trained. Adherence = followed / eligible, as a percentage.

Minimum data: `RotationMinEligible` (6) eligible workouts.

Worked example:

<!-- BEGIN GENERATED: rotation -->
Eligible workouts: 20. Followed the least-recently-trained rule: 17. Adherence: 85.0%.

| Date | Trained | Least recently trained | Followed |
| --- | --- | --- | --- |
| 2026-10-18 | bar-dip | bar-dip | yes |
| 2026-10-20 | pull-up | pull-up | yes |
| 2026-10-22 | pistol-squat | pistol-squat | yes |
| 2026-10-25 | pull-up | bar-dip | no |
| 2026-10-27 | pistol-squat | bar-dip | no |
| 2026-10-29 | bar-dip | bar-dip | yes |
| 2026-10-31 | pull-up | pull-up | yes |
| 2026-11-03 | pistol-squat | pistol-squat | yes |
| 2026-11-06 | bar-dip | bar-dip | yes |
| 2026-11-08 | pull-up | pull-up | yes |
| 2026-11-10 | pistol-squat | pistol-squat | yes |
| 2026-11-12 | bar-dip | bar-dip | yes |
| 2026-11-14 | pull-up | pull-up | yes |
| 2026-11-21 | pistol-squat | pistol-squat | yes |
| 2026-11-27 | bar-dip | bar-dip | yes |
| 2026-11-29 | pistol-squat | pull-up | no |
| 2026-12-01 | pull-up | pull-up | yes |
| 2026-12-06 | bar-dip | bar-dip | yes |
| 2026-12-08 | pistol-squat | pistol-squat | yes |
| 2026-12-10 | pull-up | pull-up | yes |
<!-- END GENERATED -->

## M-10 Session versus last time

Definition: shown when a workout is finished and on the workout detail screen: for each exercise in the workout, the session value, the previous session's value, the change, the previous best and whether this session is a PR.

Worked example, the latest session of each exercise:

<!-- BEGIN GENERATED: session-summary -->
| Exercise | Last session | Previous | Change | Previous best | New PR |
| --- | --- | --- | --- | --- | --- |
| Pull-up | 30 (2026-12-10) | 29 | +1 | 29 | yes |
| Bar dip | 43 (2026-12-06) | 40 | +3 | 40 | yes |
| Pistol squat | 13 (2026-12-08) | 12 | +1 | 12 | yes |
<!-- END GENERATED -->

## NS-1 Which exercise next

Rule: among active exercises that have at least one session, suggest the one with the largest M-04 days since last trained; ties are broken by the earlier latest `started_at_ms`, then by `name_key` ascending. Exercises never trained are listed after the suggestion as "not trained yet" and never chosen automatically. The owner can always pick another exercise.

## NS-2 Target for the next session

Rule, for the chosen exercise E with latest session value L and best value B3 among its last three sessions:

1. If days since last trained ≥ `LongGapDays` (14): target = L, with the reason "re-entry after a long gap: repeat the last total".
2. Otherwise target = max(L + 1, B3), with the reason "last total + 1" when L + 1 ≥ B3, else "best of the last 3 sessions".

The per-set targets split the total over `exercise.default_sets` sets (5 for the imported exercises) as evenly as possible, giving the extra reps to the earliest sets: base = ⌊target / sets⌋, and the first (target mod sets) sets get base + 1. Prefill on the log screen uses these per-set targets when the previous session has no per-set detail (imported history), and the previous session's actual sets otherwise (F-017).

For a `time` exercise the same rule applies in seconds with +5 s instead of +1. For unilateral exercises the targets are per side.

Minimum data: one session of E.

Latency target: `GET /api/v1/suggestions/next` responds in under 200 ms of server time for 5 000 workouts, so the dashboard shows it in under one second (00-product.md, success metrics).

Worked example:

<!-- BEGIN GENERATED: next-session -->
| Fact | Value |
| --- | --- |
| As of | 2026-12-13 12:00 Europe/Istanbul |
| Ranking by days since last (desc) | bar-dip 7 d, pistol-squat 5 d, pull-up 3 d |
| Suggested exercise | Bar dip |
| Last total | 43 |
| Target total | 44 |
| Per-set targets | 9 / 9 / 9 / 9 / 8 |
| Reason | last total + 1 |

Targets each exercise would get if chosen:

| Exercise | Last | Days since | Target | Per set | Reason |
| --- | --- | --- | --- | --- | --- |
| Pull-up | 30 | 3 | 31 | 7 / 6 / 6 / 6 / 6 | last total + 1 |
| Bar dip | 43 | 7 | 44 | 9 / 9 / 9 / 9 / 8 | last total + 1 |
| Pistol squat | 13 | 5 | 14 | 3 / 3 / 3 / 3 / 2 | last total + 1 |
<!-- END GENERATED -->

## Exercise summary

All exercises side by side, as the reference computes them:

<!-- BEGIN GENERATED: exercise-summary -->
| Exercise | Sessions | First | Last | Change | Current PR | Days since last | Median gap (d) | Max gap (d) | Plateau now |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Pull-up | 9 | 18 (2026-10-07) | 30 (2026-12-10) | +12 (+66.7%) | 30 (2026-12-10) | 3 | 6.5 | 17 | progressing |
| Bar dip | 7 | 30 (2026-10-09) | 43 (2026-12-06) | +13 (+43.3%) | 43 (2026-12-06) | 7 | 9.0 | 15 | progressing |
| Pistol squat | 8 | 10 (2026-10-15) | 13 (2026-12-08) | +3 (+30.0%) | 13 (2026-12-08) | 5 | 7 | 11 | progressing |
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

At most five cards are returned in total, counting card 1; extra cards of a kind are dropped from the end. Placeholders are named after the `InsightParams` fields; the client passes each value formatted (one decimal for the per-week rates, short dates through `format.ts`). `plateau` cards follow NS-1's order. The full `Dashboard` for the snapshot is `analytics.dashboard` in `reference.json`.

The cards for the snapshot as of 2026-12-13:

<!-- BEGIN GENERATED: insight-cards -->
1. Next session: "Next: Bar dip — 44 reps (9 · 9 · 9 · 9 · 8)"
2. Long break: not shown (no exercise at 14 days or more)
3. New PR: "3 new bests in the last 14 days" with the detail line "Pull-up 30 (Dec 10), Pistol squat 13 (Dec 8), Bar dip 43 (Dec 6)"
4. Plateau: not shown (no exercise on a plateau)
5. Consistency change: "2.0 workouts a week over the last 4 weeks, down from 3.0."
<!-- END GENERATED -->

## Golden-test contract

`tools/reference/expected/reference.json` is the oracle. Go tests in `internal/analytics` load it with `os.ReadFile` and build their input series by importing `testdata/import/training_data.xlsx` through `internal/importer` (so the import is under test too) or, for pure unit tests, from the `import.rows` array of the JSON. Exercises are keyed by slug in the JSON (`pull-up`, `bar-dip`, `pistol-squat`), and every `exercise_id` in `analytics.dashboard` holds that key, because real ids are UUIDv7 values created by the import; a test compares a response after replacing each exercise id with the key of the exercise of the same name, and a frontend fixture uses the object as it is. Each metric above has a table-driven test whose cases are the exercises in the JSON (for example `TestTrend/pull-up`) and whose failure message names the metric, the exercise and both values. The rendered copy strings are asserted by the frontend tests from the same JSON plus the generated blocks above. Changing a definition means changing `reference.py` first, running `make reference`, and committing the regenerated JSON and doc blocks together with the Go change; `make verify` fails if they disagree (`make reference-check`).
