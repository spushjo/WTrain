# 09 Implementation plan

The product is built in seven milestones of vertical slices, each slice one feature of `feature_list.json` that goes from database to screen with its tests, finished in one agent session. M0 is a walking skeleton that proves the whole delivery path before any domain code exists; M1 to M5 are the MVP; M6 is optional.

Read this when you pick the next feature, plan a session, wonder why a feature depends on another, or need to know what "done" means for a milestone.

## How the feature list encodes the plan

`feature_list.json` is the backlog and the single source of order. Its array order is the priority: an agent always takes the first feature whose `passes` is `false` and whose `depends_on` features all have `passes: true` (docs/agent/SESSION_PROMPT.md). `tools/speccheck/speccheck.py` guarantees that every dependency appears earlier in the array, that no dependency belongs to a later milestone, that milestones never go backwards along the array, and that the graph has no cycle. Each feature carries its acceptance criteria as Given/When/Then, the tests to write first (`tests_first`, each with its layer from 07-testing-strategy.md), and the spec sections it implements (`spec_refs`). The only field an agent changes is `passes`, and only after the feature's tests and its end-to-end or browser proof pass on the branch that will be merged.

A feature is sized for one session and usually one pull request of at most about 600 changed lines outside generated files and lockfiles (08-git-and-ci.md, "Pull requests"). If a feature needs more, it is delivered as consecutive pull requests, each a coherent, tested part that leaves `main` green; `passes` stays `false` until the last of them, and `progress.md` records exactly what remains. The feature is never split in the JSON.

## Milestones

| Milestone | Goal | Features | Exit demo |
| --- | --- | --- | --- |
| M0 Walking skeleton | Prove build, test, embed, release and CI end to end with no domain code | F-001, F-002, F-003, F-004 | Tag `v0.0.1`: the release has archives and `SHA256SUMS`; the binary from it serves the Vue shell and `/healthz` under a base path; `smoke.spec.ts` passes in CI |
| M1 Foundations | Everything every screen needs: tokens and blocks, codegen, translations, login, setup, tokens, the shell | F-005, F-006, F-007, F-008, F-009, F-010, F-011 | `first-run.spec.ts` passes: log in with generated credentials, change the password, choose time zone and units, see the empty Today with navigation in both themes |
| M2 History in | The owner's spreadsheet becomes WTrain data, exactly and reversibly, and the analytics engine is proven against the reference | F-020, F-012, F-013, F-014, F-021, F-022, F-023, F-024, F-025, F-026, F-040, F-044 | `import.spec.ts` and `export.spec.ts` pass; the golden tests reproduce every number of `reference.json`; reinterpretation and batch deletion work from the UI |
| M3 Logging | Log a session in one tap per set, online or offline | F-015, F-016, F-017, F-018, F-019, F-027, F-031, F-032 | `log-offline.spec.ts` passes on Pixel 7; a timed, a loaded and a one-sided exercise can be logged |
| M4 Insight | The screens that answer "what now" and "is it working" | F-041, F-042, F-043, F-045, F-046 | `log-session.spec.ts` and `progress.spec.ts` pass; Today and Exercise progress match the mockups' numbers and copy |
| M5 Operations | Install, upgrade, back up, restore, harden, release 1.0 | F-050, F-051, F-052, F-053, F-054, F-055 | `make install-test` passes; `v1.0.0` is released and installs with `install.sh` |
| M6 PostgreSQL (optional) | A second store, only if open question 11 is answered yes | F-060, F-061 | Service and golden tests pass on both stores |

The analytics engine (F-040) and the next-session rules (F-044) sit in M2, right after the import, for two reasons: the engine is pure and needs only imported data to be proven against the reference, and the Log screen in M3 prefills sets from NS-2 (F-016 depends on F-044).

## The walking skeleton

M0 exists to make every later slice cheap. F-001 creates `main.go` with the `run`, `migrate`, `version` and `healthcheck` subcommands (the Docker `HEALTHCHECK` and `make install-test` of F-004, F-051 and F-052 use the last), `internal/config` with the environment table of 06-architecture.md, `internal/database` with the DSN pragmas and an empty migration runner (it creates `schema_migration`), `internal/web` with the Gin server, the route registry holding only `GET /healthz`, graceful shutdown, and the SPA handler with the `<base href>` substitution; the Makefile with `help`, `deps`, `dist-stub`, `build`, `test-go`, `lint-go` and `format-check`. F-002 creates `frontend/` with Vite, Vue, TypeScript, Vitest, Playwright and the smoke journey, embedded through `make build`. F-003 adds backup-before-migrate, the exit codes 3 and 4 and the migration test harness (`testdata/migrations/`, the upgrade test that starts from an empty database until the first fixture exists). F-004 adds `.github/workflows/ci.yml` with one job per PR target, the hooks, commitlint, `release.yml`, `cliff.toml`, the Dockerfile and `make release-artifacts`. After M0, only the five targets listed in 08-git-and-ci.md, "Targets added later", touch the pipeline, each in the feature that brings its tooling.

Each feature that needs new tables adds the next numbered migration in its own pull request (ADR-0004), with every column, constraint and foreign key of 01-domain-model.md from the start (SQLite cannot add a foreign key to an existing table without rebuilding it): F-008 adds `user` and `auth_session`, F-010 `api_token`, F-012 `exercise` and `exercise_alias` (the uniqueness rules I-04 and I-05 span both, and F-013 only adds the alias API), and F-022 adds `workout`, `workout_exercise`, `set_entry`, `import_batch` and `import_row` together, because the import is the first feature that writes workouts and `workout.import_row_id` references `import_row`. F-015 and F-017 add no tables. F-020 and F-021 work on files and plans in memory; F-021's alias resolution reads `exercise` and `exercise_alias`; its preview marks no row `duplicate` until F-022, which makes the preview read `import_row` fingerprints (R-12) and existing workouts (W-06). Until `v1.0.0`, `testdata/migrations/` holds no fixture, and the upgrade test runs from an empty database and from a database at each intermediate version built in the test; F-055 commits `v1.db`.

## Critical path

```mermaid
flowchart LR
  F001[F-001 server] --> F002[F-002 Vue shell] --> F005[F-005 tokens]
  F001 --> F003[F-003 backups] --> F008[F-008 login]
  F001 --> F006[F-006 registry] --> F008
  F002 --> F007[F-007 i18n] --> F008
  F005 --> F008 --> F011[F-011 app shell] --> F012[F-012 exercises]
  F003 --> F020[F-020 readers] --> F012
  F012 --> F021[F-021 preview] --> F022[F-022 commit] --> F040[F-040 analytics] --> F044[F-044 next session]
  F012 --> F015[F-015 start workout] --> F016[F-016 prefill]
  F044 --> F016 --> F017[F-017 log sets] --> F019[F-019 finish] --> F045[F-045 summary]
  F017 --> F031[F-031 outbox] --> F032[F-032 PWA]
  F044 --> F041[F-041 analytics API] --> F042[F-042 Today]
  F042 --> F055[F-055 v1.0]
  F045 --> F055
  F032 --> F055
```

The longest chain is F-001 → F-003 → F-008 → F-011 → F-012 → F-021 → F-022 → F-040 → F-044 → F-016 → F-017 → F-019 → F-045 → F-055, fourteen sessions. Work off that chain (F-010, F-013, F-014, F-018, F-023 to F-027, F-043, F-046, F-050 to F-054) fills sessions while a chain feature is in review, because agents always take the first eligible feature in array order and the array interleaves them.

## Definition of done for a feature

A feature is done when all of these hold, and only then does the agent set `passes: true` in the same pull request: every acceptance criterion has a test that was seen failing before the code existed (the PR's red evidence) and passing after (green evidence); the `tests_first` tests exist under the named file and name; a user-facing feature has its e2e journey or a Playwright check that drives the real binary in a browser, plus its Storybook stories; `make verify` passes locally and in CI; the spec documents in `spec_refs` still describe the code (if the code had to differ, the spec was changed in the same PR with the reason); `progress.md` has the session note; and REVIEW.md finds nothing blocking. 08-git-and-ci.md, "Definition of done", is the full checklist.
