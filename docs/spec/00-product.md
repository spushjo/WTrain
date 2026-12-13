# 00 Product

WTrain is a self-hosted training log for one person that replaces the spreadsheet `training_data.xlsx`. It imports that history without losing a cell, makes logging a set during a workout a one-tap action that works offline, and turns the raw history into a small number of honest answers: what to train today, how many reps to aim for, and whether each exercise is still improving.

Read this when you need to know why a feature exists, whether something is in scope, or how success is judged.

## Problem

The owner trains three bodyweight exercises in rotation and records each workout as one spreadsheet row: date and time, exercise, number of sets, and a result. The history is real and consistent, but the spreadsheet cannot answer the questions the owner has at the gym. It does not say which exercise is due, what target beats last time, whether progress has stalled, or how a long break affected performance. Typing into a spreadsheet on a phone between sets is slow, and the gym's connection is unreliable. Spelling varies ("Pistol squads", "Standart"), the `=NOW()` cell recalculates on every open, and nothing protects the file from an accidental edit.

The history as of the snapshot, computed by `tools/reference/reference.py` from the workbook:

<!-- BEGIN GENERATED: exercise-summary -->
| Exercise | Sessions | First | Last | Change | Current PR | Days since last | Median gap (d) | Max gap (d) | Plateau now |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Pull-up | 9 | 18 (2026-10-07) | 30 (2026-12-10) | +12 (+66.7%) | 30 (2026-12-10) | 3 | 6.5 | 17 | progressing |
| Bar dip | 7 | 30 (2026-10-09) | 43 (2026-12-06) | +13 (+43.3%) | 43 (2026-12-06) | 7 | 9.0 | 15 | progressing |
| Pistol squat | 8 | 10 (2026-10-15) | 13 (2026-12-08) | +3 (+30.0%) | 13 (2026-12-08) | 5 | 7 | 11 | progressing |
<!-- END GENERATED -->

## Users and jobs

There is one user, the owner, who installs and runs WTrain on their own Linux machine (assumption A-03, A-12). The owner trains two or three times a week, logs from a phone during the workout and reviews progress on either a phone or a desktop. The owner is comfortable with a terminal for installation and may script against the API.

The jobs the product is hired for, in the owner's words:

| Job | When | The owner wants to | So that | Served by |
| --- | --- | --- | --- | --- |
| J-1 Decide | I arrive at the gym | see which exercise is due and the rep target for each set | I make progress without planning | Today hero (NS-1, NS-2), F-044, F-042 |
| J-2 Log | I finish a set, with sweaty hands and maybe no signal | record it in one tap and start resting | logging never interrupts training | Log session, F-015 to F-018, F-031 |
| J-3 Review | I wonder whether training is working | see the trend, new bests, plateaus and breaks for each exercise | I change something before months are wasted | Exercise progress, F-040, F-043 |
| J-4 Keep | I think about my data | keep the full history, including the spreadsheet as it was, and take it elsewhere | I never lose years of training | Import F-020 to F-025, export F-026, backup F-050 |
| J-5 Run | I install or upgrade | do it with one command and no surprises | the tool stays out of my way | install.sh, releases, auto-backup, F-051 to F-053 |

## Goals

The first goal is a lossless import: every row of the workbook becomes a workout, every original cell is preserved verbatim, the interpretation of "Result" can be changed later without re-uploading, and importing the same file twice creates nothing the second time. The second is fast, safe logging: a prefilled set is logged in one tap, a set is never lost to a bad connection, and a retried request never creates a duplicate. The third is honest analytics: every number shown is computed by code in this repository from stored raw facts, each metric states its minimum data and says so when it is not met, and trends are labelled tentative until there are enough sessions. The fourth is easy operation: one static binary, one SQLite file, one install command, automatic backups before every schema migration, and signed checksums for every release.

## Non-goals

WTrain does not do social features, sharing, coaching, nutrition, wearables or heart rate, video or an exercise encyclopaedia, AI-generated programmes, hosted multi-tenant service, native mobile apps (the installable web app covers the phone), or real-time sync between several devices beyond what the server provides. It does not estimate one-rep maxes, calories or bodyweight. It does not support more than one user per installation in the MVP, although the schema does not prevent it (A-03).

## Scope by milestone

The MVP is milestones M0 to M5 of 09-implementation-plan.md. M0 is the walking skeleton: a binary that serves a page and a health check, built, tested and released by CI. M1 adds the foundations every screen needs: tokens and styles, code generation from the route registry, translations, login, first-run setup, API tokens and the app shell. M2 delivers the exercise catalogue and the full import and export, so the owner's history is in WTrain before logging exists. M3 delivers logging, including offline logging and the installable app. M4 delivers analytics and the Today, progress, summary and history screens. M5 delivers operations: backup and restore, the installer, release artefacts, the Docker image and admin commands.

M6, PostgreSQL as an alternative store, is not part of the MVP and starts only if open question 11 is answered yes (ADR-0016).

## Success metrics

Every metric has a target and a measurement that runs as code, either a test in CI or a query the owner can run.

| Metric | Target | How it is measured |
| --- | --- | --- |
| Import fidelity | 24 of 24 rows imported, 0 errors, the counts and series of `reference.json` reproduced exactly; a second import of the same file creates 0 rows | Golden test `TestImportService_Commit/snapshot_workbook` and `TestImportService_Commit/reimport_is_idempotent` (F-022) |
| Logging effort | One tap to log a prefilled set; at most three taps to change the count and log | e2e `log-session.spec.ts` counts the interactions (F-017) |
| Logging latency | `PUT /api/v1/sets/{id}` under 50 ms at p95 on the CI runner with the 5 000-workout fixture | `TestPutSetLatency` in `make test-go` (07-testing-strategy.md, "Performance checks"; F-017) |
| No lost sets | 0 sets lost across an offline session and reconnect, and 0 duplicates after repeated replays | e2e `log-offline.spec.ts` and Vitest outbox tests (F-031) |
| Dashboard speed | `GET /api/v1/analytics/dashboard` and `GET /api/v1/suggestions/next` under 200 ms each with 5 000 workouts | `TestAnalyticsLatency/dashboard` (F-041) and `TestAnalyticsLatency/suggestion` (F-044) in `make test-go` |
| Correct analytics | Every metric equals `reference.json` for every exercise | Golden tests in `internal/analytics` (F-040) and `make reference-check` |
| Accessibility | 0 axe violations on every screen and story | Storybook a11y tests and e2e axe checks (F-005, every UI feature) |
| Install | From running `install.sh` as root to a healthy service and a working login in under 120 s on a fresh Debian container | `make install-test`, nightly and on installer changes (F-051) |
| Adoption | After four weeks of use, every workout is logged in WTrain (manual workouts per ISO week ≥ 2, the owner's historical rate) | M-05 weekly counts on Today; the owner reads them, nothing is sent anywhere |

There is no telemetry. WTrain never sends data to any host other than the owner's own server.
