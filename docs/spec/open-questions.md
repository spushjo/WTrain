# Open questions

Summary: questions only the owner can answer, ranked by how much a wrong guess would cost, each with the default adopted in `assumptions.md` and what changes under each answer. The last section holds non-blocking leftovers from the spec review.
Read this when: you are about to make a decision that looks like product scope or data meaning, or the owner has answered one of these and you need to know what to change.

An implementing agent never answers these itself. If a feature cannot be finished without an answer, it records a blocker as described in `docs/agent/SESSION_PROMPT.md` and moves to the next eligible feature.

## The batch for the owner

These five were prepared as one batch, in this order, for the owner to answer. Until they answer, the defaults hold.

| Rank | Question | Default (assumption) | If the answer differs | Cost of a wrong guess |
| --- | --- | --- | --- | --- |
| 1 | What does "Result" mean: total reps across all sets, reps in the best set, or reps in each set? | Total across sets (A-01). | `best_set`: progress per set looks about 5 times larger and every per-set prefill changes. `per_set`: volume is 5 times larger. Run F-024 "reinterpret imported history"; no code change. | High impact on every number shown, low cost to correct because the original rows are preserved and reinterpretation is one action. |
| 2 | Must logging work with no connection at the gym? | Yes: outbox plus installable PWA (A-04, ADR-0007). | If no, drop F-031 and F-032 (about two sessions of work saved). | Medium: building it unnecessarily costs two sessions; not building it when needed loses sets mid-workout, which destroys trust. |
| 3 | Who uses the platform: only you, a household, or a coach with athletes? | Only the owner (A-03). | Household: add user management (one milestone). Coach: add a sharing model and athlete switcher (larger). Both are additive because of invariant I-01. | Medium. |
| 4 | For pistol squats, is the number per leg or both legs together? | Per leg (A-02). | Reinterpret with `unilateral_counting = both_sides_total`. | Low. |
| 5 | Which time zone were the timestamps typed in? | UTC+3, `Europe/Istanbul` (A-05). | Delete the import batch and import again with the right zone. Only the hour shifts; with UTC+3 no workout crosses midnight, but another zone might move a workout to a different local date. | Low. |

## Further questions, ranked by cost

| Rank | Question | Default | If the answer differs | Cost |
| --- | --- | --- | --- | --- |
| 6 | Is "train the least-recently-trained exercise next" the intended program, or is there a fixed order or a weekly schedule? | Least recently trained (A-10). | Replace `analytics.PickNextExercise`; the dashboard card copy changes. | Low. |
| 7 | Is "+1 rep on the session total" an acceptable progression rule? | Yes (A-15). | Replace `analytics.NextTarget`; golden expectations regenerate from the reference script. | Low. |
| 8 | Metric or imperial for display? | Metric (A-08). | Profile setting. | None. |
| 9 | Will the owner terminate TLS in a reverse proxy, or should WTrain serve TLS itself? | Both supported via `WTRAIN_TLS_CERT_FILE` / `WTRAIN_TLS_KEY_FILE` (06-architecture.md). | Nothing. | None. |
| 10 | Is a weekly workout target (for example 3 per week) wanted for consistency, or only the comparison with the previous four weeks? | Comparison only; no target setting (no speculative knobs). | Add one profile field and a line on the consistency card. | Low. |
| 11 | Must WTrain run against a PostgreSQL server (for example a managed database you already operate), or is one SQLite file on the host enough? | One SQLite file (ADR-0003, ADR-0016). Milestone M6 (F-060, F-061) stays unscheduled until the answer is yes. | Build M6: a PostgreSQL dialect behind the same GORM services, migrations in both dialects, and a copy command. | None now; about three sessions if wanted later. |

## Non-blocking leftovers from the spec review

Leftovers from the fresh-context reviewer runs are listed here with the round they came from. None of them blocks a feature; each names the default an implementing agent should follow.

<!-- reviewer leftovers are appended below this line -->

### Round 1 (features F-017, F-042, F-022)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| R1-2 | F-017 | Which `completed_at` a correction of an already logged set sends. | Resend the original `completed_at`, so rest times stay stable and an unchanged correction is a true 200 no-op. |
| R1-3 | F-017 | Shape and file of the 5 000-workout fixture for `TestPutSetLatency`. | Reuse F-040's synthetic generator (3 exercises, one workout exercise each, 5 sets per workout exercise); the benchmarks live in `internal/web/controller/sets_latency_test.go`. |
| R1-4 | F-017 | The stepper's `aria-valuetext` key and its upper bound. | Key `log.stepper_valuetext`, plural `1 rep \| {n} reps`; End jumps to 1000, the mockup's `aria-valuemax`. |
| R1-5 | F-017 | Which set is current after an earlier one is corrected. | The first unlogged set; the remaining targets stay as prefilled. |
| R1-7 | F-042 | Copy without a listed key: the "next" badge, "today/day/days", "Done/To do", the weekly table headers, "Week of {date}", the consistency detail line and bar titles. | Name them `today.<element>` as 05-ux-and-design.md does for the screen, pluralise with vue-i18n's `\|` form, and add them in the commit that uses them. |
| R1-8 | F-042 | Which fields a `weekly` entry carries. | The generated `Dashboard` type from F-041 (`week`, `monday`, `workouts`, `complete`); "Week of Dec 7" formats `monday`. |
| R1-9 | F-042 | Order of since-list rows with equal `days`. | NS-1's tie-break order, as 04-api.md's `Dashboard` row states. |
| R1-11 | F-022 | The E-07 error envelope. | `validation_failed` with `fields[0] = {field: "options.alias_map", code: "E-07", params: {name: <raw name as first written>}}`. |
| R1-12 | F-022 | How the test makes the 20th workout insert fail. | A SQLite trigger created in the test database that raises on the 20th `workout` insert; no production hook. |
| R1-14 | F-022 | The second commit of the same file. | It uses a fresh preview's `plan_sha256`; `alias_map` entries for names that now resolve through stored aliases are ignored (R-04 order). |
| R1-15 | F-022 | `import_row.message_code` holds one code, but a row can carry both W-03 and W-06. | Store the first in the warning table's order. |
| R1-17 | F-022 | The file for `TestImportLatency`. | `internal/service/importsvc/commit_test.go`. |

Round 1's other findings were fixed in the spec: the migration order (09-implementation-plan.md, "The walking skeleton"), the field error codes (04-api.md), `last_value` and the insight shapes (04, 03, 05), the in-memory outbox in F-015 (ADR-0007), 12 weekly bars and `raw_cells` in `reference.json`, `set_count` on `PUT`, E-02 versus 413, and the `UTC` default for `user.time_zone`.

### Round 2 (features F-022, F-017, F-042, F-031)

Round 2 found four blocking gaps, now fixed: the outbox's failure rule (ADR-0007 now fails only the rejected entry and pauses on 401 or `csrf_failed`); the offline reload, which moved to F-032 together with the router guard's `localStorage` fallback (05-ux-and-design.md); the missing `Dashboard` oracle (`analytics.dashboard` in `reference.json`); and F-021's duplicate criterion, which moved to F-022. Its insight placeholders now use the `InsightParams` names. The remaining items take these defaults.

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| R2-1 | F-022 | The owner's profile defaults to `UTC`, the reference to `Europe/Istanbul`. | Golden and handler tests set `options.time_zone = "Europe/Istanbul"` explicitly. |
| R2-2 | F-022 | `import.counts` key names differ from `ImportResult.created`. | The test maps them explicitly: `exercise_aliases` → `aliases`, `set_entries (result_basis=total)` → `set_entries`. |
| R2-3 | F-022 | Order of the checks at commit. | Recompute the plan and compare `plan_sha256` first (409), then validate `alias_map` (E-07, 400). |
| R2-4 | F-022 | Who generates ids of imported rows. | `importsvc` calls `uuidv7.New()`; "client-generated" in 01 applies to rows written through `PUT` (ADR-0008). |
| R2-5 | F-022 | Name of the migration file. | One next-numbered `NNNN_workouts_and_imports.go` with all five tables, every CHECK, UNIQUE and FK from 01. |
| R2-6 | F-022, F-023 | `api.field.<code>` (04) versus `import.error.<code>` (02) for E-codes. | F-022 adds no keys; F-023 renders import field errors through `import.error.<code>`. |
| R2-7 | F-022 | A helper to create the owner row in service tests. | `dbtest.CreateUser(t, db, tz)` if F-008 did not add one. |
| R2-8 | F-017 | The three assertions of `TestPutSet/set_count_above_one_only_from_import`. | A manual set is stored with 1; a replace of an imported aggregate keeps its count; a body with `set_count` is 400 `unknown_field`. |
| R2-9 | F-017 | `side` before F-027 adds the side control. | `each` for unilateral exercises, `none` for bilateral. |
| R2-10 | F-017 | Which number `log.log_set` pluralises on. | The rep value, not the set number. |
| R2-11 | F-017 | The RIR control. | The `segmented` block with "Skip" (`log.rir_skip`) selected by default and after each set; other options are the numbers. |
| R2-12 | F-017 | Field-error keys. | F-017 adds the `api.field.*` keys it first renders. |
| R2-13 | F-017 | A `PUT` that moves a set to another workout exercise. | Allowed only within the owner's data (I-02); otherwise 404. |
| R2-14 | F-031 | IndexedDB in Node tests. | Add `fake-indexeddb` at an exact version and list it in 06, "Pinned versions", in the same pull request. |
| R2-15 | F-031 | What the banner's `{n}` counts. | Pending set writes only. |
| R2-16 | F-031 | Where the banner's "Review" leads. | The `log` route of the first failed entry's workout. |
| R2-17 | F-031 | "Retry". | Key `log.retry`; resends the same entry unchanged. |
| R2-18 | F-042 | `insight-list` modifiers. | `--pr` for `new_pr`, `--trend-down` for a falling consistency card, none otherwise. |
| R2-19 | F-042 | The eyebrow date. | `Dashboard.as_of` through `formatLongDate` in the profile time zone. |
| R2-20 | F-042 | A since-list row whose `last_value` is null. | "Last: {date}" with a new key `today.since_last_date`. |
| R2-21 | F-042 | F-015's Today hero. | F-042 switches it to `Dashboard.next_session` and keeps F-015's "shows Resume" test green. |
| R2-22 | F-042 | Insight icons. | Inline SVG copied from `docs/mockups/dashboard.html`, `aria-hidden`. |
