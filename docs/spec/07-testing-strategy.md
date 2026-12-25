# 07 Testing strategy

Summary: test-driven development with scratch tests that are deleted and a few guard tests that stay, the tests that are forbidden, and every test layer with what it runs against, what it must catch, its time budget and when it runs; plus fixtures, the golden-data contract and the invariant tests.
Read this when: you write or change any test, add a fixture, or wonder which layer should catch a bug.

## Rules

Red, green, refactor. Every change with behaviour starts with a test that fails for the reason the change addresses.

### Two kinds of tests

| | Guard test | Scratch test |
| --- | --- | --- |
| Purpose | stops a regression the owner would notice | drives the design while the code is written |
| Level | from outside, in one of the layers below | any, internals included; the fastest that shows the behaviour |
| Life | committed | deleted before the pull request |
| Name | as the layers below | `*_scratch_test.go`, `*.scratch.test.ts`, `e2e/*.scratch.spec.ts`, all ignored by git |

A feature begins with one failing guard test for its main path. For a bug, that is the test that reproduces the reported symptom. The edge cases are then built one at a time, each with a scratch test: watch it fail, write the least code that passes, refactor while green.

When the feature works, the suite is pruned. A test is kept only if the owner would lose something real without it and no other kept test would fail for the same fault. Another assertion or table row in an existing test is preferred to a new test, and one to three new tests per feature are usual. Always guarded are stored data and migrations, numbers the owner sees, login and access, the invariants below, and every fixed bug.

Pruning must not leave a hole unseen, so the guard is proven before the pull request: for each acceptance criterion, break the code that delivers it, watch a kept test fail, restore. A test that passes either way certifies nothing and is deleted. A criterion that nothing guards is named in the pull request with the reason that is acceptable. A guard test that already exists is removed only when another one catches the same failure.

Every test names the failure it catches. Go subtest names and Playwright test titles state the behaviour (`TestPutSet/side_none_on_a_unilateral_exercise`, `test('logs the suggested session and sees the summary')`), and every assertion's failure message says what went wrong in domain words: `t.Fatalf("trend for %s = %.3f, reference %.3f", ex, got, want)`.

When no test can reach a change (workflow YAML, Makefile wiring, a CSS layout tweak), say so in the pull request and name the command or screenshot that demonstrates it. Never write a stand-in test.

## Forbidden tests

Delete any of these you write or meet in code you touch. All but the last hold for scratch tests too:

1. Tests of getters, setters, constants, renames, pure map lookups or inputs the function can never receive.
2. Tests that restate the implementation: recomputing the expected value with the code's own formula or helper, or asserting that a mock was called exactly the way the code calls it.
3. Mocking the unit under test, or mocking so much around it that its real code path never runs. API tests use the real server over a real SQLite database, never a mock repository or service.
4. Assertions too weak to fail: `err != nil` alone, `len(x) > 0`, `toBeDefined()`, `toBeTruthy()` on objects, `not.toThrow()` alone, "renders without crashing".
5. Golden files or snapshots regenerated to make a red test green. Analytics golden values come only from `tools/reference/reference.py`.
6. Extra cases that exercise no distinct branch, and tests written to raise coverage. There is no coverage threshold.
7. Committed tests of a package's internals: an unexported function, a helper, a test helper, a configuration or a third-party library's behaviour. A scratch test may look inside; a guard test shows what the owner or a client sees.

## Layers

Tests are black-box and live apart from the code (ADR-0022). Go tests sit under `tests/`, one package per surface, and import only exported APIs: `tests/api` drives the real server over HTTP, `tests/cli` runs `internal/cli.Run`, `tests/migrations` upgrades real databases, and `tests/analytics` checks the analytics package against the reference. `tests/support/` holds their helpers (`dbtest`, `webtest`, `servicetest`) and `tests/testdata/` their fixtures. The browser journeys live in `frontend/e2e/`. No test sits beside production code except a component's stories. A test asserts what the owner or an API client sees: a status code and body, an exit code and printed line, a number on the screen.

| Layer | Where | Runs against | Must catch | Time budget | Pre-push | PR (CI) | Nightly |
| --- | --- | --- | --- | --- | --- | --- | --- |
| API | `tests/api` | `webtest.New(t)`: the real registry, middleware, services and a temp SQLite, through `httptest` | status codes and bodies, the error envelope, scopes, CSRF, cookie flags, request binding, idempotent PUT, another user's rows as 404 (I-01), analytics responses against `reference.json`, route ↔ 04-api.md drift (`TestRouteRegistryContract`), the latency ceilings below | < 60 s | yes | `test-go`, `race` | |
| CLI | `tests/cli` | `cli.Run` with a temp data directory; `SIGTERM` through a child process on Unix | exit codes, printed credentials and URLs, backup and restore, refusals of a newer schema or a running server | < 20 s | yes | `test-go` | |
| Migration upgrade | `tests/migrations` | each `tests/testdata/migrations/v<N>.db` copied to a temp dir, opened by the current binary's migration runner | data loss or corruption on upgrade; backup-before-migrate taken | < 20 s | yes | `test-go` | |
| Analytics oracle | `tests/analytics` | `tools/reference/expected/reference.json` and `tests/testdata/history/history.json` | any divergence between Go analytics and the independent reference | < 5 s | yes | `test-go`, `reference-check` | |
| Generated files | `make gen-check` | the registry and the committed TS, Zod and OpenAPI output | stale generated files | < 10 s | no | `gen-check` | |
| Stories | `<Name>.stories.ts` beside each component, run by `@storybook/addon-vitest` in headless Chromium with the a11y addon (axe) | every state of every component renders, interactions in `play` work, no axe violations at WCAG 2.2 AA | < 60 s | yes | `test-fe`, `build-storybook` | |
| End-to-end | `frontend/e2e`: Playwright against `bin/wtrain` (the release build with embedded assets) on a fresh temp data dir, Chromium desktop 1280×800 and Pixel 7 | the critical journeys below, as a user performs them | < 3 min | no | `e2e` | |
| Accessibility sweep | Playwright + `@axe-core/playwright` on every route, both themes, 390 and 1280 px | contrast, labels, landmarks, focus order regressions | < 2 min | no | `a11y` (when `frontend/` changed) | `a11y` |

`go test` uses the standard library only (no testify), table-driven with `t.Run` subtests and `t.Helper()` in helpers. Playwright specs query by role and accessible name.

## Critical end-to-end journeys

Each is one Playwright spec file under `frontend/e2e/`, and each file starts against a fresh binary and data directory whose fixture runs `bin/wtrain admin init` and reads the printed credentials. Every spec except `first-run.spec.ts` then completes setup through the API with the `completeSetup` helper in `e2e/support/setup.ts`, which F-009 adds together with the setup redirect; F-009 also updates `login.spec.ts` (F-008) to call it. A spec that needs history calls `seedHistory` from `e2e/support/seed.ts` (F-017), which sets the profile time zone to the fixture's and writes `tests/testdata/history/history.json` through the API (`POST /api/v1/exercises`, then the `PUT` endpoints for workouts, workout exercises and sets), and pins the browser clock to the as-of instant of `reference.json` with `page.clock.install({ time: ... })` before the first navigation. The frontend sends `as_of` from the browser clock on every analytics and prefill call (05-ux-and-design.md, "Today"), so the seeded screens show exactly the reference numbers.

| Spec | Journey | Project |
| --- | --- | --- |
| `smoke.spec.ts` | The binary serves the shell at the base path; the app loads and logs in under the server's CSP without a refusal (F-054); `/healthz` is 200; a path outside the base path is 404 | desktop (M0) |
| `first-run.spec.ts` | Log in with generated credentials → forced password change → choose time zone and units → Today opens (F-009); F-042 extends it: Today shows the first-run checklist | desktop |
| `today.spec.ts` | With the history seeded: Today shows "Next: Pull-up" with `next_session` from `reference.json`, Plank's last value as `2:40`, the new-best and plateau cards, and the weekly chart, whose readout follows the mouse and returns to the current week; while the answers load, the date and the panel titles are already there; the a11y sweep runs on Today at 390 and 1280 px in both themes (F-042) | desktop |
| `log-session.spec.ts` | On Pixel 7, with the history seeded: start the suggested exercise from the Today hero (the name and `per_set` come from `analytics.next_session` in `reference.json`: Pull-up, 8 · 8 · 8 · 8 · 8) → the stepper for set 1 shows `per_set[0]` → "Log set 1 · 8 reps" saves it in one tap and the row shows "Saved" → the rest timer starts → log the remaining sets with the prefilled values → "Finish pull-up" → the workout summary shows 40 reps, "+1 vs last time" and "New best" (M-10). F-020's "two exercises make one workout", on its own binary: log Pull-up's plan → "Add exercise" offers no Pull-up → Bar dip (`PUT /workout-exercises/{id}` at position 1, 201) with its `next_target` plan → the "Exercise" switch survives a reload → "Finish workout" → the summary compares both (Bar dip 50, "+1 vs last time", no badge) → History shows one row for the day with both totals | mobile |
| `log-offline.spec.ts` | On Pixel 7: during a workout, go offline (`context.setOffline(true)`) → log two sets → banner shows "Offline — 2 sets waiting" → go online → banner clears, server has both sets exactly once (F-031). F-032 adds a second test: the same two offline sets → reload while still offline → the shell and the workout load from the cache with both sets "Waiting to sync" → go online → both sync once. A third: no answer although the browser says online → Today opens from the cache with its numbers' date and the banner, Start says it needs a connection, and works once there is one (I57-4) | mobile |
| `progress.spec.ts` | With the history seeded: Today's plateau card opens Bar dip's progress → open Pull-up from the exercise list → chart has 13 points and 8 PR markers (the `pr_events` of `analytics.exercises["pull-up"]` after the first session), and the arrow keys, Home and Escape read them → trend note matches the generated copy → long-gap note present | desktop |
| `history.spec.ts` | With the history seeded: History shows `fixture.months` as headings, newest first, and `fixture.counts.workouts` rows on one page, Plank's total as `2:40` → filter Pull-up from Nov 1 to Nov 30: the query string carries the filters and the rows are the November dates of `analytics.exercises["pull-up"]` → a row opens its workout → four more workouts in August make 31, and "Load more" brings the 31st under August with focus on it; the a11y sweep runs on History at 390 and 1280 px in both themes (F-046) | desktop |
| `fidelity.spec.ts` | The mockups at 390 and 1280 px in both themes, and the icons, against `docs/design/dtf-measurements.json`; with the history seeded, the real screens against the same values (F-057) | desktop |
| `text-size.spec.ts` | Phones of 320 to 390 px with the browser's text at 125, 150 and 200 %: on every screen, the Workout screen's Edit, the exercise picker and a running rest, no control or text leaves the screen and the page does not scroll sideways (F-057, I57-3) | desktop |
| `export.spec.ts` | With the history seeded: download `sets.csv`, `full.json` and the backup; the CSV has 254 data lines (`fixture.counts.set_entries`), the JSON validates against its schema, the backup passes `PRAGMA integrity_check` and holds every workout (F-050) | desktop |

## Fixtures

`tests/testdata/history/history.json` is the training-history fixture: a hand-shaped, deterministic history written by `tools/reference/make_history.py`, which is the only way to change it (edit the script, run `make reference`, commit both). Every workout, workout exercise and set in it is in the shape of `WorkoutPut`, `WorkoutExercisePut` and `SetPut` (04-api.md) with its client id, and every exercise is in the shape of `ExerciseCreate` plus a `key` slug. It covers what the metrics need: a reps exercise with added load on some sets, a one-sided exercise logged as `left` and `right` rows with an uneven side, a timed exercise, a warm-up set, a workout logged in another time zone late in the evening, a plateau, and a 17-day break that every exercise crosses.

<!-- BEGIN GENERATED: fixture-summary -->
| Fact | Value |
| --- | --- |
| Exercises | Pull-up (bilateral, reps), Bar dip (bilateral, reps), Pistol squat (unilateral, reps), Plank (bilateral, time) |
| Workouts | 27 |
| Exercise sessions (workout exercises) | 53 |
| Sets | 254 |
| First / last workout (local date) | 2026-09-28 / 2026-12-11 |
| Months with workouts | 2026-09, 2026-10, 2026-11, 2026-12 |
<!-- END GENERATED -->

The fixture reaches tests by two paths. `tests/analytics` converts it to analytics input values directly. API tests write it into a temp database with `servicetest.SeedHistory(t, services, userID)` (F-017), which creates the exercises and replays every `PUT` through the services, so the data in the database is exactly what the app would have stored. End-to-end specs use `seedHistory` (above), the same path through HTTP.

`tests/testdata/migrations/v<N>.db` is committed at each release that changes the schema (08-git-and-ci.md, "Releases"); `v1.db` is the 1.0 release's: schema version 5, an owner and the history fixture. `TestMigrate` starts from an empty database and from every fixture; `upgrades_every_fixture` fails when a released fixture is missing, does not hold what its release wrote (`v1.db`: 1 user, 4 exercises, 27 workouts, 53 workout exercises, 254 sets), loses rows on upgrade or takes no pre-migration backup. Until 1.0, the test also built each intermediate schema in place; no owner's database is at one, so that case went with the first fixture.

`dbtest.InitDB(t)` (in `tests/support/dbtest`) copies a template database that is migrated once per test binary (guarded by `sync.Once`) into `t.TempDir()` and registers cleanup; `webtest.New(t)` builds the server over it. Tests never share a database.

## Analytics golden tests

Expected values come only from `tools/reference/expected/reference.json`. A Go test may not compute an expected value with any function from `internal/`. Comparison tolerance: 0.0005 for values the reference stores with three decimals, exact equality for integers, dates and labels. When a definition changes, the order is: change the spec, change `reference.py`, run `make reference`, see the Go test fail, change Go, see it pass.

## Invariant tests

Each invariant in 01-domain-model.md has at least one test that breaks it through the API (`tests/api`) and expects the documented answer:

| Invariant | Test |
| --- | --- |
| I-01 | `TestUserScoping`: another user's token gets 404 `not_found` for every route that takes an owner's ID, and none of the owner's rows in a list; the owner's rows stay unchanged |
| I-02 | `TestStartWorkout/an_exercise_of_another_user_is_not_found` |
| I-03 | `TestPatchWorkout/end_before_start_is_400` |
| I-04 | `TestPatchExercise/rename_onto_another_name_is_409_and_onto_a_free_one_200` |
| I-05 to I-08 | `TestPutSet/a_set_that_breaks_its_exercise_is_400` (side, reps, duration and load against the exercise) |
| I-09 | none at the API, which deletes no exercise; the RESTRICT foreign key of 01-domain-model.md stands alone |
| I-10 | `TestAuthMiddleware/an_expired_session_or_token_is_401`, `TestLogout/clears_the_cookie_and_deletes_the_session`, `TestTokens/list_shows_last_use_and_a_revoked_token_gets_401` |
| I-11 | `TestStartWorkout/both_puts_create_then_a_repeat_changes_nothing`, `TestPutSet/logs_a_set_201_and_corrects_it_200`, and `TestUserScoping` for another user's ID |

## Performance checks

Two benchmarks run as tests with a hard ceiling (they fail, not just report). `TestPutSetLatency` times 200 sequential `PUT /api/v1/sets/{id}` calls through the router against a temp database holding the 5 000-workout fixture and requires a p95 under 50 ms. `TestAnalyticsLatency` builds 5 000 synthetic workouts (F-040's generator) in a temp database and requires `GET /api/v1/analytics/dashboard` (subtest `dashboard`, F-041) and `GET /api/v1/suggestions/next` (subtest `suggestion`, F-041) to answer in under 200 ms each on the CI runner, These ceilings are not built into the `race` job (`//go:build !race`): the race detector slows code 2 to 20 times, so it would measure the instrumentation, and `test-go` holds them on the same runner. The frontend has a Lighthouse-free check in `progress.spec.ts`: the dashboard's next-session card is visible within 1 s of navigation on the desktop project with the history seeded.
