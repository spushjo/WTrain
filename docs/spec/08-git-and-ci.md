# 08 Git and CI

Summary: how changes reach `main` and how releases are cut: trunk-based development with short-lived branches, Conventional Commits, one vertical slice per pull request with test evidence, squash merge, hooks that are never skipped, the full Makefile target list with one CI job per target, nightly jobs, releases with checksums, and the definition of done.
Read this when: you commit, open a pull request, change the Makefile, a hook or a workflow, or cut a release.

## Branching

Trunk-based. `main` is protected: no direct pushes, no force pushes, linear history, every required check green, branch up to date before merge, administrators included, because agents work with the owner's account. No approval is required, since GitHub does not let the owner approve a pull request opened from that account; merging is the approval. Work happens on short-lived branches named `type/short-desc` (for example `feat/log-set-prefill`, `fix/history-dst-gap`), branched from the latest `main`, merged within days, deleted after merge. Branch types are the commit types below. There are no release or develop branches; releases are tags on `main`.

Agent sessions follow the same model; a session's branch is named by the harness and treated as a `type/short-desc` branch.

## Commits

Conventional Commits 1.0: `type(scope): imperative summary` of at most 72 characters, a blank line, then a body that explains why the change was needed and what it changes for the user, wrapped at 72. Types: `feat`, `fix`, `perf`, `refactor`, `test`, `docs`, `build`, `ci`, `chore`, `revert`. Scopes are the area names `api`, `auth`, `analytics`, `export`, `log`, `ui`, `db`, `install`, `release`, `spec`, `deps`. A breaking change adds `!` and a `BREAKING CHANGE:` footer. Feature commits reference the feature ID in the footer: `Refs: F-017`. The `commit-msg` hook runs commitlint with `@commitlint/config-conventional` plus the scope list.

Example:

```text
feat(log): prefill sets from the previous session

Logging the same session as last time took nine taps because every
stepper started at zero. The log screen now asks /prefill and starts
each set at the NS-2 per-set targets, or at the previous session's
reps after a long break.

Refs: F-017
```

Every commit on `main` passes `make verify`, so `git bisect run make verify` always works. Squash merge guarantees this for merged pull requests (only the pull request's final tree lands, and it passed CI).

## Pull requests

One vertical slice per pull request: one feature from `.claude/feature_list.json`, or one fix, or one refactor. A pull request that would exceed about 600 changed lines outside generated files and lockfiles is split.

Template, `.github/pull_request_template.md`:

~~~markdown
## What and why
<!-- One paragraph. Link the feature (F-NNN) or issue. -->

## Test evidence
<!-- Required. The guard test: its failing run from before the change and its passing run after. -->
Before (red):
```
<command and its failing output, trimmed to the relevant test lines>
```
After (green):
```
<the same command, passing>
```
Tests kept, and what each guards:
<!-- One line per new or extended test. Then the criteria no test guards, and why that is acceptable. -->

End-to-end check, as a user would do it:
<!-- Playwright spec name and result, or the manual steps and a screenshot for UI changes. -->

## Checklist
- [ ] `make verify` passes locally
- [ ] Spec documents updated if behaviour or contract changed (the Handover names any scope change)
- [ ] Migration + upgrade test included if the schema changed
- [ ] `make gen` output committed if API structs or routes changed
- [ ] No existing test was weakened, skipped or deleted to get green; the scratch tests of this change are gone

## Handover
<!-- The next session starts from this section. -->
- Status: DONE | PARTIAL | BLOCKED
- Remaining: <PARTIAL only: exactly what is left>
- Blocker: <BLOCKED only: the format in .claude/skills/feature/SKILL.md, step 5>
- Notes: <what the next session cannot learn from the diff, or "none">
~~~

For a change no test can reach (workflow YAML, pure wiring), the evidence section names the command that demonstrates it instead, as .claude/CLAUDE.md requires.

## Merge strategy

Squash merge only, with the pull request title (a Conventional Commit header) as the commit header and the pull request description as the body (repository setting "Pull request title and description"), so the test evidence and the Handover stay in `git log`, which is the only progress record. Reasons: `main` gets one commit per slice, every one of which passed CI, which keeps `bisect` and the generated changelog clean; intermediate red commits made during TDD stay on the branch. Merge commits and rebase merges are disabled in the repository settings.

## Hooks

Installed by `npm install` in `frontend/` through husky (`"prepare": "cd .. && husky frontend/.husky"`), so every clone that builds the frontend has them.

| Hook | Runs | Budget |
| --- | --- | --- |
| `pre-commit` | lint-staged: ESLint `--fix` on staged `*.{js,ts,vue}`, Stylelint on staged `*.{css,vue}`, `gofumpt -d` (it exits 1 when it would reformat; `-l` exits 0) and `go vet` on the packages of staged `*.go` | under 10 s |
| `commit-msg` | commitlint | under 1 s |
| `pre-push` | `make test-go test-fe` | under 2 min |

Hooks and checks are never skipped: `--no-verify`, `HUSKY=0`, `-n`, `git commit --no-gpg-sign`-style bypasses, `t.Skip` added to get green, `.skip`/`.only` in Vitest or Playwright, and lint-disable comments without a reason on the same line are all forbidden. CI repeats every hook check, so a bypass only moves the failure. An ESLint rule (`no-restricted-syntax` on `.only`/`.skip`) and a golangci-lint `forbidigo` rule (`Skip`, `Skipf` and `SkipNow` of any `testing` type) enforce the last two.

## Makefile targets

The Makefile is the single entry point. Each CI job runs exactly one of these targets, with the same name. "PR" means on a pull request that changes what the job reads ("CI workflow outline").

| Target | What it runs | CI job | When |
| --- | --- | --- | --- |
| `help` | lists targets with descriptions | none | local |
| `deps` | `go mod download` and `npm ci` in `frontend/` | none (setup step of every job) | local |
| `dist-stub` | creates `internal/web/dist/.gitkeep` so `go:embed` compiles without a frontend build | none (dependency of Go targets) | local |
| `dev` | runs `go run ./cmd/wtrain run` with `WTRAIN_DEV=true` and Vite on :5173 proxying `/api` | none | local |
| `gen` | `go run ./tools/openapigen` | none | local |
| `gen-check` | `gen`, then `git diff --exit-code` on generated files | `gen-check` | PR |
| `reference` | `python3 tools/reference/make_history.py` then `python3 tools/reference/reference.py` (regenerates the fixture, the JSON and the doc blocks) | none | local |
| `reference-check` | `python3 tools/reference/make_history.py --check` and `python3 tools/reference/reference.py --check` | `reference-check` | PR |
| `spec-check` | `python3 tools/speccheck/speccheck.py --mermaid` (feature list against its schema, anchors and links, endpoint and field coverage, the dependency graph, `reference.py --check`, token table, the design map, the app's copies of the tokens and icons, Mermaid rendering with mermaid-cli 12.2.0) | `spec-check` | PR |
| `lint-go` | `golangci-lint run` (pinned v2.16.0; its gofumpt and goimports formatters fail it on unformatted code) | `lint-go` | PR |
| `lint-fe` | `eslint .` in `frontend/` (TS, Vue templates, a11y, no `.only`, and the layout through ESLint Stylistic, ADR-0021), and only through a slice's `index.ts` (ADR-0019) | `lint-fe` | PR |
| `lint-css` | `stylelint "src/**/*.{css,vue}"` and `node tools/check-styles.mjs` (component styles, ADR-0020) | `lint-css` | PR |
| `lint-sh` | `shellcheck --severity=style install.sh deploy/**/*.sh` and `actionlint` | `lint-sh` | PR |
| `lint` | `lint-go lint-fe lint-css lint-sh` | none (aggregate) | local |
| `format` | `golangci-lint fmt`, `eslint . --fix` (`lint` checks the same rules) | none | local |
| `typecheck` | `vue-tsc --noEmit` | `typecheck` | PR |
| `test-go` | `go test -shuffle=on -count=1 ./...` (the packages under `tests/`) | `test-go` | PR |
| `race` | `go test -race -shuffle=on -count=1 ./...` (CI installs gcc for this job only) | `race` | PR |
| `test-fe` | `vitest run` (every story in headless Chromium with the a11y addon) | `test-fe` | PR |
| `test` | `test-go test-fe` | none (aggregate) | local |
| `build-fe` | `npm run build` into `internal/web/dist` | none (dependency) | local |
| `build` | `build-fe`, then `go build` to `bin/wtrain` with `CGO_ENABLED=0` | none (part of `e2e`) | local |
| `build-storybook` | `storybook build` (compile-checks every story) | `build-storybook` | PR |
| `e2e` | `build`, then Playwright against `bin/wtrain` on a temp data dir (chromium, desktop and Pixel 7 projects) | `e2e` | PR |
| `migration-test` | Go migration upgrade tests from every `tests/testdata/migrations/v*.db` (also part of `test-go`; separate target for focused runs) | none | local |
| `verify` | `gen-check reference-check spec-check lint typecheck test build build-storybook e2e` | `verify` (needs every job, runs even when one fails, and is red if any failed or was cancelled; the required check) | PR |
| `vulncheck` | `govulncheck ./...` (pinned v1.11.0) | `vulncheck` | PR and nightly |
| `audit-fe` | `npm audit --omit=dev --audit-level=high` | `audit-fe` | nightly (needs the network) |
| `a11y` | `build`, then Playwright + axe-core over every page in both themes at 390 and 1280 px (`e2e/a11y.spec.ts`, the `a11y` Playwright project, which `e2e` leaves out) | `a11y` | nightly and PR |
| `release-artifacts` | cross-compile the release matrix, tar/zip (the Linux tarballs with `deploy/systemd/`'s units), write `SHA256SUMS` | `release` | tag |
| `docker` | `docker build` for the current platform, then `deploy/docker-test.sh`: the image's `WTRAIN_DATA_DIR`, volume, port and health check; its files against `gcr.io/distroless/static-debian12:nonroot` (only `/wtrain` and `/data` added); a non-root user; under 30 MB gzip-compressed; then `docker compose up --wait` of a copy of `docker-compose.yml` in `bin/docker-test` (with an override for the image under test and a free port) must become healthy within 120 s, create `./data/wtrain.db` on the host, answer `/healthz` from the host, print the owner's password and run the server as non-root | `docker` | PR, tag |
| `install-test` | `release-artifacts` for linux/amd64, then `deploy/install-test.sh`: builds an older release, one schema behind, from the parent of the newest commit that added a migration (so it needs the full history); starts a `debian:13-slim` container with systemd; serves the releases and `SHA256SUMS` from a local HTTP server; runs `install.sh` with `WTRAIN_RELEASE_URL` pointed at a tampered copy (it must refuse and leave nothing behind), then at the older release (checks the env file, the data directory, the enabled units, and logs in with the printed credentials), then `install.sh --upgrade` at the release under test (checks the env file is unchanged, the binary replaced, a pre-migration backup exists, the login still works) and starts `wtrain-backup.service` once; fails if the first install takes more than 120 s to a working login | `install-test` | nightly and PR |
| `fixture-db` | `VERSION=N`: write `tests/testdata/migrations/vN.db` from the current migrations, an owner and `tests/testdata/history/history.json` written through the services (`tools/fixturedb`); refuses a missing or non-numeric `N` and an existing file, since a released fixture is never rewritten | none | at release |
| `clean` | removes `bin/`, `internal/web/dist/*` except `.gitkeep`, caches | none | local |

### Targets added later

F-004 creates the CI jobs and the `verify` entries for the targets whose tooling exists after F-001 to F-003. A feature that brings a target's tooling adds that target's CI job and its place in `verify` in the same pull request:

| Target | Added by |
| --- | --- |
| `lint-css`, `build-storybook` | F-005 |
| `gen-check` | F-006 |
| `a11y` | F-011 |
| `install-test` | F-051 |
| `test-fe` (and in `pre-push`), Stylelint in `pre-commit` | F-005 |

`make verify` is the local gate and must pass before every push that is meant for review. Its run time budget on a developer laptop is 6 minutes.

## CI workflow outline

`.github/workflows/ci.yml`, on `pull_request`. Permissions `contents: read`. Every job checks out, sets up Go from `go.mod` and Node from the workflow's `NODE_VERSION` with caches, runs `make deps` where it needs it, then runs its one target.

A run does only the work that can have a new result:

- The `changes` job lists the changed files, and a job runs only when a file it reads is among them. On a new push it looks only at the new commits if `verify` passed on the ones before, and at the whole pull request otherwise.
- A new push cancels the run it replaces.
- Nothing runs on a push to `main`. A branch must be up to date to merge, so the pull request's last run tested the same files.

```yaml
name: ci
on: { pull_request: {} }
permissions: { contents: read }
concurrency: { group: the pull request, cancel-in-progress: true }
jobs:
  changes:          { steps: [checkout with full history, git diff per area] }
  gen-check:        { if: generated, steps: [checkout, setup-go, setup-node, make deps, make gen-check] }
  reference-check:  { if: reference, steps: [checkout, setup-python 3.13, make reference-check] }
  spec-check:       { steps: [checkout, setup-python 3.13, setup-node, make spec-check] }
  lint-go:          { if: go, steps: [checkout, setup-go, make lint-go] }
  lint-fe:          { if: frontend, steps: [checkout, setup-node, npm ci, make lint-fe] }
  lint-css:         { if: frontend, steps: [checkout, setup-node, npm ci, make lint-css] }
  lint-sh:          { if: shell, steps: [checkout, setup-go, make lint-sh] }
  typecheck:        { if: frontend, steps: [checkout, setup-node, npm ci, make typecheck] }
  test-go:          { if: go_tests, steps: [checkout, setup-go, make test-go] }
  race:             { if: go, steps: [checkout, setup-go, make race] }
  test-fe:          { if: frontend, steps: [checkout, setup-node, npm ci, playwright install chromium, make test-fe] }
  build-storybook:  { if: frontend, steps: [checkout, setup-node, npm ci, make build-storybook] }
  e2e:              { if: app, steps: [checkout, setup-go, setup-node, make deps, playwright install chromium, make e2e, upload test-results on failure] }
  vulncheck:        { if: go, steps: [checkout, setup-go, make vulncheck] }
  a11y:             { if: frontend, steps: [..., make a11y] }
  docker:           { if: docker, steps: [checkout, make docker] }
  install-test:     { if: installer, steps: [checkout with full history, setup-go, setup-node, make deps, make install-test] }
  verify:           { needs: [all of the above], if: always(), steps: [fail if any result is failure or cancelled] }
```

| Area | Files |
| --- | --- |
| `go` | Go files, `go.mod`, `go.sum`, `.golangci.yml`, `internal/` |
| `go_tests` | `go`, `tests/`, `reference.json`, and the two documents the Go tests read: 04-api.md and `feature_list.json` |
| `generated` | `go`, `frontend/src/shared/api/generated/` |
| `frontend` | `frontend/`, `internal/i18n/`, `reference.json`, `history.json` |
| `app` | `frontend`, `cmd/`, `internal/`, `go.mod`, `go.sum`, and `docs/mockups/` and `docs/design/` |
| `reference` | `tools/reference/`, `history.json`, `docs/spec/` |
| `shell` | shell scripts, hooks, `.github/workflows/` |
| `docker` | `Dockerfile`, `.dockerignore`, `docker-compose.yml`, `deploy/docker-test.sh` |
| `installer` | `install.sh`, `deploy/` |

`spec-check` always runs, because it reads documents from all over the repository. A change to `ci.yml` or the Makefile runs every job. A job that starts to read a file outside its area needs that file added to the area in the same pull request, or a change to it goes untested.

Jobs that need only Node install with `npm ci` in `frontend/`, because `make deps` also runs `go mod download`, which would fetch a Go toolchain the job never uses. `make e2e` depends on `build`, so the `e2e` job builds its own binary rather than downloading one. The `race` job uses the `gcc` of the `ubuntu-24.04` image. The `verify` job is the single required status check on `main`. It runs with `if: always()`, because GitHub counts a skipped required check as passed, and a job whose `needs` failed is skipped. A job whose area did not change is skipped, which passes, but blocks the merge when it ran and failed. Third-party actions are pinned by full commit SHA with the version in a comment; Dependabot updates them weekly. No workflow runs pull-request code with secrets.

`nightly.yml`, on `schedule: cron "17 2 * * *"` and `workflow_dispatch`: `vulncheck`, `audit-fe`, `a11y`, `install-test`. A failing nightly opens or updates one issue labelled `nightly`.

## Releases

Semantic versioning, tags `vMAJOR.MINOR.PATCH` on `main`, created by the owner (or an agent asked to) with `git tag -s` after `make verify` on that commit. `0.x` until the owner calls the MVP done.

`release.yml`, on tag push: runs `make verify`; runs `make release-artifacts` (linux amd64, arm64, armv7; darwin amd64, arm64; windows amd64) with `-ldflags -X github.com/spushjo/wtrain/internal/cli.Version=<tag>`; generates the changelog from Conventional Commits since the previous tag with `npx git-cliff@2.14.2` (config `cliff.toml`; sections Features, Fixes, Performance, Breaking changes); creates the GitHub Release with the artifacts, `SHA256SUMS` and the changelog; builds and pushes `ghcr.io/spushjo/wtrain:<version>` and `:latest` for amd64 and arm64 with `docker buildx`; smoke-tests the image by running `wtrain healthcheck` against a started container. The release job has `contents: write` and `packages: write`; nothing else does.

A release that increases the schema version also commits `tests/testdata/migrations/v<N>.db` (made by `make fixture-db`) in the release preparation commit, so every later migration is tested against it.

## Definition of done

A pull request is done when all of these hold:

1. The feature's acceptance criteria in `.claude/feature_list.json` are met. Each is guarded by a kept test that was seen failing, or the pull request names it as a gap with the reason, and no scratch test is left (07-testing-strategy.md, "Two kinds of tests").
2. The user journey works end to end in a browser against the built binary (Playwright for every journey in 07-testing-strategy.md, or recorded manual steps for purely visual changes).
3. `make verify` passes locally and the `verify` check is green.
4. Spec documents, generated types, translations (every key used and present), migrations and their upgrade tests are updated in the same pull request.
5. No test, lint rule or hook was weakened, skipped or bypassed.
6. `.claude/feature_list.json` changes only the `passes` flag of the delivered feature, and the pull request ends with a filled-in Handover section.
