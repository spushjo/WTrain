# 00 Product

WTrain is a self-hosted training log for one person that replaces a bare-bones spreadsheet. It makes logging each set during a workout a one-tap action that works offline, and turns the set-by-set history into a small number of honest answers: what to train today, how many reps to aim for in each set, and whether each exercise is still improving.

Read this when you need to know why a feature exists, whether something is in scope, or how success is judged.

## Problem

The owner trains a few bodyweight exercises in rotation (pull-ups, dips, pistol squats, planks) and used to record each workout as one spreadsheet row: date, exercise, number of sets and a single result. One number per workout hides what happened in each set, so the sheet cannot say which set failed, how one leg compares with the other, or how a warm-up differs from work. It also cannot answer the questions the owner has at the gym: which exercise is due, what target beats last time, whether progress has stalled, or how a long break affected performance. Typing into a spreadsheet on a phone between sets is slow, and the gym's connection is unreliable. WTrain starts empty and records every set as it happens; there is no import (assumption A-01).

The kind of history WTrain is built for, as the test fixture `testdata/history/history.json` holds it (07-testing-strategy.md, "Fixtures"), computed by `tools/reference/reference.py`:

<!-- BEGIN GENERATED: exercise-summary -->
| Exercise | Sessions | First | Last | Change | Current PR | Days since last | Median gap (d) | Max gap (d) | Plateau now |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Pull-up | 13 | 30 (2026-09-28) | 39 (2026-12-04) | +9 (+30.0%) | 39 (2026-12-04) | 9 | 5.0 | 17 | progressing |
| Bar dip | 13 | 40 (2026-09-30) | 49 (2026-12-11) | +9 (+22.5%) | 51 (2026-11-06) | 2 | 5.0 | 21 | plateau |
| Pistol squat | 14 | 15 (2026-09-28) | 22 (2026-12-09) | +7 (+46.7%) | 22 (2026-12-09) | 4 | 5 | 17 | progressing |
| Plank | 13 | 90 (2026-09-30) | 160 (2026-12-09) | +70 (+77.8%) | 160 (2026-12-09) | 4 | 5.0 | 21 | progressing |
<!-- END GENERATED -->

## Users and jobs

There is one user, the owner, who installs and runs WTrain on their own Linux machine (assumption A-03, A-09). The owner trains two or three times a week, logs from a phone during the workout and reviews progress on either a phone or a desktop. The owner is comfortable with a terminal for installation and may script against the API.

The jobs the product is hired for, in the owner's words:

| Job | When | The owner wants to | So that | Served by |
| --- | --- | --- | --- | --- |
| J-1 Decide | I arrive at the gym | see which exercise is due and the rep target for each set | I make progress without planning | Today hero (NS-1, NS-2), F-044, F-042 |
| J-2 Log | I finish a set, with sweaty hands and maybe no signal | record it in one tap and start resting | logging never interrupts training | Log session, F-015 to F-018, F-031 |
| J-3 Review | I wonder whether training is working | see the trend, new bests, plateaus and breaks for each exercise | I change something before months are wasted | Exercise progress, F-040, F-043 |
| J-4 Keep | I think about my data | keep the full history safe and take it elsewhere | I never lose years of training | Export F-026, backup F-050 |
| J-5 Run | I install or upgrade | do it with one command and no surprises | the tool stays out of my way | install.sh, releases, auto-backup, F-051 to F-053 |

## Goals

The first goal is fast, safe logging of every set: a prefilled set is logged in one tap, a set is never lost to a bad connection, and a retried request never creates a duplicate. The second is honest analytics: every number shown is computed by code in this repository from stored raw facts, each metric states its minimum data and says so when it is not met, and trends are labelled tentative until there are enough sessions. The third is easy operation: one static binary, one SQLite file, one install command, automatic backups before every schema migration, and signed checksums for every release.

## Non-goals

WTrain does not do social features, sharing, coaching, nutrition, wearables or heart rate, video or an exercise encyclopaedia, AI-generated programmes, hosted multi-tenant service, native mobile apps (the installable web app covers the phone), or real-time sync between several devices beyond what the server provides. It does not estimate one-rep maxes, calories or bodyweight. It does not support more than one user per installation in the MVP, although the schema does not prevent it (A-03).

## Scope by milestone

The MVP is milestones M0 to M5 of 09-implementation-plan.md. M0 is the walking skeleton: a binary that serves a page and a health check, built, tested and released by CI. M1 adds the foundations every screen needs: tokens and styles, code generation from the route registry, translations, login, first-run setup, API tokens and the app shell. M2 delivers the exercise catalogue and the analytics engine with the next-session rules, proven against the reference fixture before any screen shows a number. M3 delivers logging, including offline logging and the installable app. M4 delivers the Today, progress, summary and history screens. M5 delivers data safety and operations: export, backup and restore, the installer, release artefacts, the Docker image and admin commands.

M6, PostgreSQL as an alternative store, is not part of the MVP and starts only if open question 9 is answered yes (ADR-0016).

## Success metrics

Every metric has a target and a measurement that runs as code, either a test in CI or a query the owner can run.

| Metric | Target | How it is measured |
| --- | --- | --- |
| Logging effort | One tap to log a prefilled set; at most three taps to change the count and log | e2e `log-session.spec.ts` counts the interactions (F-017) |
| Logging latency | `PUT /api/v1/sets/{id}` under 50 ms at p95 on the CI runner with the 5 000-workout fixture | `TestPutSetLatency` in `make test-go` (07-testing-strategy.md, "Performance checks"; F-017) |
| No lost sets | 0 sets lost across an offline session and reconnect, and 0 duplicates after repeated replays | e2e `log-offline.spec.ts` and Vitest outbox tests (F-031) |
| Dashboard speed | `GET /api/v1/analytics/dashboard` and `GET /api/v1/suggestions/next` under 200 ms each with 5 000 workouts | `TestAnalyticsLatency/dashboard` (F-041) and `TestAnalyticsLatency/suggestion` (F-044) in `make test-go` |
| Correct analytics | Every metric equals `reference.json` for every exercise | Golden tests in `internal/analytics` (F-040) and `make reference-check` |
| Accessibility | 0 axe violations on every screen and story | Storybook a11y tests and e2e axe checks (F-005, every UI feature) |
| Install | From running `install.sh` as root to a healthy service and a working login in under 120 s on a fresh Debian container | `make install-test`, nightly and on installer changes (F-051) |
| Adoption | After four weeks of use, every workout is logged in WTrain (workouts per ISO week ≥ 2, the owner's usual rate) | M-05 weekly counts on Today; the owner reads them, nothing is sent anywhere |

There is no telemetry. WTrain never sends data to any host other than the owner's own server.
