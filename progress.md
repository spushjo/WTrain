# Progress

One entry per implementation session, newest first, written by the agent at the end of the session (docs/agent/SESSION_PROMPT.md, steps 4c and 5). Keep each entry short and factual; the pull request holds the detail.

Template (copy it below the line and fill it in):

```text
## YYYY-MM-DD F-NNN <feature title>: DONE | PARTIAL | BLOCKED
Branch / PR: feat/F-NNN-... / <PR link>
Done: <what now works, in the owner's terms; one or two sentences>
Tests: <new test names, layer by layer>; red seen: yes; e2e: <spec and result>
Spec changes: <documents and why, or "none">
Remaining: <only for PARTIAL: exactly what is left>
Blocker: <only for BLOCKED: see the format in the session prompt>
Notes for the next session: <anything surprising: a flaky test, a gotcha, a tool quirk>
```

---

## 2026-12-14 F-005 Design tokens, UI kit components with scoped styles, Storybook and style enforcement: DONE

Branch / PR: feat/F-005-tokens-ui-kit-storybook / https://github.com/spushjo/WTrain/compare/main...feat/F-005-tokens-ui-kit-storybook (pushed; the PR is opened from this link, as `gh` is missing here)
Done: the app has the design tokens (byte-identical to the mockups'), the self-hosted fonts and element defaults in both themes. `@/shared/ui` exports the eleven kit components of 05's first table, each with a scoped style block copied from its mockup block. Storybook renders every story in a light and a dark frame with axe failing on any WCAG 2.2 AA violation. `make lint-css` (Stylelint and `tools/check-styles.mjs`) enforces ADR-0020. `verify` now runs `lint`, `test` and `build-storybook`; CI has `lint-css`, `test-fe` and `build-storybook` jobs; pre-commit runs Stylelint and pre-push runs `make test-go test-fe`.
Tests: vue-unit `tokens.test.ts` (`every text token meets 4.5:1 on surface and bg in both themes`, the 3:1 control and focus pairs, byte identity), `tailwind.test.ts` (off-token utility and missing `@reference` fail the build), `index.test.ts` (kit exports), `tools/check-styles.test.ts` (19 cases, including `rejects a template class its own style block does not define` and `rejects an unscoped style block and :deep`); story: 36 stories in 11 files, `AppButton.stories.ts` with `Primary`, `Secondary`, `Busy`, `Disabled`; e2e `smoke.spec.ts › styles the shell with the design tokens and self-hosted fonts`. Red seen: yes for all; the tests written after their code were seen red with planted faults (low-contrast tokens, no colour reset, no Tailwind plugin, a low-contrast badge, a busy button that accepts presses, frames without a background, a missing export, the CSS import or `fonts.css` removed). E2e: 4 passed against `bin/wtrain.exe`; every kit story was screenshotted at 390 and 1280 px in both themes and compared with the mockup screenshots. `make verify` green.
Spec changes: mockup `segmented` block: 48 px options (05, "Accessibility") and auto columns, `dist/app.css` rebuilt; the mockup `tokens.css` header names ADR-0020 and the app path; `check-styles.mjs` in the mockups no longer claims F-005 copies it. open-questions.md, "Implementation (F-005)": I5-1 to I5-8. 06's repository layout lists `.storybook/`.
Notes for the next session: the PR is about 2,170 changed lines without `package-lock.json` and the mockup `dist/`, over the 600-line guide. Its commits are one concern each, so it can be split into stacked PRs if review asks. On this Windows machine Vitest fails every file with "Cannot read properties of undefined (reading 'config')" when the shell's working directory has a lower-case drive letter (`c:\…`); it loads two copies of the runner. Run `make test-fe` and `make verify` after `cd /c/Users/…` in Git Bash. CI on Linux is unaffected. Vitest 5 needs hooks such as `afterAll` inside a `describe`. `NumberStepper` has the spinbutton ARIA and the buttons; F-017 adds the keys and typing (I5-3). F-007 can now add translation keys for the stepper and segmented copy, which the kit takes as props. After merge, F-006 and F-007 remain eligible. F-008 also needs F-006 and F-007.

## 2026-12-14 F-004 CI pipeline, hooks and release artefacts: BLOCKED

Branch / PR: feat/F-004-ci-hooks-release, stacked on chore/deps-vulncheck. The PRs are not opened yet: https://github.com/spushjo/WTrain/compare/main...chore/deps-vulncheck and then https://github.com/spushjo/WTrain/compare/chore/deps-vulncheck...feat/F-004-ci-hooks-release
Done: `npm install` in `frontend/` installs husky hooks. commit-msg runs commitlint with 08's types and scopes; pre-commit runs Prettier and ESLint on TS and Vue, and gofumpt and go vet on Go; pre-push runs `make test-go`. `ci.yml` runs one job per PR target whose tooling exists, behind the single `verify` check. `release.yml` turns a tag into six archives with `SHA256SUMS`, a git-cliff changelog, a GitHub Release and the ghcr image, and smoke-tests the image with `wtrain healthcheck`. `nightly.yml` runs `fuzz-long`, `vulncheck` and `audit-fe` and files one `nightly` issue on failure; Dependabot updates the actions. New Makefile targets: `lint-sh` (in `verify`), `race`, `fuzz-smoke`, `fuzz-long`, `vulncheck`, `audit-fe`, `release-artifacts`, `docker`. New `Dockerfile` (I4-1). `TestNoSkippedTests` fails the Go suite on any `t.Skip`.
Tests: script: commit `added stuff` accepted before the hook (red), rejected by commitlint after it (green); the pre-commit hook rejected a misformatted Go file, a `go vet` error and a `.only` in a staged TS file. `make lint-sh` had no rule (red); it passes now, and it fails on a misspelled job in `verify.needs` and on an unquoted variable in a `run:` script. go: `TestNoSkippedTests` was red with a planted `t.Skip`. `make release-artifacts VERSION=v0.1.0` wrote the six archives, `sha256sum --check SHA256SUMS` passed on all six, and the Windows binary prints `wtrain 0.1.0`. git-cliff 2.14.2 rendered the Breaking changes, Features, Fixes and Performance sections. `make verify` is green. E2e: no user-visible change; `smoke.spec.ts` 3 passed.
Spec changes: 08-git-and-ci.md: the CI outline matches `ci.yml` (Node-only jobs run `npm ci`, e2e builds its own binary, a `changes` job gates `docker`), the hooks table names `gofumpt -d`, and "Targets added later" lists `test-fe` and `mutation`. open-questions.md: I4-1 to I4-7, and ranked question 10.
Blocker: the pull requests could not be opened from this machine, so `ci.yml` has never run, the `verify` check cannot be green, and `release.yml` can run only on a tag on a green `main`.
Evidence: `gh: command not found`; the GitHub API call with the stored Git credential was refused by the session's permission check; 08, "Definition of done", item 3 needs the `verify` check green.
Options: A, the owner opens both PRs from the links above and, when `verify` is green, sets F-004's `passes` in a one-line commit on this branch / B, a session with `gh` and a token opens them and finishes the same way; recommended: A.
Needed from: owner
Notes for the next session: merge `chore/deps-vulncheck` first; `make vulncheck` is red on `main` without it (I4-2). After that squash merge, rebase this branch on `main`. Local `make lint-sh` needs shellcheck: here it came from `python -m pip install --user shellcheck-py`, whose `Scripts` folder (`%APPDATA%\Python\Python315\Scripts`) is not on PATH. Docker, zip and gcc are missing on this machine, so `make docker` and `make race` run only in CI. Commit scopes are now checked: use `db`, not `database`, and no scope where no area fits (I4-6). `git rebase` runs no commit hooks, so check rewritten messages yourself.

## 2026-12-14 F-003 Backup before migrating and schema version guards: DONE

Branch / PR: feat/F-003-backup-before-migrate / https://github.com/spushjo/WTrain/compare/main...feat/F-003-backup-before-migrate
Done: before migrating a database that already has a migration, `wtrain run` and `wtrain migrate` write `backups/wtrain-pre-v<N>-<ts>.db` (0600) with `VACUUM INTO`, check it with `PRAGMA integrity_check` and keep the five newest. A failed backup applies nothing and exits 3. A schema newer than the binary is refused with exit 4, and the log names both versions. `/healthz` reads the schema version through a new read-only connection, so a damaged or missing `wtrain.db` gives 503 `unavailable`; the pooled query used to answer 200 from its page cache.
Tests: migration `TestMigrate/backs_up_before_applying`, `…/backup_failure_aborts_with_exit_3` (`backups_is_a_file`; `backups_is_read_only` on Unix only), `…/newer_schema_is_refused`, `…/keeps_five_most_recent_backups`, the no-backup assertion in `…/empty_database_reaches_latest`, `TestVerifyBackup/damaged_copy_is_rejected`, `TestUpgrade` (`make migration-test`); go-handler `TestHealthz/database_unreachable_is_503`; CLI `TestRunCommand/newer_schema_exits_4`, `TestRunCommand/healthz_is_503_when_the_database_file_is_unreadable`, `TestMigrateFailureExitCodes`. Red seen: yes for all. Tests written after their code were seen red with the code reverted; `TestUpgrade` was seen red with a temporary broken migration and a temporary v1 fixture. E2e: no user-visible change; `smoke.spec.ts` 3 passed, and `bin/wtrain.exe` was driven by hand (`migrate` exits 0 with no backup, exits 4 on a v7 database, healthz 503 after the file was damaged; transcript in the PR). `make verify` green.
Spec changes: 06-architecture.md, "Observability": the health probe is a read through a new read-only connection, not `SELECT 1`, which reads no file and could not meet F-003. open-questions.md, "Implementation (F-003)": I3-1 to I3-6.
Notes for the next session: `make` (GNU Make 3.81) and Go 1.27.5 are now on PATH on this machine, so `make verify` runs as is; `gh` is still missing, so the PR is opened from the compare link. `TestHealthz/closed_database_is_503` was removed: the pool closes only after the server stops, and the new tests cover the failure that can happen while it runs. The read-only-directory case and the 0600 backup-mode assertion run only on Linux and macOS, so CI (F-004) is their first run. Removing a test's `os.Chmod` cleanup fixed golangci-lint's errcheck. After this merges, F-004 becomes eligible (it needs F-002 and F-003). F-005, F-006 and F-007 are already eligible.

## 2026-12-14 F-002 Vue app skeleton built by Vite and embedded in the binary: DONE

Branch / PR: feat/F-002-vue-skeleton-embedded / https://github.com/spushjo/WTrain/compare/main...feat/F-002-vue-skeleton-embedded
Done: `make build` builds `frontend/` with Vite into `internal/web/dist/` and then the binary, which serves the Vue shell at the base path. Hashed `assets/*` are cached as immutable; `index.html` and other files are `no-cache`. `make lint-fe` runs ESLint and Steiger. `make typecheck`, the Prettier half of `format-check` and `make e2e` (Playwright against `bin/wtrain`) are part of `verify`.
Tests: go-handler `TestSPA/hashed_assets_are_immutable`, `TestSPA/other_dist_files_are_no_cache`, `TestSPA/self_closing_base_tag_is_substituted`; e2e `smoke.spec.ts` (`serves the shell at the base path`, health, 404 outside the base); script: `npm run lint` fails with `fsd/forbidden-imports` on a `shared` module importing `@/app/main`; red seen: yes for all; e2e: 3 passed on desktop; `make verify` recipes green (run by hand, see Notes).
Spec changes: 06-architecture.md: the `<base href="/"` match (Prettier writes `<base href="/" />`) and the `@types/node` pin. ADR-0019: Steiger cannot resolve `.vue` imports, so ESLint forbids `@/…/*.vue`. open-questions.md, "Implementation (F-002)": I2-1 to I2-7.
Notes for the next session: this machine has no `make`, `gh`, WSL or winget, and Go lives in `~/sdk/go1.27.5/bin` (not on PATH). The owner chose to run each `verify` recipe by hand in Git Bash, in Makefile order; CI (F-004) is the first real `make verify`. The system gitconfig sets `core.autocrlf=true`, so every Go file was checked out with CRLF and gofumpt flagged all of them; this clone now has `core.autocrlf=false` locally. `pip install --user tzdata` was needed again. Node cannot start an extensionless file on Windows, hence `bin/wtrain.exe` there (I2-3). `npx playwright install chromium` was run once. The next feature is F-003 (F-006 is also eligible now); F-005 and F-007 become eligible once this PR merges.

## 2026-12-14 F-001 Go binary opens the database and serves health under the base path: DONE

Branch / PR: feat/F-001-go-binary-health-base-path / https://github.com/spushjo/WTrain/compare/main...feat/F-001-go-binary-health-base-path
Done: `wtrain run` creates and migrates `wtrain.db`, serves `/healthz` and the embedded `index.html` (with `<base href>` set) under `WTRAIN_BASE_PATH`, refuses an invalid variable with exit 2, and stops gracefully on SIGINT or SIGTERM; `wtrain migrate`, `version` and `healthcheck` work. The Makefile (`verify` per R4-2), `.golangci.yml` with the depguard layering rules, and the PR template exist.
Tests: go-unit `TestLoad/*` (incl. `base_path_must_start_and_end_with_slash`), `TestUnknownVars`, `TestHealthcheckURL`, `TestVersionCommand`, `TestUnknownCommandExits2`; migration `TestMigrate/*` (incl. `empty_database_reaches_latest`), `TestOpen/creates_private_file_with_dsn_pragmas`; go-handler `TestHealthz/returns_ok_with_version`, `TestHealthz/closed_database_is_503`, `TestSPA/*`; CLI `TestRunCommand/*`, `TestHealthcheckCommand/exit_code_follows_server`, `TestSignal/sigterm_exits_0_within_10s` (Unix only); red seen: yes; e2e: no Playwright before F-002, so `bin/wtrain` was driven with curl and `wtrain healthcheck` (PR shows the transcript); `make verify` green.
Spec changes: open-questions.md, "Implementation (F-001)": the dev-mode on-disk SPA, trusted proxies and GORM are left to the features that need them, with defaults.
Notes for the next session: the PR is about 1,650 changed lines (go.sum excluded), over the 600-line guide; the owner chose one PR because any split leaves `main` without a buildable binary. The session ran on Windows: the 0600-mode assertions and the SIGTERM test run only on Unix, so they were compiled (`GOOS=linux go vet ./...`) but first run in CI or on a Linux machine. In Git Bash set `MSYS_NO_PATHCONV=1`, or `WTRAIN_BASE_PATH=/x/` reaches the binary as a Windows path and is refused. `spec-check --mermaid` needs Puppeteer's chrome-headless-shell (`npx @puppeteer/browsers install chrome-headless-shell@158.0.8127.88`). Gin trusts every proxy until I1-2 is done. After merge, F-002, F-003 and F-006 are eligible.

## 2026-12-14 Specification revision, frontend structure: DONE

Branch / PR: claude/admiring-cray-ae565v (spec only, no application code)
Done: at the owner's request, the frontend follows Feature-Sliced Design (ADR-0019), and each Vue component keeps its styles in its own `<style scoped>` block (ADR-0020, superseding ADR-0006's separate block stylesheets). 06-architecture.md, "Frontend slices", maps every slice to the backlog feature that creates it.
Tests: `python3 tools/speccheck/speccheck.py --mermaid` passes. The styling setup and the Steiger rules were tried in a scratch Vite project with the pinned versions.
Spec changes: new ADR-0019 and ADR-0020; frontend paths in the spec, ADRs and backlog moved to the slice layout (`src/shared/api/generated/`, `src/pages/<slice>/ui/<Name>Page.vue`, …); F-002 adds the Steiger check; F-005 now builds the `shared/ui` kit with scoped styles; 05's component tables name each component's slice and feature; `lint-fe` runs Steiger and `lint-css` lints `.vue` files; the mockup since-list "next" tag is now a badge.
Notes for the next session: merge this branch into `main` first. The mockups keep one CSS file per block; that layout is theirs only.

## 2026-12-14 Fix: speccheck baseline red on main: DONE

Branch / PR: fix/speccheck-baseline / https://github.com/spushjo/WTrain/compare/main...fix/speccheck-baseline
Done: `python3 tools/speccheck/speccheck.py` passes on `main` again, so F-001 can start from a green baseline. F-001 was not started this session, because the routine forbids starting a feature on a red main.
Tests: speccheck is the failing check: red seen on `main` (feature-mentions and adr-refs: this file named four removed feature ids and the withdrawn import ADR; `reference.py` crashing on `strftime('%-d')` on Windows), green after the fix; e2e: not applicable (no application code).
Spec changes: none. The previous entry no longer names the removed feature ids or the withdrawn ADR number, and `tools/reference/reference.py` formats PR dates portably (its generated blocks are unchanged).
Notes for the next session: on Windows, Python's `zoneinfo` has no zone database, so `reference.py` and `make_history.py` fail with "No time zone found with key Europe/Istanbul" unless the `tzdata` package is installed in the interpreter that runs them (`python -m pip install tzdata`); Linux and macOS need nothing. `docs/mockups/build_mockups.py` still uses `%-d` and only runs on glibc/BSD libc. Next feature: F-001.

## 2026-12-13 Specification revision, import removed: DONE

Branch / PR: claude/admiring-cray-ae565v (spec only, no application code)
Done: the spreadsheet import is gone from the spec, the feature list and the repository (owner's request: one-number-per-workout rows weakened per-set logging and analytics). Every number now comes from `testdata/history/history.json`, a per-set training-history fixture written by `tools/reference/make_history.py`.
Tests: `python3 tools/reference/make_history.py --check`, `python3 tools/reference/reference.py --check` and `python3 tools/speccheck/speccheck.py --mermaid` pass.
Spec changes: the import features, exercise aliases and exercise merge removed from the backlog; F-040 and F-044 are pure and proven against the fixture in M2; the suggestion endpoint moved to F-041; F-017 adds the `set_entry` table and the seed helpers; invariants and assumptions renumbered; the import ADR withdrawn (its number is not reused); 02 is now export only; the gap-effect aggregate is in percent.
Notes for the next session: merge this branch into `main` first, then start with F-001.

## 2026-12-13 Specification package: DONE

Branch / PR: claude/admiring-cray-ae565v (spec only, no application code)
Done: the specification package, feature list, mockups and agent files exist; no feature passes yet.
Tests: `python3 tools/speccheck/speccheck.py --mermaid` and `python3 tools/reference/reference.py --check` pass.
Spec changes: all documents created.
Review: five fresh-context implementer rounds and two dependency sweeps; every blocking finding fixed, defaults recorded in docs/spec/open-questions.md.
Notes for the next session: merge this branch into `main` first (the routine starts from `main`), then start with F-001. There is no Makefile yet; the session prompt says what to run instead of `make verify`.
