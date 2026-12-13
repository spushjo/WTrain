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
