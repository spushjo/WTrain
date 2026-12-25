# 06 Architecture

Summary: how WTrain is built and run: the repository layout, the path of a request through the layers and the rules that keep each layer honest, configuration from environment variables, authentication and security, backup and restore, packaging and installation as one binary, the management CLI, and observability.
Read this when: you create a package or file and need to know where it belongs (frontend: "Frontend slices"), add configuration, touch auth, the database layer, the binary's startup, packaging, or logging.

## Shape of the system

One Go binary, `wtrain`, serves the Vue single-page app (built by Vite and embedded with `embed.FS`), the REST API and a health endpoint from one HTTP listener. It stores everything in one SQLite file. There are no other processes, no cache, no queue, no cron. The browser is the only client besides API-token scripts.

```mermaid
flowchart LR
  B[Browser: Vue SPA + service worker + IndexedDB outbox] -- HTTPS JSON --> W
  S[Script with API token] -- HTTPS JSON --> W
  subgraph W[wtrain binary]
    R[Gin router from route registry] --> M[Middleware]
    M --> C[Controllers]
    C --> SV[Services]
    SV --> A[internal/analytics, pure]
    SV --> D[internal/database: GORM + modernc SQLite]
    E[embed.FS: dist, translation, openapi.json]
  end
  D --> F[(wtrain.db)]
```

## Repository layout

```text
.
├── cmd/wtrain/                  main.go: the entry point; calls internal/cli
├── go.mod / go.sum              module github.com/spushjo/wtrain, go 1.27, toolchain go1.27.5
├── Makefile                     canonical task runner; mirrors CI (08-git-and-ci.md)
├── Dockerfile, .dockerignore    multi-stage image (see "Packaging")
├── docker-compose.yml           the image with ./data mounted at /data
├── install.sh                   Linux installer with sha256 verification
├── deploy/systemd/              wtrain.service, wtrain-backup.service, wtrain-backup.timer
├── deploy/*-test.sh             make install-test and make docker (08-git-and-ci.md)
├── .golangci.yml                golangci-lint v2 config (gofumpt, goimports, depguard layering rules, forbidigo)
├── internal/
│   ├── cli/                     the CLI: flag + subcommand switch (cobra-free), Run and Main
│   ├── config/                  env parsing into a Config struct, defaults, validation
│   ├── database/                Open, migration runner, backup-before-migrate, VACUUM INTO
│   │   ├── migrations/          0001_init.go, 0002_…: forward-only SQL (01-domain-model.md)
│   │   └── model/               GORM structs, one file per table
│   ├── textkey/                 Normalize (NFKC + case fold + whitespace), leaf package
│   ├── uuidv7/                  New(), Valid(); wraps github.com/google/uuid
│   ├── analytics/               pure metric functions M-01..M-10, NS-1, NS-2 (03-analytics.md)
│   ├── i18n/                    loads translation/*.json for Go; translation/ is shared with the frontend
│   │   └── translation/en-US.json
│   ├── service/                 business logic and transactions, one package per area:
│   │   ├── authsvc/  tokensvc/  profilesvc/  exercisesvc/  workoutsvc/
│   │   └── analyticssvc/  exportsvc/  backupsvc/
│   └── web/
│       ├── server.go            builds the Gin engine from the registry, TLS, graceful shutdown
│       ├── routes.go            THE route registry (04-api.md)
│       ├── middleware/          request id, logging, recover, security headers, body limit, auth, csrf, scope
│       ├── controller/          thin handlers, one file per resource group
│       ├── apitypes/            request/response structs with json + example tags and Validate()
│       ├── apierr/              the error envelope and code→status table
│       ├── openapi/             generated openapi.json (embedded)
│       └── dist/                Vite output (gitignored, embedded; `make dist-stub` creates a placeholder)
├── tools/
│   ├── openapigen/              Go → TS types, Zod, OpenAPI
│   ├── reference/               Python reference implementation + expected/reference.json
│   └── speccheck/               scripted checks of the spec package
├── tests/                       black-box tests (07-testing-strategy.md, ADR-0022)
│   ├── api/  cli/  migrations/  analytics/   one package per surface
│   ├── support/                 webtest (the real server, settable clock), dbtest (migrated temp DB), servicetest (SeedHistory)
│   └── testdata/                history/history.json (the fixture), migrations/v<N>.db per released schema
├── frontend/                    Vue app (.claude/rules/frontend.md); .nvmrc holds 26
│   ├── src/{app,pages,widgets,features,entities,shared}   Feature-Sliced Design layers ("Frontend slices", ADR-0019)
│   ├── e2e/                     Playwright specs, run against the built binary
│   ├── .storybook/              Storybook config; every story renders in both themes
│   ├── public/icons/            the manifest's 192 and 512 px PNGs, rendered by tools/icons/ (F-032)
│   ├── tsconfig.sw.json         the service worker's WebWorker types (src/app/sw/sw.ts)
│   ├── tools/check-styles.mjs   component-style enforcement (ADR-0020)
│   └── tools/icons/             icon.svg and render.mjs, which draws it with the tokens and Barlow Condensed
├── .github/                     CI workflows, the pull request template, CONTRIBUTING.md (working with the sessions)
├── .claude/                     agent files: CLAUDE.md (operational guide), skills/feature/ (/feature), REVIEW.md, the backlog
│                                (feature_list.json and its schema), rules/frontend.md, agents/design-reviewer.md,
│                                settings.json (permissions)
└── docs/                        spec/, adr/, mockups/
```

## Pinned versions

Every version below was the current stable release on 2026-12-13 (the Stylelint Vue support pins on 2026-12-14) and is pinned exactly (no `^` or `~` in `package.json`, exact versions in `go.mod`, a fixed `@vX` in tool installs). Upgrades are their own `chore(deps)` pull requests with a green `make verify`.

| Area | Pins |
| --- | --- |
| Runtimes | Go 1.27.5 (`toolchain go1.27.5`), Node 26.15.0 (`frontend/.nvmrc` holds `26`; CI uses `26.15.0`), Python 3.12 or later for `tools/` (standard library only; CI uses the `ubuntu-24.04` system Python) |
| Go modules | `github.com/gin-gonic/gin` v1.12.0, `gorm.io/gorm` v1.31.2, `gorm.io/driver/sqlite` v1.6.0, `modernc.org/sqlite` v1.64.0, `github.com/google/uuid` v1.6.0, `golang.org/x/crypto` v0.61.0, `golang.org/x/text` v0.45.0 (`textkey`) |
| Go tools | golangci-lint v2.16.0, gofumpt v0.12.0, govulncheck v1.11.0, actionlint v1.7.12; shellcheck from the `ubuntu-24.04` runner image |
| Frontend runtime | vue 3.5.47, vue-router 5.7.1, @tanstack/vue-query 5.108.7, pinia 4.1.0, zod 4.6.7, vue-i18n 11.4.29, reka-ui 2.12.0, idb 8.0.4, workbox-window, workbox-core, workbox-precaching, workbox-routing and workbox-strategies 7.4.1 (R3-15), @fontsource/roboto 5.3.1, @fontsource/barlow-condensed 5.3.1 (only the app icon, until F-057 redraws it) |
| Frontend build | vite 8.4.2, @vitejs/plugin-vue 6.1.1, tailwindcss 4.3.5, @tailwindcss/vite 4.3.5, vite-plugin-pwa 2.0.0, typescript 6.0.3, vue-tsc 3.4.1 (ADR-0014), @types/node 26.6.12 (for the Node-side config and e2e files) |
| Frontend tests | vitest 5.1.2 (the stories only), @vitest/browser-playwright 5.1.2, @playwright/test 1.66.0, @axe-core/playwright 4.14.1, storybook 11.0.5 with @storybook/vue3-vite, @storybook/addon-vitest, @storybook/addon-a11y and @storybook/addon-docs 11.0.5 |
| Frontend lint and hooks | eslint 10.17.0, eslint-plugin-vue 10.13.0, vue-eslint-parser 10.5.1, typescript-eslint 8.75.0, eslint-plugin-vuejs-accessibility 2.6.3, @stylistic/eslint-plugin 6.1.0, stylelint 18.2.0, stylelint-config-standard 41.1.0, stylelint-config-recommended-vue 2.0.0, postcss-html 2.0.1, stylelint-declaration-strict-value 1.13.0, husky 9.1.7, lint-staged 17.7.0, @commitlint/cli and @commitlint/config-conventional 21.3.0 |
| Release and docs tooling | git-cliff 2.14.2 (npm package, run with `npx git-cliff@2.14.2`; config in `.github/cliff.toml`), @mermaid-js/mermaid-cli 12.2.0 (spec check only) |
| Images | `node:26.15.0-alpine`, `golang:1.27.5-alpine`, `gcr.io/distroless/static-debian12:nonroot` |

## Request lifecycle

```mermaid
sequenceDiagram
  participant B as Browser
  participant G as Gin (registry)
  participant MW as Middleware chain
  participant C as Controller
  participant S as Service
  participant DB as SQLite
  B->>G: PUT {base}api/v1/sets/{id}
  G->>MW: RequestID → AccessLog → Recover → SecurityHeaders → BodyLimit(1 MiB) → Authenticate → CSRF → RequireScope(write)
  MW->>C: ctx with Principal{UserID, Scopes, Via}
  C->>C: bind JSON into apitypes.SetPut, Validate()
  C->>S: workoutsvc.PutSet(ctx, principal.UserID, id, input)
  S->>DB: BEGIN, load workout_exercise scoped by user, check I-02 and I-05 to I-08, upsert, COMMIT
  S-->>C: model.SetEntry, created bool
  C-->>B: 201 or 200 apitypes.SetEntry
```

AccessLog wraps Recover, so a recovered panic still gets its access line with status 500 (I54-1). The first five run for every request, including the SPA and requests outside `{base}`.

Errors travel as typed Go errors (`apierr.NotFound`, `apierr.Validation{Fields}`, `apierr.Conflict{Code}`) from services to controllers; one function `apierr.Write(c, err)` maps them to the envelope (04-api.md). Any other error is logged with the request id and answered as `500 internal`.

Serving the SPA under the base path. Vite builds with `base: './'`, so every asset URL in `index.html` is relative. `internal/web/spa.go` serves `dist/` under `{base}` with `Cache-Control: public, max-age=31536000, immutable` for `assets/*` and `no-cache` for everything else. Any `GET` under `{base}` that is not a file, not under `{base}api/` and not `{base}healthz` returns `index.html` (history-mode fallback). Before sending `index.html` the server replaces the literal `<base href="/"` (so both `<base href="/">` and Prettier's `<base href="/" />` match) with `<base href="{base}"` and gives every `<script` the response's CSP nonce. The frontend never hard-codes the base: `src/shared/lib/basePath.ts` exports `basePath = new URL(document.baseURI).pathname`, the router uses `createWebHistory(basePath)`, the API client prefixes `basePath + 'api/v1'`, and the service worker is registered with `scope: basePath`. `manifest.webmanifest` is served as `application/manifest+json` (R4-28), and `sw.js` is `no-cache` like every unhashed file, so a release is found on the next launch. The worker precaches `index.html` by fetching it from the server, so its copy carries the substituted base, and every hashed asset, the icon sprite included (F-057). Vite's dev server serves at `/` with `<base href="/">` unchanged and proxies `/api` and `/healthz` to `http://127.0.0.1:8484`.

## Layering rules

These rules are enforced where a tool can enforce them (golangci-lint `depguard` and `forbidigo`) and by review (REVIEW.md) where it cannot.

1. Controllers bind, validate, call one service method and shape the response. No GORM, no SQL, no business rules in `internal/web/controller`. (depguard: controller may not import `gorm.io/gorm` or `internal/database`.)
2. Services own transactions and every invariant of 01-domain-model.md. Every service method takes `userID` as an explicit parameter and every query filters by it (I-01).
3. `internal/analytics` is pure: no database, no `net/http`, no `time.Now()` (as-of and clock values are parameters). depguard forbids `internal/database`, `gorm.io/*` and `net/http` there, and forbidigo forbids `time.Now`, `time.Since` and `time.Until` outside its tests.
4. `internal/textkey`, `internal/uuidv7` and `internal/config` are leaves and import nothing from `internal/`.
5. Generated files (`frontend/src/shared/api/generated/*`, `internal/web/openapi/openapi.json`, `internal/web/dist/*`) are never edited by hand.
6. A schema change ships with its migration, its upgrade test and regenerated API types in the same commit.
7. Only `internal/database` opens the database or runs raw SQL; services use GORM through the `*gorm.DB` they are given. Raw SQL inside services is allowed only through `database.Raw` helpers that are covered by a test on SQLite (and, from M6, PostgreSQL).
8. In `frontend/src/`, a module imports only from Feature-Sliced Design layers below its own, never from another slice on its own layer, and from another slice only through its `index.ts` (ADR-0019; Steiger in `make lint-fe`). Slices live where "Frontend slices" puts them.

## Frontend slices

The frontend follows Feature-Sliced Design (ADR-0019). This table is the slice map: every slice the backlog needs, where it lives and which backlog feature creates it. Later features add to a slice without moving it. A slice that is not listed is added here in the pull request that creates it. Placement is "pages first": code used by one page stays in that page's slice, which is why most components below sit under `pages`. Components are named after their BEM block. Their blocks, elements and states are in 05-ux-and-design.md, "Components and BEM blocks".

| Slice | Segments and contents | Created by | Used by |
| --- | --- | --- | --- |
| `app` | `main.ts`, `App.vue`; `router/` (route table, session and setup guards); `providers/` (TanStack Query, Pinia, vue-i18n); `styles/` (`index.css`, `fonts.css`, `base.css`); `sw/` (`sw.ts` the service worker, `routes.ts` what it caches, `takeover.ts` when a new release takes over, `register.ts` its registration from `main.ts`) | F-002 (F-005 styles, F-008 providers and guard, F-032 `sw/`) | |
| `pages/login` | `ui/LoginPage.vue` with its form | F-008 | router |
| `pages/setup` | `ui/SetupPage.vue` | F-009 | router |
| `pages/today` | `ui/TodayPage.vue` with the hero panel, `SinceList`, `WeekBars`, `FirstRunChecklist`; its queries come from `entities/analytics` and `entities/workout` | F-008 placeholder, F-015, F-042 | router |
| `pages/log` | `ui/LogPage.vue`, `SetList`, `RestTimer`, the set form (steppers, side, RIR); `model/` `prefill.ts` (set-list rows, the stepper's start value, load and side, and the load to send), `queued.ts` (the outbox's sets over the server's, F-031, and its added workout exercises, F-020), `useRestTimer.ts` and its Pinia store; `api/prefill.ts` (the prefill query) | F-015 (F-016 prefill, F-017 set form, F-018 timer, F-027 timed, loaded and one-sided, F-020 several exercises) | router |
| `pages/workout` | `ui/WorkoutPage.vue` with its edit mode, `WorkoutSets`, the summary panel `SessionSummary`; `model/edit.ts` (start time in the workout's zone, bodyweight in profile units); `api/summary.ts` (`GET /workouts/{id}/summary`, keyed under the workout) | F-019 (F-045 summary) | router |
| `pages/history` | `ui/HistoryPage.vue` (the filters in the query string, Load more), `WorkoutList` (month sections; its `focusWorkout` puts focus on a row) | F-011 placeholder, F-046 | router |
| `pages/exercises` | `ui/ExercisesPage.vue` | F-011 placeholder, F-012 | router |
| `pages/exercise-form` | `ui/ExerciseFormPage.vue` (new and edit) | F-012 | router |
| `pages/exercise-progress` | `ui/ExerciseProgressPage.vue`, `ProgressChart`, `ChartLegend`, `TrendNote`, `fixture.ts` (F-041's answer for a fixture exercise from `reference.json`, for its tests and stories only) | F-042 placeholder, F-043 | router |
| `pages/settings` | `ui/SettingsPage.vue` | F-009 (profile fields, password), F-011 (theme, language) | router |
| `pages/security` | `ui/SecurityPage.vue`; `model/browserName.ts` (a session's browser and system from its user agent); `api/` sessions and tokens queries and mutations, and the logout of this device | F-010 | router |
| `pages/data` | `ui/DataPage.vue` | F-026 (F-050 backup download) | router |
| `pages/not-found` | `ui/NotFoundPage.vue` | F-011 | router |
| `widgets/app-shell` | `ui/AppShell.vue`, `NavBar`, `ConnectionBanner`; `model/sections.ts` (which destination each route belongs to) | F-011 (F-031 banner states) | `app` |
| `features/edit-profile` | `ui/ProfileFields.vue` (time zone, units), `TimeZoneSelect`; `lib/zones.ts` (the zone list) | F-009 | setup, settings |
| `features/change-password` | `ui/ChangePasswordForm.vue`, `api/changePassword.ts` | F-009 | setup, settings |
| `features/switch-theme` | `model/theme.ts` (`applyTheme` and the `wtrain.theme` copy), `model/useTheme.ts`, `ui/ThemeSwitch.vue` | F-011 | `widgets/app-shell`, settings |
| `features/pick-exercise` | `ui/ExercisePicker.vue` (dialog sorted by days since), `model/order.ts` (`byDaysSince`, the picker's order) | F-015 | today, log |
| `features/start-workout` | `model/useStartWorkout.ts` (creates the workout and its first exercise through the outbox, then opens `log`) (F-015), `ui/StartWorkoutButton.vue` (the first feature with a second page that starts a workout, I15-7) | F-015 | today, exercise-progress |
| `entities/owner` | `api/` `meQuery` (with the `wtrain.me` copy and `forgetMe`), profile query and mutation | F-008 (F-009 profile, F-032 the `wtrain.me` copy) | `app`, pages, features |
| `entities/exercise` | `api/` exercise queries and mutations; `lib/` laterality and measure words | F-012 | pages, features |
| `entities/workout` | `api/` workout list (`workoutListQuery`, an infinite query keyed under `workouts` by its filters, F-046), detail, active and summary queries; workout and workout-exercise writes through the outbox | F-015 (F-019, F-045, F-046 queries) | pages, features |
| `entities/set` | `api/` set writes and deletes through the outbox | F-017 | log, workout |
| `entities/analytics` | `api/` dashboard (`dashboardQuery`, F-042), exercise analytics (`exerciseAnalyticsQuery`, F-043) and next-session queries (all send `as_of`, none keys on it, I32-2); `ui/TargetSets.vue`, `InsightList.vue`, `NextTarget.vue` (the target, its reason and the per-set targets; Today's hero and Exercise progress's "Next time") | F-042 (F-043 the exercise analytics query), the first features that read F-041's endpoints (I41-8) | today, exercise-progress |
| `shared/api` | `client.ts` (with `isNetworkError` and the `queryDefaults` every query client uses, F-032), `queryKeys.ts`, `outbox.ts` (`createOutbox`, no Vue) and `useOutbox.ts` (the app's one outbox in a Pinia store, and `enqueue`), `generated/` | F-006 `generated/`, F-008 `client.ts` and `queryKeys.ts`, F-015 `outbox.ts`, F-031 the durable outbox | all |
| `shared/lib` | `basePath.ts`, `units.ts`, `format.ts`, `uuidv7.ts`, `useForm.ts`, `useOnline.ts`, `useAnnouncer.ts` | each file by the first feature that needs it: F-002 `basePath.ts`, F-007 `format.ts` (F-042 adds `formatLocalShortDate` and `formatLocalLongDate` for local dates, F-046 `formatLocalMonth`), F-008 `useForm.ts`, F-011 `useAnnouncer.ts`, F-015 `uuidv7.ts`, F-019 `units.ts` (mass; F-027 adds `formatValue`, `formatMass` and `loadStep`, I19-3; F-045 moves `formatChange` there from Exercise progress), F-031 `useOnline.ts` | all |
| `shared/ui` | `tokens.css`, `tailwind.css`; one folder per kit component: `AppIcon` (with the sprite `icons.svg`, F-057), `AppButton`, `AppPanel`, `AppBadge`, `PageHeader`, `StatValue`, `StatGrid`, `DataTable`, `NumberStepper`, `SegmentedControl`, `ActionBar`, `VisuallyHidden`, `LineChart` (F-057), then the form, state and dialog components of 05's second table | F-005 (the rest with the feature 05 names) | all |
| `shared/i18n` | `index.ts` | F-007 | all |

Components are not used across pages unless they sit below `pages`. When a second page needs a page's component, it moves to `entities/<noun>/ui` if it shows one business noun, `features/<action>/ui` if it performs an action, `widgets` if it composes several, and `shared/ui` if it has no business meaning. The move is a refactor commit, and this table changes in the same pull request.

## Configuration

All configuration comes from environment variables with the prefix `WTRAIN_`. The installer writes them to `/etc/default/wtrain`, which the systemd unit loads with `EnvironmentFile=`. Docker passes them with `-e`. There is no configuration file and no settings table for operational values.

| Variable | Default | Meaning |
| --- | --- | --- |
| `WTRAIN_LISTEN` | `:8484` | TCP address to listen on. |
| `WTRAIN_BASE_PATH` | `/` | URL path prefix, must start and end with `/`. The installer sets a random 8-character path such as `/k3d9x2qv/`. |
| `WTRAIN_DATA_DIR` | `/var/lib/wtrain` (Linux), `%ProgramData%\wtrain` (Windows), `./data` when `WTRAIN_DEV=true` | Holds `wtrain.db` and `backups/`. Created with mode 0700. |
| `WTRAIN_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error`. |
| `WTRAIN_LOG_FORMAT` | `json` (`text` when `WTRAIN_DEV=true`) | slog handler. |
| `WTRAIN_TLS_CERT_FILE` | empty | PEM certificate; with the key file, serve HTTPS. |
| `WTRAIN_TLS_KEY_FILE` | empty | PEM private key. |
| `WTRAIN_COOKIE_SECURE` | `auto` | `auto` sets `Secure` when serving TLS or when `WTRAIN_TRUSTED_PROXIES` is set and the proxy reports `X-Forwarded-Proto: https`; `true` or `false` override. |
| `WTRAIN_TRUSTED_PROXIES` | empty | Comma-separated CIDRs whose `X-Forwarded-For` and `X-Forwarded-Proto` are trusted (Gin `SetTrustedProxies`). Empty trusts none. |
| `WTRAIN_DEV` | `false` | Development mode: text logs, `./data`, and the SPA served from `frontend/dist` on disk when it exists; never set in production. |

`internal/config.Load()` parses and validates all of them at start; an invalid value stops the binary with exit code 2 and a message naming the variable. Unknown `WTRAIN_*` variables are logged as a warning (typo detection).

## Authentication and security

Owner account. On start, if the `user` table is empty, the server creates the owner with username `owner` and a random 20-character password from `crypto/rand` (alphabet without look-alike characters), and prints both once to stderr inside a framed block, followed by the URL with the base path. `install.sh` instead runs `wtrain admin init`, which does the same and prints to the terminal, so the credentials never reach a log file in a systemd install. `must_change_password` is true until the owner changes it; the frontend forces the change on first login (F-009). `wtrain admin reset-password` prints a new random password and deletes all sessions.

Passwords. argon2id (`golang.org/x/crypto/argon2`), memory 64 MiB, 3 iterations, parallelism 2, 16-byte salt, 32-byte key, stored as a PHC string (ADR-0010). Verification is constant-time. New passwords are 12 to 128 characters; there are no composition rules.

Sessions and CSRF. 04-api.md, "Authentication and scopes". Session tokens and API tokens are 32 random bytes; only their SHA-256 is stored. Expired sessions are deleted at start and then hourly by one goroutine.

HTTP hardening. Security headers on every response: `Content-Security-Policy: default-src 'self'; script-src 'self' 'nonce-{nonce}'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; worker-src 'self'; manifest-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY`, `Permissions-Policy: camera=(), microphone=(), geolocation=()`, and `Strict-Transport-Security: max-age=31536000` when serving TLS. `{nonce}` is new for every response (`crypto/rand.Text`, 130 bits); it lets `index.html`'s inline theme script run, which sets the theme before first paint. Request bodies are limited to 1 MiB: a larger `Content-Length` is refused before authentication, and a body without one stops being read there; both answer `413 payload_too_large`. Uploads would be limited to 5 MiB; no endpoint takes one yet. Fonts are self-hosted; the app loads nothing from third-party hosts. Requests outside `{base}` get a bare `404` without a body, so scanners learn nothing.

Data at rest. The database is not encrypted; the data directory is 0700 and owned by the `wtrain` system user. Backups contain password hashes and are written 0600.

## Data access

Driver: the pure-Go `modernc.org/sqlite` (ADR-0003), opened with `sql.Open("sqlite", dsn)` and handed to GORM through `gorm.io/driver/sqlite`'s `sqlite.New(sqlite.Config{Conn: db})`. The DSN sets `_pragma=foreign_keys(1)`, `_pragma=journal_mode(WAL)`, `_pragma=busy_timeout(5000)`, `_pragma=synchronous(NORMAL)` and `_txlock=immediate`. One writer at a time is enough for one owner. `CGO_ENABLED=0` for every build.

Migrations and backup-before-migrate: 01-domain-model.md, "Migration and versioning policy". `wtrain run` applies pending migrations at start; `wtrain migrate` applies them and exits.

## Backup and restore

| What | How |
| --- | --- |
| Automatic, before migrating | `VACUUM INTO <data>/backups/wtrain-pre-v<N>-<ts>.db`, integrity-checked, last five kept. |
| Scheduled | The installer enables `wtrain-backup.timer` (daily at 03:17 local) which runs `wtrain backup --dir <data>/backups --keep 14`. Each run writes `wtrain-backup-<UTC yyyymmddThhmmss>.db`, integrity-checked, and removes the oldest such files beyond 14; other files in the directory are not touched. |
| On demand, from the UI | Settings → Data → "Download a backup (SQLite)" calls `GET /api/v1/backup` (admin scope). The server writes a verified copy to a temporary directory under `<data>/backups/` and removes it once sent. |
| On demand, from the shell | `wtrain backup --out ./file.db` |
| Restore | Stop the service, then `wtrain restore ./file.db`. It checks `PRAGMA integrity_check`, checks that the file's schema version is not newer than the binary (exit 4 otherwise), moves the current database to `<data>/backups/wtrain-before-restore-<ts>.db`, copies the file into place with mode 0600, and runs pending migrations. Start the service again. |

Restore is CLI-only on purpose: replacing the database under a running server is the riskiest operation in the product and needs no UI. It finds a running server through SQLite itself: every open WAL connection holds a shared lock on `wtrain.db` until it closes, so leaving WAL mode (`PRAGMA journal_mode=DELETE`) fails with `SQLITE_BUSY` while the server runs, and restore exits 1 with "the database is in use; stop the service first". When it succeeds it also folds the WAL into the file, so the file moved aside is the whole database (I50-3). `wtrain backup` copies without migrating, so it is safe beside a running server of the same release.

## Packaging and installation

Build. `make build` runs `npm run build` in `frontend/` (output `internal/web/dist/`), then `go build -trimpath -ldflags "-s -w -X github.com/spushjo/wtrain/internal/cli.Version=<v> -X …/cli.Commit=<sha>" -o bin/wtrain ./cmd/wtrain` with `CGO_ENABLED=0`. `cmd/wtrain/main.go` (which only calls `internal/cli`) imports `time/tzdata`, so IANA zones work on hosts without a zone database.

Release artifacts (08-git-and-ci.md, "Releases"): `wtrain_<version>_<os>_<arch>.tar.gz` for linux/amd64, linux/arm64, linux/armv7, darwin/amd64, darwin/arm64, and `.zip` for windows/amd64, plus `SHA256SUMS`; the Linux tarballs also hold the three units of `deploy/systemd/`, so the installer takes them from the verified archive of the same version, and the image `ghcr.io/spushjo/wtrain:<version>` for linux/amd64 and linux/arm64.

`install.sh` (Linux, run as root, `sh install.sh [--upgrade] [--version vX.Y.Z]`): detects the architecture; downloads `SHA256SUMS` and the tarball for the requested or latest version from GitHub Releases (base URL `https://github.com/spushjo/wtrain/releases/download/<tag>/` for `--version`, `https://github.com/spushjo/wtrain/releases/latest/download/` otherwise, overridable with the environment variable `WTRAIN_RELEASE_URL`, which only the installer test sets), taking the tarball's name from the `wtrain_*_linux_<arch>.tar.gz` line of `SHA256SUMS`; verifies with `sha256sum --check --ignore-missing` and aborts on mismatch, naming the checksum failure, before it changes anything; installs `/usr/local/bin/wtrain`; creates the `wtrain` system user and `/var/lib/wtrain` (0700); on first install writes `/etc/default/wtrain` with `WTRAIN_LISTEN=:<random free port 20000–60000>` and `WTRAIN_BASE_PATH=/<random 8 chars>/` (lowercase letters and digits); installs the systemd units from the tarball; runs `wtrain admin init` as the `wtrain` user; enables and starts `wtrain.service` and `wtrain-backup.timer`; waits up to 120 s for `wtrain healthcheck`; prints the generated credentials and the URL (the host name and 127.0.0.1). With `--upgrade` it replaces the binary and the units (keeping the env file) and restarts the service, and the new binary backs up before migrating. It refuses a first install where `/etc/default/wtrain` exists and `--upgrade` where it does not. The script is POSIX `sh`, passes `shellcheck --severity=style`, and has a test, `make install-test` (08-git-and-ci.md), that runs it against a local file server inside a container (F-051).

Docker. Multi-stage `Dockerfile`: stage 1 `node:26.15.0-alpine` runs `npm ci && npm run build` in `frontend/`; stage 2 `golang:1.27.5-alpine` builds with `CGO_ENABLED=0`; the final stage is `gcr.io/distroless/static-debian12:nonroot` with the binary only, `WTRAIN_DATA_DIR=/data`, `VOLUME /data`, `EXPOSE 8484`, and `HEALTHCHECK CMD ["/wtrain", "healthcheck"]`. It runs as the distroless `nonroot` user (65532) and is under 30 MB as downloaded, gzip-compressed (about 12 MB; the binary alone is about 29 MB unpacked, I52-2). `docker-compose.yml` runs `ghcr.io/spushjo/wtrain:latest` on port 8484 with `./data:/data` and `restart: unless-stopped`; a one-shot `busybox:1.37.0` service, `data-owner`, first gives `./data` to 65532, because Docker creates a missing bind-mount directory owned by root (I52-1). The first start prints the owner's credentials to the container log (`docker compose logs wtrain`). `make docker` builds the image and runs `deploy/docker-test.sh` (08-git-and-ci.md).

## Management CLI

| Command | Does |
| --- | --- |
| `wtrain` or `wtrain run` | Load config, open the database, back up and migrate if needed, create the owner if missing, serve until SIGINT/SIGTERM, then shut down gracefully within 10 seconds. |
| `wtrain migrate` | Back up and apply pending migrations, then exit. |
| `wtrain admin init` | Create the owner with generated credentials and print them; exit 1 if an owner exists. |
| `wtrain admin reset-password` | Generate a new password and print it in `admin init`'s framed block, set `password_changed_at_ms` to null so the owner changes it at the next login, and delete all of the owner's sessions; API tokens stay (I53-2). Exit 1 if there is no owner yet. |
| `wtrain admin url` | Print the URL other devices open, from `WTRAIN_LISTEN` and `WTRAIN_BASE_PATH`: a wildcard listener (`:8484`, `0.0.0.0`, `::`) is named by the host name, as `install.sh` does; `https` with TLS. Reads only the configuration (I53-1). |
| `wtrain token create --name N --scopes read,write [--expires 2027-01-01]` | Create an API token and print it once. |
| `wtrain backup (--out FILE \| --dir DIR --keep N)` | Write a `VACUUM INTO` backup. |
| `wtrain restore FILE` | Restore as described above; refuses while the server holds the database lock. |
| `wtrain healthcheck` | `GET {base}healthz` on the configured listener; exit 0 on 200, 1 otherwise. |
| `wtrain version` | Print version, commit and schema version. |

Commands other than `run` read the same environment as the server, so on a systemd install run them as the service does: `sudo sh -c 'set -a; . /etc/default/wtrain; exec runuser -u wtrain -- wtrain admin reset-password'`; with Docker, `docker compose exec wtrain /wtrain admin reset-password`. Both work while the server runs; its sessions end at their next request (I53-3).

Exit codes: 0 ok, 1 command failed, 2 invalid configuration or usage, 3 backup before migration failed, 4 database schema newer than the binary.

## Observability

Logs. `log/slog` to stdout, JSON by default. One access log line per request: `msg="http"`, `method`, `route` (the registry path template, never the raw path with IDs), `status`, `duration_ms`, `bytes`, `request_id`, `principal` (`session`, `token:<prefix>` or `anonymous`). `route` is empty when no registry route matched (the SPA, files, unknown paths). The request id is a new UUIDv7 in the `X-Request-ID` response header; a client's own `X-Request-ID` is ignored. Bodies, cookies, tokens, passwords and uploaded file contents are never logged. Startup logs version, commit, schema version, listen address and base path. Migrations and backups log their file names and durations. Panics are recovered, logged as `msg="panic"` with `panic`, `stack`, `request_id` and `route`, and answered with `500 internal`.

Health. `GET {base}healthz` returns `Health` after reading the schema version through a new read-only connection to `wtrain.db` within 1 second, and `503 unavailable` otherwise; it is what Docker, systemd watchdog scripts and uptime monitors use. The probe does not use the pool: a pooled connection answers from its page cache and a `SELECT 1` reads no file, so neither notices a database file that has become unreadable (F-003).

Not included, deliberately: metrics endpoints, tracing, remote error reporting. With one owner and one process the log is enough; a Prometheus endpoint can be added later without changing anything else.
