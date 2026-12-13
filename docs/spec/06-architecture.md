# 06 Architecture

Summary: how WTrain is built and run: the repository layout, the path of a request through the layers and the rules that keep each layer honest, configuration from environment variables, authentication and security, backup and restore, packaging and installation as one binary, the management CLI, and observability.
Read this when: you create a package or file and need to know where it belongs, add configuration, touch auth, the database layer, the binary's startup, packaging, or logging.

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
    SV --> I[internal/importer, pure]
    SV --> D[internal/database: GORM + modernc SQLite]
    E[embed.FS: dist, translation, openapi.json]
  end
  D --> F[(wtrain.db)]
```

## Repository layout

```text
.
├── main.go                      entry point and CLI (cobra-free: flag + subcommand switch)
├── go.mod / go.sum              module github.com/spushjo/wtrain, go 1.27, toolchain go1.27.5
├── Makefile                     canonical task runner; mirrors CI (08-git-and-ci.md)
├── Dockerfile, .dockerignore    multi-stage image (see "Packaging")
├── install.sh                   Linux installer with sha256 verification
├── deploy/systemd/              wtrain.service, wtrain-backup.service, wtrain-backup.timer
├── .golangci.yml                golangci-lint v2 config (gofumpt, goimports, depguard layering rules)
├── .nvmrc                       26
├── internal/
│   ├── config/                  env parsing into a Config struct, defaults, validation
│   ├── database/                Open, migration runner, backup-before-migrate, VACUUM INTO, dbtest/
│   │   ├── migrations/          0001_init.go, 0002_…: forward-only SQL (01-domain-model.md)
│   │   ├── model/               GORM structs, one file per table
│   │   └── dbtest/              InitDB(t): copies a once-migrated template DB into t.TempDir()
│   ├── textkey/                 Normalize (NFKC + case fold + whitespace), leaf package
│   ├── uuidv7/                  New(), Valid(); wraps github.com/google/uuid
│   ├── analytics/               pure metric functions M-01..M-10, NS-1, NS-2 (03-analytics.md)
│   ├── importer/                pure xlsx/CSV parsing and mapping into a Plan (02-import-export.md)
│   ├── i18n/                    loads translation/*.json for Go; translation/ is shared with the frontend
│   │   └── translation/en-US.json
│   ├── service/                 business logic and transactions, one package per area:
│   │   ├── authsvc/  tokensvc/  profilesvc/  exercisesvc/  workoutsvc/
│   │   ├── importsvc/  analyticssvc/  exportsvc/  backupsvc/
│   └── web/
│       ├── server.go            builds the Gin engine from the registry, TLS, graceful shutdown
│       ├── routes.go            THE route registry (04-api.md)
│       ├── routes_contract_test.go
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
├── testdata/
│   ├── import/                  training_data.xlsx and fuzz seeds
│   └── migrations/              v<N>.db fixture per released schema version
├── frontend/                    Vue app (frontend/CLAUDE.md)
│   ├── src/{api,components,composables,generated,lib,pages,router,stores,styles,i18n,sw}
│   ├── e2e/                     Playwright specs, run against the built binary
│   └── tools/check-styles.mjs   BEM and token enforcement (ADR-0006)
└── docs/                        spec, ADRs, mockups, agent prompt
```

## Pinned versions

Every version below was the current stable release on 2026-12-13 and is pinned exactly (no `^` or `~` in `package.json`, exact versions in `go.mod`, a fixed `@vX` in tool installs). Upgrades are their own `chore(deps)` pull requests with a green `make verify`.

| Area | Pins |
| --- | --- |
| Runtimes | Go 1.27.5 (`toolchain go1.27.5`), Node 26.15.0 (`.nvmrc` holds `26`; CI uses `26.15.0`), Python 3.12 or later for `tools/` (standard library only; CI uses the `ubuntu-24.04` system Python) |
| Go modules | `github.com/gin-gonic/gin` v1.12.0, `gorm.io/gorm` v1.31.2, `gorm.io/driver/sqlite` v1.6.0, `modernc.org/sqlite` v1.64.0, `github.com/xuri/excelize/v2` v2.11.1 (read with `Options{RawCellValue: true}`), `github.com/google/uuid` v1.6.0, `golang.org/x/crypto` v0.61.0 |
| Go tools | golangci-lint v2.16.0, gofumpt v0.12.0, govulncheck v1.11.0, gremlins v0.8.0, actionlint v1.7.12; shellcheck from the `ubuntu-24.04` runner image |
| Frontend runtime | vue 3.5.47, vue-router 5.7.1, @tanstack/vue-query 5.108.7, pinia 4.1.0, zod 4.6.7, vue-i18n 11.4.29, reka-ui 2.12.0, idb 8.0.4, workbox-window 7.4.1, @fontsource/barlow-condensed 5.3.1, @fontsource/atkinson-hyperlegible-next 5.3.1 |
| Frontend build | vite 8.4.2, @vitejs/plugin-vue 6.1.1, tailwindcss 4.3.5, @tailwindcss/vite 4.3.5, vite-plugin-pwa 2.0.0, typescript 6.0.3, vue-tsc 3.4.1 (ADR-0014) |
| Frontend tests | vitest 5.1.2, @vitest/browser-playwright 5.1.2, @testing-library/vue 8.1.0, @testing-library/user-event 14.6.15, @testing-library/jest-dom 8.0.0, jsdom 31.3.0, msw 3.0.10, @playwright/test 1.66.0, @axe-core/playwright 4.14.1, storybook 11.0.5 with @storybook/vue3-vite, @storybook/addon-vitest, @storybook/addon-a11y and @storybook/addon-docs 11.0.5 |
| Frontend lint and hooks | eslint 10.17.0, eslint-plugin-vue 10.13.0, vue-eslint-parser 10.5.1, typescript-eslint 8.75.0, eslint-plugin-vuejs-accessibility 2.6.3, eslint-config-prettier 10.2.0, prettier 3.10.2, stylelint 18.2.0, stylelint-config-standard 41.1.0, stylelint-declaration-strict-value 1.13.0, husky 9.1.7, lint-staged 17.7.0, @commitlint/cli and @commitlint/config-conventional 21.3.0 |
| Release and docs tooling | git-cliff 2.14.2 (npm package, run with `npx git-cliff@2.14.2`), @mermaid-js/mermaid-cli 12.2.0 (spec check only) |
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
  G->>MW: RequestID → Recover → AccessLog → SecurityHeaders → BodyLimit(1 MiB) → Authenticate → CSRF → RequireScope(write)
  MW->>C: ctx with Principal{UserID, Scopes, Via}
  C->>C: bind JSON into apitypes.SetPut, Validate()
  C->>S: workoutsvc.PutSet(ctx, principal.UserID, id, input)
  S->>DB: BEGIN, load workout_exercise scoped by user, check I-02 and I-06 to I-10, upsert, COMMIT
  S-->>C: model.SetEntry, created bool
  C-->>B: 201 or 200 apitypes.SetEntry
```

Errors travel as typed Go errors (`apierr.NotFound`, `apierr.Validation{Fields}`, `apierr.Conflict{Code}`) from services to controllers; one function `apierr.Write(c, err)` maps them to the envelope (04-api.md). Any other error is logged with the request id and answered as `500 internal`.

Serving the SPA under the base path. Vite builds with `base: './'`, so every asset URL in `index.html` is relative. `internal/web/spa.go` serves `dist/` under `{base}` with `Cache-Control: public, max-age=31536000, immutable` for `assets/*` and `no-cache` for everything else. Any `GET` under `{base}` that is not a file, not under `{base}api/` and not `{base}healthz` returns `index.html` (history-mode fallback). Before sending `index.html` the server replaces the literal `<base href="/">` with `<base href="{base}">` and sets the CSP nonce. The frontend never hard-codes the base: `src/lib/basePath.ts` exports `basePath = new URL(document.baseURI).pathname`, the router uses `createWebHistory(basePath)`, the API client prefixes `basePath + 'api/v1'`, and the service worker is registered with `scope: basePath`. Vite's dev server serves at `/` with `<base href="/">` unchanged and proxies `/api` and `/healthz` to `http://127.0.0.1:8484`.

## Layering rules

These rules are enforced where a tool can enforce them (golangci-lint `depguard`) and by review (REVIEW.md) where it cannot.

1. Controllers bind, validate, call one service method and shape the response. No GORM, no SQL, no business rules in `internal/web/controller`. (depguard: controller may not import `gorm.io/gorm` or `internal/database`.)
2. Services own transactions and every invariant of 01-domain-model.md. Every service method takes `userID` as an explicit parameter and every query filters by it (I-01).
3. `internal/analytics` and `internal/importer` are pure: no database, no `net/http`, no `time.Now()` (as-of and clock values are parameters). depguard forbids `internal/database`, `gorm.io/*` and `net/http` there.
4. `internal/textkey`, `internal/uuidv7` and `internal/config` are leaves and import nothing from `internal/`.
5. Generated files (`frontend/src/generated/*`, `internal/web/openapi/openapi.json`, `internal/web/dist/*`) are never edited by hand.
6. A schema change ships with its migration, its upgrade test and regenerated API types in the same commit.
7. Only `internal/database` opens the database or runs raw SQL; services use GORM through the `*gorm.DB` they are given. Raw SQL inside services is allowed only through `database.Raw` helpers that are covered by a test on SQLite (and, from M6, PostgreSQL).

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

HTTP hardening. Security headers on every response: `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; worker-src 'self'; manifest-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Permissions-Policy: camera=(), microphone=(), geolocation=()`, and `Strict-Transport-Security: max-age=31536000` when serving TLS. Request bodies are limited to 1 MiB, uploads to 5 MiB. Fonts are self-hosted; the app loads nothing from third-party hosts. Requests outside `{base}` get a bare `404` without a body, so scanners learn nothing.

Data at rest. The database is not encrypted; the data directory is 0700 and owned by the `wtrain` system user. Backups contain password hashes and are written 0600.

## Data access

Driver: the pure-Go `modernc.org/sqlite` (ADR-0003), opened with `sql.Open("sqlite", dsn)` and handed to GORM through `gorm.io/driver/sqlite`'s `sqlite.New(sqlite.Config{Conn: db})`. The DSN sets `_pragma=foreign_keys(1)`, `_pragma=journal_mode(WAL)`, `_pragma=busy_timeout(5000)`, `_pragma=synchronous(NORMAL)` and `_txlock=immediate`. One writer at a time is enough for one owner. `CGO_ENABLED=0` for every build.

Migrations and backup-before-migrate: 01-domain-model.md, "Migration and versioning policy". `wtrain run` applies pending migrations at start; `wtrain migrate` applies them and exits.

## Backup and restore

| What | How |
| --- | --- |
| Automatic, before migrating | `VACUUM INTO <data>/backups/wtrain-pre-v<N>-<ts>.db`, integrity-checked, last five kept. |
| Scheduled | The installer enables `wtrain-backup.timer` (daily at 03:17 local) which runs `wtrain backup --dir <data>/backups --keep 14`. |
| On demand, from the UI | Settings → Data → "Download backup" calls `GET /api/v1/backup` (admin scope). |
| On demand, from the shell | `wtrain backup --out ./file.db` |
| Restore | Stop the service, then `wtrain restore ./file.db`. It checks `PRAGMA integrity_check`, checks that the file's schema version is not newer than the binary (exit 4 otherwise), moves the current database to `<data>/backups/wtrain-before-restore-<ts>.db`, copies the file into place with mode 0600, and runs pending migrations. Start the service again. |

Restore is CLI-only on purpose: replacing the database under a running server is the riskiest operation in the product and needs no UI.

## Packaging and installation

Build. `make build` runs `npm run build` in `frontend/` (output `internal/web/dist/`), then `go build -trimpath -ldflags "-s -w -X main.version=<v> -X main.commit=<sha>" -o bin/wtrain .` with `CGO_ENABLED=0`. `main.go` imports `time/tzdata`, so IANA zones work on hosts without a zone database.

Release artifacts (08-git-and-ci.md, "Releases"): `wtrain_<version>_<os>_<arch>.tar.gz` for linux/amd64, linux/arm64, linux/armv7, darwin/amd64, darwin/arm64, and `.zip` for windows/amd64, plus `SHA256SUMS`, and the image `ghcr.io/spushjo/wtrain:<version>` for linux/amd64 and linux/arm64.

`install.sh` (Linux, run as root): detects the architecture; downloads the tarball and `SHA256SUMS` for the requested or latest version from GitHub Releases (base URL `https://github.com/spushjo/wtrain/releases/download/<tag>/`, overridable with the environment variable `WTRAIN_RELEASE_URL`, which only the installer test sets); verifies with `sha256sum --check --ignore-missing` and aborts on mismatch; installs `/usr/local/bin/wtrain`; creates the `wtrain` system user and `/var/lib/wtrain` (0700); on first install writes `/etc/default/wtrain` with `WTRAIN_LISTEN=:<random free port 20000–60000>` and `WTRAIN_BASE_PATH=/<random 8 chars>/`; installs and enables the systemd units; runs `wtrain admin init` as the `wtrain` user; prints the URL and the generated credentials. With `--upgrade` it replaces the binary (keeping the env file) and restarts the service, and the new binary backs up before migrating. The script is POSIX `sh`, passes `shellcheck --severity=style`, and has a test, `make install-test` (08-git-and-ci.md), that runs it against a local file server inside a container (F-051).

Docker. Multi-stage `Dockerfile`: stage 1 `node:26.15.0-alpine` runs `npm ci && npm run build` in `frontend/`; stage 2 `golang:1.27.5-alpine` builds with `CGO_ENABLED=0`; the final stage is `gcr.io/distroless/static-debian12:nonroot` with the binary only, `WTRAIN_DATA_DIR=/data`, `VOLUME /data`, `EXPOSE 8484`, and `HEALTHCHECK CMD ["/wtrain", "healthcheck"]`. A `docker-compose.yml` example mounts `./data:/data`.

## Management CLI

| Command | Does |
| --- | --- |
| `wtrain` or `wtrain run` | Load config, open the database, back up and migrate if needed, create the owner if missing, serve until SIGINT/SIGTERM, then shut down gracefully within 10 seconds. |
| `wtrain migrate` | Back up and apply pending migrations, then exit. |
| `wtrain admin init` | Create the owner with generated credentials and print them; exit 1 if an owner exists. |
| `wtrain admin reset-password` | Generate and print a new password, delete all sessions. |
| `wtrain admin url` | Print the URL from `WTRAIN_LISTEN` and `WTRAIN_BASE_PATH`. |
| `wtrain token create --name N --scopes read,write [--expires 2027-01-01]` | Create an API token and print it once. |
| `wtrain backup (--out FILE \| --dir DIR --keep N)` | Write a `VACUUM INTO` backup. |
| `wtrain restore FILE` | Restore as described above; refuses while the server holds the database lock. |
| `wtrain healthcheck` | `GET {base}healthz` on the configured listener; exit 0 on 200, 1 otherwise. |
| `wtrain version` | Print version, commit and schema version. |

Exit codes: 0 ok, 1 command failed, 2 invalid configuration or usage, 3 backup before migration failed, 4 database schema newer than the binary.

## Observability

Logs. `log/slog` to stdout, JSON by default. One access log line per request: `msg="http"`, `method`, `route` (the registry path template, never the raw path with IDs), `status`, `duration_ms`, `bytes`, `request_id`, `principal` (`session`, `token:<prefix>` or `anonymous`). Bodies, cookies, tokens, passwords and uploaded file contents are never logged. Startup logs version, commit, schema version, listen address and base path. Migrations and backups log their file names and durations. Panics are recovered, logged with a stack trace and the request id, and answered with `500 internal`.

Health. `GET {base}healthz` returns `Health` after a `SELECT 1` within 1 second; it is what Docker, systemd watchdog scripts and uptime monitors use.

Not included, deliberately: metrics endpoints, tracing, remote error reporting. With one owner and one process the log is enough; a Prometheus endpoint can be added later without changing anything else.
