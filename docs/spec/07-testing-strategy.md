# 07 Testing strategy

Summary: test-driven development rules adopted from 3x-ui and adapted to Go and Vue, the tests that are forbidden, and every test layer with what it runs against, what it must catch, its time budget and when it runs; plus fixtures, the golden-data contract and the invariant tests.
Read this when: you write or change any test, add a fixture, or wonder which layer should catch a bug.

## Rules

Red, green, refactor. Every change starts with a test that fails for the reason the change addresses. For a feature, write the test for the first acceptance criterion, watch it fail, write the code, watch it pass, refactor with the suite green, then the next criterion. For a bug, the first commit is a test that reproduces it and fails with the reported symptom.

If a test was written after the code, prove it anyway: revert the code (or comment out the line that matters), watch the test fail, restore. A test that passes either way certifies nothing and is deleted.

Every test names the failure it catches. Go subtest names and Vitest `it` titles state the behaviour (`TestPutSet/rejects_side_none_on_unilateral_exercise`, `it('logs the prefilled set in one tap')`), and every assertion's failure message says what went wrong in domain words: `t.Fatalf("trend for %s = %.3f, reference %.3f", ex, got, want)`.

When no test can reach a change (workflow YAML, Makefile wiring, a CSS layout tweak), say so in the pull request and name the command or screenshot that demonstrates it. Never write a stand-in test.

## Forbidden tests

Delete any of these you write or meet in code you touch:

1. Tests of getters, setters, constants, renames, pure map lookups or inputs the function can never receive.
2. Tests that restate the implementation: recomputing the expected value with the code's own formula or helper, or asserting that a mock was called exactly the way the code calls it.
3. Mocking the unit under test, or mocking so much around it that its real code path never runs. Go service tests use a real SQLite database, never a mock repository. Component tests mock HTTP at the network boundary (MSW), never the component's composables.
4. Assertions too weak to fail: `err != nil` alone, `len(x) > 0`, `toBeDefined()`, `toBeTruthy()` on objects, `not.toThrow()` alone, "renders without crashing".
5. Golden files, Storybook snapshots or Vitest snapshots regenerated to make a red test green. Analytics golden values come only from `tools/reference/reference.py`.
6. Extra cases that exercise no distinct branch, and tests written to raise coverage. There is no coverage threshold.

Mutation testing (nightly) is the objective check that tests can fail: a surviving mutant in a scoped package is a finding for the next session that touches that package.

## Layers

| Layer | Runs against | Must catch | Time budget | Pre-commit | Pre-push | PR (CI) | Nightly |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Go unit (pure packages: `analytics`, `importer`, `textkey`, `apitypes` validation) | in-memory values; testdata files | wrong formulas, thresholds, parsing, normalization, validation messages | whole layer < 15 s | `go vet` only | yes | `test-go`, `race` | mutation |
| Go service | real temporary SQLite from `dbtest.InitDB(t)` (a copy of a once-migrated template, about 5 ms each) | invariants I-01..I-15, transactions, idempotent PUT, import commit and reinterpretation, merge, scoping by user | < 45 s | no | yes | `test-go`, `race` | mutation |
| HTTP handler | `httptest` server built from the real registry, real services, temp SQLite | status codes, error envelope, scopes, CSRF, cookie flags, request binding, unknown-field rejection, pagination cursors | < 30 s | no | yes | `test-go` | |
| Contract | registry, Gin routes, this spec's 04-api.md tables, generated files, translation JSON | route ↔ docs drift both ways; stale generated TS/Zod/OpenAPI; missing or dead translation keys both ways | < 10 s | no | yes | `test-go`, `gen-check`, `test-fe` | |
| Migration upgrade | each `testdata/migrations/v<N>.db` copied to a temp dir, opened by the current binary's migration runner | data loss or corruption on upgrade; backup-before-migrate taken and valid; newer-schema refusal | < 20 s | no | yes | `test-go` | |
| Analytics golden | `tools/reference/expected/reference.json` and `testdata/import/training_data.xlsx` | any divergence between Go analytics/import and the independent reference | < 5 s | no | yes | `test-go`, `reference-check` | |
| Fuzz | `FuzzParseXLSX`, `FuzzParseCSV`, `FuzzSerialToLocal`, `FuzzNormalizeKey`, seeded from `testdata/import/fuzz/` | panics, infinite loops, excess memory on hostile files; round-trip properties | 20 s each in PR, 10 min each nightly | no | no | `fuzz-smoke` | `fuzz-long` |
| Vue unit | Vitest in Node: `src/lib/*` (units, prefill, outbox queue logic, formatting) | wrong conversions, copy rendering from the generated reference blocks, queue ordering | < 10 s | no | yes | `test-fe` | |
| Vue component | Vitest + Testing Library + jsdom, HTTP mocked with MSW from the generated Zod schemas' examples | component states (empty, loading, error, offline), keyboard behaviour, emitted events, i18n keys | < 40 s | no | yes | `test-fe` | |
| Storybook interaction | `@storybook/addon-vitest` in headless Chromium; every story's `play` function and the a11y addon (axe) | visual states render, interactions work, no axe violations at WCAG 2.2 AA | < 60 s | no | no | `test-fe`, `build-storybook` | |
| End-to-end | Playwright against `bin/wtrain` (the release build with embedded assets) on a fresh temp data dir, Chromium desktop 1280×800 and Pixel 7 | the critical journeys below, as a user performs them | < 3 min | no | no | `e2e` | |
| Accessibility sweep | Playwright + `@axe-core/playwright` on every route, both themes, 390 and 1280 px | contrast, labels, landmarks, focus order regressions | < 2 min | no | no | `a11y` (when `frontend/` changed) | `a11y` |
| Mutation | gremlins per scoped package | tests that cannot fail | ≤ 60 min per package | no | no | no | `mutation` |

`go test` uses the standard library only (no testify), table-driven with `t.Run` subtests and `t.Helper()` in helpers. Frontend tests use Vitest and `@testing-library/vue`; prefer queries by role and accessible name.

## Critical end-to-end journeys

Each is one Playwright spec file under `frontend/e2e/`, and each file starts against a fresh binary and data directory whose fixture runs `bin/wtrain admin init` and reads the printed credentials. Every spec except `first-run.spec.ts` then completes setup through the API with the `completeSetup` helper in `e2e/support/setup.ts`, which F-009 adds together with the setup redirect; F-009 also updates `login.spec.ts` (F-008) to call it.

| Spec | Journey | Project |
| --- | --- | --- |
| `smoke.spec.ts` | The binary serves the shell at the base path; `/healthz` is 200; a path outside the base path is 404 | desktop (M0) |
| `first-run.spec.ts` | Log in with generated credentials → forced password change → choose time zone and units → Today opens (F-009); F-042 extends it: Today shows the first-run checklist | desktop |
| `import.spec.ts` | Upload `training_data.xlsx` → preview shows 24 rows, 3 suggested exercises, W-05 → confirm aliases → commit → the Result section shows 24 workouts created and the batch page lists 24 rows → importing again reports 24 duplicates and creates nothing | desktop |
| `log-session.spec.ts` | On Pixel 7, with the snapshot imported: start the suggested exercise from the Today hero (the name and `per_set` come from `analytics.next_session` in `reference.json`: Bar dip, 9 · 9 · 9 · 9 · 8) → the stepper for set 1 shows `per_set[0]` → "Log set 1 · 9 reps" saves it in one tap and the row shows "Saved" → the rest timer starts → log the remaining sets with the prefilled values → "Finish bar dip" → the workout summary shows 44 reps, "+1 vs last time" and "New best" (M-10) | mobile |
| `log-offline.spec.ts` | On Pixel 7: during a workout, go offline (`context.setOffline(true)`) → log two sets → banner shows "Offline — 2 sets waiting" → go online → banner clears, server has both sets exactly once (F-031). F-032 adds a second test: the same two offline sets → reload while still offline → the shell and the workout load from the cache with both sets "Waiting to sync" → go online → both sync once | mobile |
| `progress.spec.ts` | Open Pull-up from the exercise list → chart has 9 points and PR markers → trend sentence matches the generated copy → long-gap note present | desktop |
| `export.spec.ts` | Download `sets.csv` and `full.json`; CSV has 24 data lines after import, JSON validates against its schema | desktop |

## Fixtures

`testdata/import/training_data.xlsx` is the owner's real workbook and is never modified; `reference.json` records its SHA-256 and a test fails if the file changes. Hand-built edge-case workbooks (hidden sheet, 1904 date system, DST gap, empty rows, formulas in data columns, a 50 001-row file generated at test time) are created in Go test helpers with excelize at test time, not committed as binaries, so their content is reviewable in code.

`testdata/migrations/v<N>.db` is committed at each release that changes the schema (08-git-and-ci.md, "Releases"). Before the first release, the upgrade test starts from an empty database and from a database produced by migration 1 plus the imported snapshot.

`dbtest.InitDB(t)` copies a template database that is migrated once per test binary (guarded by `sync.Once`) into `t.TempDir()` and registers cleanup. Service tests never share a database.

## Analytics golden tests

Expected values come only from `tools/reference/expected/reference.json`. A Go test may not compute an expected value with any function from `internal/`. Comparison tolerance: 0.0005 for values the reference stores with three decimals, exact equality for integers, dates and labels. When a definition changes, the order is: change the spec, change `reference.py`, run `make reference`, see the Go test fail, change Go, see it pass.

## Invariant tests

Each invariant in 01-domain-model.md has at least one service test, named after it:

| Invariant | Test |
| --- | --- |
| I-01 | `TestUserScoping/<service>/other_users_row_is_not_found`, one case per service method that takes an ID |
| I-02 | `TestPutWorkoutExercise/rejects_exercise_of_another_user` |
| I-03 | `TestPatchWorkout/rejects_end_before_start` |
| I-04 | `TestExerciseService/rename_onto_existing_name_or_alias_conflicts` |
| I-05 | `TestAliasService/alias_equal_to_a_name_conflicts` |
| I-06 | `TestPutSet/side_must_match_laterality` |
| I-07 | `TestPutSet/set_count_above_one_only_from_import` |
| I-08 | `TestPutSet/reps_required_on_manual_reps_exercise` |
| I-09 | `TestPutSet/time_exercise_requires_duration_and_no_reps` |
| I-10 | `TestPutSet/external_load_required` |
| I-11 | `TestImportService_Commit/one_workout_per_row` |
| I-12 | `TestImportService_Reinterpret/raw_cells_unchanged` |
| I-13 | `TestSchema/exercise_with_history_cannot_be_deleted` (a raw `DELETE` of an exercise referenced by a `workout_exercise` fails on the RESTRICT foreign key; no API deletes exercises, only merge, which moves the history first) |
| I-14 | `TestAuthenticate/expired_and_deleted_sessions_fail` (F-008) and `TestAuthenticate/revoked_and_expired_tokens_fail` (F-010) |
| I-15 | `TestPutIdempotency/<resource>/{create,repeat,replace,other_user}` |

## Performance checks

Three benchmarks run as tests with a hard ceiling (they fail, not just report). `TestPutSetLatency` times 200 sequential `PUT /api/v1/sets/{id}` calls through the router against a temp database holding the 5 000-workout fixture and requires a p95 under 50 ms. `TestAnalyticsLatency` builds 5 000 synthetic workouts (F-040's generator) in a temp database and requires `GET /api/v1/analytics/dashboard` (subtest `dashboard`, F-041) and `GET /api/v1/suggestions/next` (subtest `suggestion`, F-044) to answer in under 200 ms each on the CI runner, after `TestComputeLatency` (F-040) has held the pure computation over the same series under 200 ms; `TestImportLatency` requires the 24-row commit in under 2 s. The frontend has a Lighthouse-free check in `progress.spec.ts`: the dashboard's next-session card is visible within 1 s of navigation on the desktop project with the snapshot imported.
