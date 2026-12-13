# CLAUDE.md

Operational guide for agents working in this repository. It is the short, must-follow version; the specification in `docs/spec/` is the long form, and `frontend/CLAUDE.md` covers the Vue app. Read spec documents on demand, starting from the section a feature's `spec_refs` names; do not guess file locations or numbers that a document can answer.

WTrain is a self-hosted training log for one owner: one Go binary serving a Vue app, a REST API and a health check, storing everything in one SQLite file. It replaces the spreadsheet in `testdata/import/training_data.xlsx`.

## How work is organised

- `feature_list.json` is the ordered backlog. Take the first feature whose `passes` is false and whose `depends_on` all pass. One feature per session, one pull request per feature. The routine is in `docs/agent/SESSION_PROMPT.md`; follow it exactly.
- You may change only the `passes` field of `feature_list.json`, and only to `true` after the proof the session prompt requires. Never edit ids, order, criteria or tests there; if a feature is wrong, record it in `progress.md` and `docs/spec/open-questions.md`.
- `progress.md` gets one dated note per session (template at its top).
- Where code and spec disagree, the spec wins unless it is clearly wrong; then fix the spec in the same pull request and say why.

## Stack

- Backend: Go 1.27.5, Gin, GORM over pure-Go SQLite (`modernc.org/sqlite`, `CGO_ENABLED=0`, ADR-0003). Module `github.com/spushjo/wtrain`.
- Frontend: Vue 3 + TypeScript + Vite in `frontend/`, built into `internal/web/dist/` and embedded with `embed.FS`. Tailwind 4 as tokens only, BEM classes in templates (ADR-0006).
- Exact versions: `docs/spec/06-architecture.md`, "Pinned versions". Never add `^` or `~`.
- Tools in `tools/`: `openapigen` (Go), `reference` and `speccheck` (Python 3.12+, standard library only).

## Repo map

- `main.go`: CLI (`run`, `migrate`, `admin …`, `token create`, `backup`, `restore`, `healthcheck`, `version`).
- `internal/config`, `internal/textkey`, `internal/uuidv7`: leaf packages.
- `internal/database`: open, migration runner, backups, `migrations/NNNN_*.go`, `model/`, `dbtest/`.
- `internal/analytics`, `internal/importer`: pure functions. No database, no `net/http`, no `time.Now()`.
- `internal/service/<area>svc`: business rules and transactions; every method takes `userID`.
- `internal/web`: `routes.go` (THE route registry), `middleware/`, `controller/` (thin), `apitypes/`, `apierr/`, `openapi/`, `dist/`.
- `internal/i18n/translation/en-US.json`: the one translation file, shared with the frontend.
- `testdata/import/training_data.xlsx`: the owner's real workbook. Never modify it.
- `tools/reference/expected/reference.json`: the oracle for every data-derived number.
- `docs/spec/` (spec), `docs/adr/` (decisions), `docs/mockups/` (visual reference), `docs/agent/` (session prompt).

## Hard rules

- Simplest thing that meets the spec. No speculative knobs, settings, extension points or "while I was here" rewrites. Unrelated cleanup goes in its own commit.
- Correct fix over small fix: fix the cause, however many files that takes; never a guard that hides a symptom.
- Store raw facts, derive everything else on read. Times are UTC epoch milliseconds plus an IANA zone; quantities are integers in grams, milliseconds and seconds (ADR-0005).
- Every number shown to the owner comes from code in this repository. Analytics expectations come only from `reference.json`; never compute an expected value with code from `internal/`. A definition change goes spec → `reference.py` → `make reference` → failing Go test → Go (ADR-0012).
- A new or changed endpoint is one commit with: the registry entry in `internal/web/routes.go`, the handler, the row in `docs/spec/04-api.md`'s tables, and `make gen` output. `TestRouteRegistryContract` and `make gen-check` fail otherwise (ADR-0015).
- A model or table change ships with a new numbered migration (never `AutoMigrate`, never edit a released migration), its upgrade test, and regenerated types (ADR-0004).
- Generated files (`frontend/src/generated/*`, `internal/web/openapi/openapi.json`, `GENERATED` blocks in the spec) are never edited by hand.
- A new translation key is added to `en-US.json` and used in the same commit; the dead-key test fails both ways.
- Every service query is scoped by `userID` (I-01). A row of another user is `404`, never `403`.
- Training-data writes use client UUIDv7 ids and idempotent `PUT` (ADR-0008). Do not add `POST` for workouts, workout exercises or sets.
- Comments in committed Go and TS: two lines at most per block, spent on why, not what. Rename instead of annotating.
- Never `git commit --no-verify`, never skip or disable a hook, never `t.Skip` or `.skip` a test to get green.
- Conventional Commits: `type(scope): imperative summary`, body says why, footer `Refs: F-NNN` (08-git-and-ci.md, "Commits").

## Tests: TDD, and only tests that can fail

- Red, green, refactor. Feature: write the test for the first acceptance criterion, watch it fail for the right reason, make it pass, refactor, next criterion. Bug: the first commit is a failing reproduction.
- A test written after the code must be proven: revert the code, see red, restore.
- Every test names the failure it catches; assertion messages say what went wrong in domain words.
- Forbidden (delete on sight): tests of getters, constants or renames; tests that recompute the expected value with the same formula; mocking the unit under test; assertions too weak to fail (`err != nil` alone, `len > 0`, `toBeDefined()`); snapshots or golden files regenerated to match new output; cases that exercise no new branch; tests written for coverage.
- When no test can reach a change (workflow YAML, Makefile wiring, a layout tweak), say so in the PR and name the command or screenshot that shows it.
- Layers, budgets and when each runs: `docs/spec/07-testing-strategy.md`.

## Go conventions

- Standard `testing` only (no testify). Table-driven with `t.Run`, `t.Helper()` in helpers, exact values and typed errors asserted.
- Real dependencies over mocks: `dbtest.InitDB(t)` for a temp SQLite (copies a once-migrated template), `httptest` with the real registry for handlers.
- Errors cross layers as `apierr` types; controllers call `apierr.Write(c, err)`. Never `panic` for control flow.
- `golangci-lint run` must pass (gofumpt, goimports, depguard layering rules from 06-architecture.md).

## Frontend conventions (full version: frontend/CLAUDE.md)

- BEM classes only in templates; styles live in `src/styles/blocks/<block>.css` with `@apply` of token utilities; no `<style>` in `.vue` files; raw colours only in `tokens.css`.
- Server state through TanStack Query; every response parsed with the generated Zod schema; forms validate with the same schemas (ADR-0013).
- Every string through vue-i18n; every interactive element reachable by keyboard with a visible focus ring.

## Build, test, verify

A fresh clone has no `internal/web/dist/`, so `go build ./...` fails on the embed pattern. Run `make deps` once (Go modules, `npm ci`, hooks); every Go target depends on `make dist-stub`. `npm test` includes headless-Chromium projects, so run `npx playwright install chromium` once in `frontend/`.

    make verify   # gen-check reference-check spec-check lint format-check typecheck test build build-storybook e2e

That is the gate before every push meant for review. CI additionally runs `race` and `fuzz-smoke` on every PR, `a11y` when `frontend/` changed, `install-test` when the installer changed, and the nightly jobs. Run `make race` when you touch concurrency, `make fuzz-smoke` when you touch the importer or `textkey`, and `make help` for every target.

`make dev` runs the server with `WTRAIN_DEV=true` and Vite on :5173. After a frontend change, the binary serves new assets only after `make build`.

## Definition of done

1. Every acceptance criterion of the feature has a test seen red then green; the `tests_first` tests exist with the given names.
2. A user-facing change has browser proof: its e2e journey or a Playwright check against `bin/wtrain`, plus Storybook stories for new components.
3. `make verify` passes; the diff is focused; spec and code agree.
4. `progress.md` has the session note; `passes` is set to `true` in the same PR only when 1 to 3 hold.
5. Nothing blocking under `REVIEW.md`.
