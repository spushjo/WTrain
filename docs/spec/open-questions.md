# Open questions

Summary: questions only the owner can answer, ranked by how much a wrong guess would cost, each with the default adopted in `assumptions.md` and what changes under each answer. The last section holds non-blocking leftovers from the spec review.
Read this when: you are about to make a decision that looks like product scope or data meaning, or the owner has answered one of these and you need to know what to change.

An implementing agent never answers these itself. If a feature cannot be finished without an answer, it records a blocker as described in `.claude/skills/feature/SKILL.md` and moves to the next eligible feature.

## The batch for the owner

These three were prepared as one batch, in this order, for the owner to answer. Until they answer, the defaults hold.

| Rank | Question | Default (assumption) | If the answer differs | Cost of a wrong guess |
| --- | --- | --- | --- | --- |
| 1 | Must logging work with no connection at the gym? | Yes: outbox plus installable PWA (A-04, ADR-0007). | If no, drop F-031 and F-032 (about two sessions of work saved). | Medium: building it unnecessarily costs two sessions; not building it when needed loses sets mid-workout, which destroys trust. |
| 2 | Who uses the platform: only you, a household, or a coach with athletes? | Only the owner (A-03). | Household: add user management (one milestone). Coach: add a sharing model and athlete switcher (larger). Both are additive because of invariant I-01. | Medium. |
| 3 | For one-sided exercises such as pistol squats, should progress follow the weaker side, or both sides added together? | The weaker side (A-02). | Change M-01 for unilateral exercises in the spec, `reference.py` and `internal/analytics`; stored sets do not change. | Low. |

## Further questions, ranked by cost

| Rank | Question | Default | If the answer differs | Cost |
| --- | --- | --- | --- | --- |
| 4 | Is "train the least-recently-trained exercise next" the intended program, or is there a fixed order or a weekly schedule? | Least recently trained (A-07). | Replace `analytics.PickNextExercise`; the dashboard card copy changes. | Low. |
| 5 | Is "+1 rep (+5 s) on the session total" an acceptable progression rule? | Yes (A-10). | Replace `analytics.NextTarget`; golden expectations regenerate from the reference script. | Low. |
| 6 | Metric or imperial for display? | Metric (A-05). | Profile setting. | None. |
| 7 | Will the owner terminate TLS in a reverse proxy, or should WTrain serve TLS itself? | Both supported via `WTRAIN_TLS_CERT_FILE` / `WTRAIN_TLS_KEY_FILE` (06-architecture.md). | Nothing. | None. |
| 8 | Is a weekly workout target (for example 3 per week) wanted for consistency, or only the comparison with the previous four weeks? | Comparison only; no target setting (no speculative knobs). | Add one profile field and a line on the consistency card. | Low. |
| 9 | Must WTrain run against a PostgreSQL server (for example a managed database you already operate), or is one SQLite file on the host enough? | One SQLite file (ADR-0003, ADR-0016). Milestone M6 (F-060, F-061) stays unscheduled until the answer is yes. | Build M6: a PostgreSQL dialect behind the same GORM services, migrations in both dialects, and a copy command. | None now; about three sessions if wanted later. |
| 10 | F-004 could not open its pull requests from the agent's machine (no `gh`; the API call with the stored credential was refused), so `ci.yml` has never run. Will the owner open them? | The owner opens `chore/deps-vulncheck` → `main` and `feat/F-004-ci-hooks-release` → `chore/deps-vulncheck` from the compare links in the session note. When `verify` is green, a one-line commit sets F-004's `passes`. | If CI is red, the next session fixes it on the F-004 branch; the Linux-only tests of F-001 and F-003 run there for the first time. | F-004 and every feature that depends on it (F-051, F-052) wait. |
| 11 | F-055 needs two steps only the owner can take: the manual accessibility checks of 05-ux-and-design.md ("Manual release checks": VoiceOver on iOS Safari, NVDA with Firefox, keyboard only, 200 % zoom and 320 px), and the signed `v1.0.0` tag on `main` with its release run. The agent's machine has no iOS device and no NVDA, and the tag can only follow the merge. Will the owner run them? | `feat/F-055-release-1-0-readiness` lands the fixture and the nightly results with `passes` false. The owner runs the checks on the merged `main`, records them in that pull request, tags `v1.0.0` with `git tag -s`, and runs `install.sh` against the release; then a one-line commit sets F-055's `passes`. | If a check fails, the next session fixes it as a `fix(ui)` pull request before the tag. | 1.0 waits; nothing else depends on F-055. |

## Non-blocking leftovers from the spec review

Leftovers from the fresh-context reviewer runs are listed here with the round they came from. None of them blocks a feature; each names the default an implementing agent should follow. The rounds reviewed an earlier version of the spec that also planned a spreadsheet import; that feature was dropped (assumption A-01), and the leftovers and notes that only concerned it were removed with it.

<!-- reviewer leftovers are appended below this line -->

### Round 1 (features F-017, F-042)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| R1-2 | F-017 | Which `completed_at` a correction of an already logged set sends. | Resend the original `completed_at`, so rest times stay stable and an unchanged correction is a true 200 no-op. |
| R1-3 | F-017 | Shape and file of the 5 000-workout fixture for `TestPutSetLatency`. | Reuse F-040's synthetic generator (3 exercises, one workout exercise each, 5 sets per workout exercise); the benchmarks live in `internal/web/controller/sets_latency_test.go`. |
| R1-4 | F-017 | The stepper's `aria-valuetext` key and its upper bound. | Key `log.stepper_valuetext`, plural `1 rep \| {n} reps`; End jumps to 1000, the mockup's `aria-valuemax`. |
| R1-5 | F-017 | Which set is current after an earlier one is corrected. | The first unlogged set; the remaining targets stay as prefilled. |
| R1-7 | F-042 | Copy without a listed key: the "next" badge, "today/day/days", "Done/To do", the weekly table headers, "Week of {date}", the consistency detail line and bar titles. | Name them `today.<element>` as 05-ux-and-design.md does for the screen, pluralise with vue-i18n's `\|` form, and add them in the commit that uses them. |
| R1-8 | F-042 | Which fields a `weekly` entry carries. | The generated `Dashboard` type from F-041 (`week`, `monday`, `workouts`, `complete`); "Week of Dec 7" formats `monday`. |
| R1-9 | F-042 | Order of since-list rows with equal `days`. | NS-1's tie-break order, as 04-api.md's `Dashboard` row states. |

Round 1's other findings were fixed in the spec: the migration order (09-implementation-plan.md, "The walking skeleton"), the field error codes (04-api.md), `last_value` and the insight shapes (04, 03, 05), the in-memory outbox in F-015 (ADR-0007), 12 weekly bars in `reference.json`, and the `UTC` default for `user.time_zone`.

### Round 2 (features F-017, F-042, F-031)

Round 2 found blocking gaps, now fixed: the outbox's failure rule (ADR-0007 now fails only the rejected entry and pauses on 401 or `csrf_failed`); the offline reload, which moved to F-032 together with the router guard's `localStorage` fallback (05-ux-and-design.md); and the missing `Dashboard` oracle (`analytics.dashboard` in `reference.json`). Its insight placeholders now use the `InsightParams` names. The remaining items take these defaults.

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| R2-9 | F-017 | `side` before F-027 adds the side control. | `each` for unilateral exercises, `none` for bilateral. |
| R2-10 | F-017 | Which number `log.log_set` pluralises on. | The rep value, not the set number. |
| R2-11 | F-017 | The RIR control. | The `segmented` block with "Skip" (`log.rir_skip`) selected by default and after each set; other options are the numbers. |
| R2-12 | F-017 | Field-error keys. | F-017 adds the `api.field.*` keys it first renders. |
| R2-13 | F-017 | A `PUT` that moves a set to another workout exercise. | Allowed only within the owner's data (I-02); otherwise 404. |
| R2-14 | F-031 | IndexedDB in Node tests. | Add `fake-indexeddb` at an exact version and list it in 06, "Pinned versions", in the same pull request. |
| R2-15 | F-031 | What the banner's `{n}` counts. | Pending set writes only. |
| R2-16 | F-031 | Where the banner's "Review" leads. | The `log` route of the first failed entry's workout. |
| R2-17 | F-031 | "Retry". | Key `log.retry`; resends the same entry unchanged. |
| R2-18 | F-042 | `insight-list` modifiers. | `--pr` for `new_pr`, `--trend-down` for a falling consistency card, none otherwise. |
| R2-19 | F-042 | The eyebrow date. | `Dashboard.as_of` through `formatLongDate` in the profile time zone. |
| R2-20 | F-042 | A since-list row whose `last_value` is null. | "Last: {date}" with a new key `today.since_last_date`. |
| R2-21 | F-042 | F-015's Today hero. | F-042 switches it to `Dashboard.next_session` and keeps F-015's "shows Resume" test green. |
| R2-22 | F-042 | Insight icons. | Inline SVG copied from `docs/mockups/dashboard.html`, `aria-hidden`. Replaced by the icon sprite (05, "Icons") in F-057. |

### Round 3 (features F-031, F-032, F-041, F-042)

Round 3 confirmed the round 2 fixes and found blocking gaps, now fixed. The endpoint tables now have a Feature column, and `TestRouteRegistryContract` requires only rows of passing features (04-api.md, ADR-0015). The latency tests are split between F-040, F-041 and F-044. The service worker now caches the active workout and the dashboard (ADR-0007, A-04).

Fixing the second gap added a `speccheck` rule: a feature that uses an endpoint must be the feature that creates it, or depend on it. That rule found more forward references, also fixed, among them F-010's scope example and F-011's missing dependency on F-009. A fifth, F-006's authenticated OpenAPI read before F-008, was fixed by moving the 401 case to F-008.

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| R3-7 | F-031 | A "reactive status" in `src/shared/api/outbox.ts`, which may not import Vue. | `createOutbox({dbName, fetch})` plus a default instance with `subscribe()` and `getStatus()`; a Pinia store wraps it. |
| R3-8 | F-031 | Failure styling. | Add `connection-banner--failed`, `set-list__item--failed` (negative token) and `set-list__action` to 05's block table in the same pull request. |
| R3-9 | F-031 | Copy for the re-login banner of ADR-0007. | Key `sync.reauth`: "Signed out — log in again to sync {n} sets. Nothing is lost.", linking to `login?next=`. |
| R3-10 | F-031 | When "Syncing" shows. | Only while replaying after an offline period or a network error, never after an ordinary online write. |
| R3-11 | F-031 | Tests for the lost-response criterion and the 401 pause. | `log-offline.spec.ts` uses `route.fetch()` then `route.abort()` on the first attempt and asserts one set; `outbox.test.ts` gets a case for the 401 pause. |
| R3-12 | F-031 | A correction queued while the first `PUT` of the same id is pending. | Keep both entries in order; no coalescing. |
| R3-13 | F-032 | Manifest theme colour without a raw colour outside `tokens.css`. | `vite.config.ts` reads the light `--wt-accent` from `tokens.css` at build time. |
| R3-14 | F-032 | App icons. | One SVG source (accent square, "W" in Roboto since F-057) and committed 192 and 512 px PNGs. |
| R3-15 | F-032 | Workbox packages. | Pin `workbox-precaching`, `workbox-routing`, `workbox-strategies`, `workbox-core` and `workbox-window` at one exact version and list them in 06, "Pinned versions". |
| R3-16 | F-032 | Where `routes.test.ts` runs. | Route matching is a pure function in `src/app/sw/routes.ts`; `app/sw` is in the Vitest `unit` project (07-testing-strategy.md). |
| R3-17 | F-032 | Cache keys. | The service worker matches by path pattern; the client omits `as_of` on cached reads; the navigation fallback excludes `api/` and `healthz`. |
| R3-18 | F-032 | Copy for the login screen's offline message. | `login.offline`: "You're offline. Connect to the internet to log in." |
| R3-19 | F-032 | Registration and updates. | `injectRegister: null`; register from `main.ts` through `workbox-window` with `scope: basePath`; send skip-waiting only with no active workout and off the `log` route. |
| R3-20 | F-041 | `is_pr` on an exercise's first session. | False: the baseline is never celebrated (M-02), so 8 of Pull-up's 13 points are PRs in the fixture, as the mockup draws. |
| R3-21 | F-041 | Inner shapes of `ExerciseAnalytics`. | Mirror `reference.json` keys: `prs {events, current}`, `gaps {events, event_count, aggregate}`, `weekly` of 12 `{week, monday, reps, sets, load_volume_g}`, `days_since` integer or null, `plateau.since_local_date` the last PR date on a plateau, `next_target` null without sessions. |
| R3-22 | F-041 | Malformed `as_of`. | 400 `bad_request` with `fields: []`, as the criterion says. |
| R3-23 | F-041 | Building the test data and comparing. | Seed the fixture with `servicetest.SeedHistory`; map ids to keys through `analytics.exercises[*].name`; replace ids in `link.params.id` too; compare decoded JSON. |
| R3-24 | F-041 | Is the new-PR window "≤ 14" or "< 14" days? | ≤ 14, as `reference.py` computes. |
| R3-25 | F-042 | Zero-workout weeks in the bar chart. | 12 bar elements, zero height for empty weeks, each with a `<title>`; 05 wins over the mockup. |
| R3-26 | F-042 | The `AllComplete` story. | A fixture whose 12 weeks are all complete, to show the no-outline branch. |
| R3-28 | F-042 | Keys that arrive only as API values (`insight.*`, `ns.reason.*`) and the dead-key test. | Reference them in typed literal maps keyed by the generated enums. |
| R3-29 | F-042 | Copy of `insight.new_pr.detail`. | `"{items}"`, with `items` built from `insight.new_pr.item` joined with ", ". |
| R3-30 | F-042 | Calendar dates (`YYYY-MM-DD`) formatted "in the profile time zone" would shift west of UTC. | Add `formatLocalDate(ymd)` to `format.ts`, which formats a calendar date without a zone conversion. |
| R3-31 | F-042 | The reference fixture's ids (`"bar-dip"`) and generated Zod schemas. | Response ids are plain strings in the generated schemas; the UUID format is checked on request shapes only. |
| R3-32 | F-042 | Small markup and copy points. | "Show as table" is a `<button class="panel__link">`; `today.target_unit` uses `{sets}`; `today.days_since_meta` is pluralised; F-042 updates F-009's `first-run.spec.ts` checklist assertions. |

### Round 4 (features F-001, F-008, F-032)

Round 4 confirmed the round 3 fixes and found blocking gaps. Those in the spec are fixed: F-008's token test moved to F-010, and F-019 no longer asserts on History, which F-046 builds. One is operational: `main` holds only the initial commit, so the specification branch must be merged into `main` before session one (.claude/skills/feature/SKILL.md, "Notes for whoever starts the sessions").

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| R4-1 | F-001 | `.github/pull_request_template.md` is needed from the first pull request. | F-001 commits it with the text of 08-git-and-ci.md, "Pull requests". |
| R4-2 | F-001 | `make verify` before the frontend exists. | F-001's `verify` is `reference-check spec-check lint-go format-check test-go build`, `deps` is `go mod download`, and `build` is `dist-stub` plus `go build`; F-002 and F-004 extend them. |
| R4-3 | F-001 | `dist-stub` and the embedded `index.html`. | `dist-stub` also writes a placeholder `index.html` with `<base href="/">` when none exists; embed with `//go:embed all:dist`; SPA tests use `fstest.MapFS`. |
| R4-4 | F-001 | Local tools older than the pinned versions. | `toolchain go1.27.5` in `go.mod`; the Makefile runs golangci-lint and gofumpt through `go run` at their pinned versions. |
| R4-5 | F-001 | Migration test without real migrations. | `Migrate(db, []Migration)` takes the list; the test registers two test migrations and asserts version 2; an empty list means version 0. |
| R4-6 | F-001 | The CSP nonce mentioned in 06. | F-001 only substitutes `<base href>`; F-054 adds the nonce. |
| R4-7 | F-001 | `wtrain version` output. | `wtrain <version> (commit <commit>, schema <n>)`, a leading `v` stripped, commit `unknown` when unset. |
| R4-8 | F-001 | 404s. | Outside `{base}`: bare 404; under `{base}api/`: the `not_found` envelope; other GETs under `{base}`: `index.html`. |
| R4-9 | F-001 | `WTRAIN_LISTEN=127.0.0.1:0` in tests. | `net.Listen` first and log the bound address. |
| R4-10 | F-008 | `wtrain admin init` belongs to F-053. | F-008 implements owner creation in `authsvc` and the `admin init` command it needs; F-053 adds the remaining admin commands and their tests. |
| R4-11 | F-008 | The first migration and test helpers. | Migration `0001_init.go` creates `user` and `auth_session`; F-008 creates `dbtest.InitDB` and `dbtest.CreateUser`. |
| R4-12 | F-008 | CSRF on public routes. | CSRF applies only to requests authenticated by a valid session; `login` is exempt. |
| R4-13 | F-008 | Sliding expiry. | When `last_seen_at` is updated (at most once a minute), `expires_at` moves to now + 30 days and the cookie is re-issued. |
| R4-14 | F-008 | Throttle details. | Failures per username and per client IP in a sliding 15-minute window, checked before the password, cleared by a successful login; `Retry-After` in whole seconds. |
| R4-15 | F-008 | Test package for `auth_test.go` and `scope_test.go`. | External test package `middleware_test` for both, distinct top-level test names per file. |
| R4-16 | F-008 | Login screen block and browser proof. | Block `login` (`__panel`, `__brand`) added to 05 under F-008; keys `login.show_password`, `login.hide_password`; `frontend/e2e/login.spec.ts` covers redirect, wrong credentials and return to `next` (in-app paths only). |
| R4-17 | F-008 | Frontend plumbing. | F-008 creates `src/shared/api/client.ts` (CSRF header from `Me`), the TanStack Query setup and the router guard. |
| R4-26 | F-032 | The exercise definition on an offline Log screen. | If `LogPage` reads `GET /api/v1/exercises/{id}`, add it to ADR-0007's cached list in F-032's pull request. |
| R4-27 | F-032 | TanStack Query pauses offline queries by default. | `networkMode: 'offlineFirst'`; a network error renders `common.offline_uncached`. |
| R4-28 | F-032 | MIME type of the manifest. | The SPA handler serves `.webmanifest` as `application/manifest+json`. |
| R4-29 | tooling | `speccheck` matches endpoints only, so a criterion can still name a screen its dependencies lack. | Reviewers check screen names against 05's route table and its feature column. |

### Round 5 (features F-010, F-012, F-019, F-046)

Round 5 confirmed the round 4 fixes and found blocking gaps, all fixed:

- The laterality lock moved from F-012 to F-017, the first feature that writes sets.
- F-008's middleware test was renamed `TestAuthMiddleware` so that it no longer clashes with F-010's `TestRequireScope`.

`speccheck` now fails when two files of one Go package declare the same top-level test.

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| R5-1 | F-010 | Token hash input and prefix. | `token_sha256` is the lowercase hex SHA-256 of the whole `wtr_…` string; `token_prefix` is the 8 characters after `wtr_`. |
| R5-2 | F-010 | Revoked tokens and names. | `GET /tokens` lists revoked tokens newest first, shown "Revoked"; a repeated `DELETE` is 204 and keeps `revoked_at`; the migration enforces `UNIQUE (user_id, name)`. |
| R5-3 | F-010 | Scope implication. | None: a request needs the endpoint's scope in the token's set; `admin` does not imply `read`. |
| R5-4 | F-010, F-019 | No field code for "must be later" (`expires_at`, I-03). | Add `too_early` (params `{min}`) with key `api.field.too_early` to 04's field error table in F-010; F-019 uses it on `ended_at`. |
| R5-5 | F-010, F-012 | Field-error keys. | Each feature adds the `api.field.*` keys it first renders (R2-12). |
| R5-6 | F-010 | Testing "at most once a minute". | `authsvc` takes `now func() time.Time`; 59 s later writes nothing, 61 s later updates `last_used_at`. |
| R5-7 | F-010 | `wtrain token create`. | Prints only the token and a newline; exit 1 with no owner or a taken name, 2 for a bad flag or scope; `--expires YYYY-MM-DD` is 00:00 UTC; test `TestTokenCreate/prints_token_once` in `main_test.go`. |
| R5-8 | F-010 | The Security screen's controls. | Revoke without a dialog; "Copy" turns into "Copied"; a new `checkbox-group` block for scopes, added to 05; no expiry control; keys under `security.*`; "This device" logs out through `POST /auth/logout`. |
| R5-9 | F-010 | I-01 cases and browser proof. | Add `TestUserScoping/tokensvc/…` and `/authsvc/…` in `internal/service/userscope_test.go`; add `frontend/e2e/security.spec.ts`. |
| R5-10 | F-012 | Name length differed between 05 and 01. | 1–80 characters after trimming (01); 05 now says so. |
| R5-11 | F-012 | Duplicate-name 409 details. | `conflict` with `fields: [{field: "name", code: "not_unique"}]`, shown as `exercise_form.name_taken`. |
| R5-12 | F-012 | List order, `load_mode` and navigation. | Sorted by `name_key` then `id`; `load_mode` may change with history; rows link nowhere until F-043; after create go to `exercises`; keys under `exercises.*` and `exercise_form.*`. |
| R5-13 | F-012 | `AppDialog`. | Created with its stories in F-012, as 05's block table says. |
| R5-14 | F-019 | Edit controls. | Bodyweight is a decimal text input in profile units through `units.ts`; notes use a new `text-input--multiline`; the start time is a `datetime-local` read in the workout's zone; set edits go through the outbox. |
| R5-15 | F-019 | Keys and browser proof. | `workout.delete_confirm`, `workout.edit`, `workout.delete`; `frontend/e2e/workout.spec.ts`. |
| R5-16 | F-046 | Summary values and month headings. | `work_sets` counts the work rows; a null `session_value` shows "—"; in-progress workouts are listed; months from `local_date` through a zone-free `formatMonth(ymd)`. |
| R5-17 | F-046 | Query errors. | Bad cursor: 400 `bad_request`; `limit` outside 1–200: `out_of_range`; malformed filter values: `invalid_format`; another user's `exercise_id` or `from > to`: an empty list. |
| R5-18 | F-046 | Filtering by local date without a stored local date. | Query a `started_at_ms` window widened by 14 h on each side, filter on the derived `local_date`, and read on until `limit + 1` rows match. |
| R5-19 | F-046 | Browser proof and setup. | `frontend/e2e/history.spec.ts` seeds the history with `seedHistory` (07-testing-strategy.md). |
| R5-20 | F-046 | Filters, copy and blocks. | The exercise select uses `include_archived=true`; two `type="date"` inputs; keys under `history.*`; `workout-list` elements added to 05. |

### Sweep (dependency and contradiction check over every feature)

The five rounds kept finding the same kind of gap: a criterion that needs a table, screen, endpoint or command from a feature it does not depend on. So one more reviewer checked every feature for that kind only, plus unsourced values, colliding tests and contradictions. It found 14 items, all fixed; those that still apply:

- Missing dependencies were added to F-026, F-043, F-045, F-046, F-050 and F-055. F-055 now depends, directly or transitively, on every earlier feature.
- `wtrain healthcheck` moved from F-053 to F-001, because the Docker image, CI and the installer use it from M0.
- `today`, `history` and `exercises` get placeholder views from F-008 and F-011 (05-ux-and-design.md, "Information architecture"), so early navigation has real routes.
- `first-run.spec.ts` ends on Today in F-009, and F-042 extends it to the checklist.
- F-009 no longer asserts a display in lb before `units.ts` exists.
- F-027's rounding now follows 01's one decimal place for both kg and lb.

### Confirmation sweep (every feature)

The confirmation sweep found that every fix of the first sweep holds, and six more items, all fixed; those that still apply:

- F-004 creates CI jobs only for targets whose tooling exists after M0's first three features. The later targets are listed in 08-git-and-ci.md, "Targets added later".
- The token check on `PUT /api/v1/auth/password` moved from F-009 to F-010, which now depends on F-009.
- F-026 checks the exported CSV against `reference.json`.
- F-045 depends on F-018 for the rest timer in its journey.
- e2e spec files each get their own owner, and F-009 adds the setup redirect and the `completeSetup` helper. So F-008's login journey survives F-009.

### Implementation (F-001)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I1-1 | F-001 | 06-architecture.md says `WTRAIN_DEV=true` serves the SPA "from `frontend/dist` on disk when it exists", but Vite builds into `internal/web/dist/` and `make dev` serves the frontend from Vite on :5173, so that directory never exists. | F-001 parses `WTRAIN_DEV` and applies its data-directory and log-format defaults only. A feature that needs assets from disk serves `internal/web/dist/` and corrects 06. |
| I1-2 | F-001 | `WTRAIN_TRUSTED_PROXIES` is parsed and validated, but nothing reads the client address yet, and Gin trusts every proxy until `SetTrustedProxies` is called. | The first feature that reads the client address (F-008's login throttling) calls `engine.SetTrustedProxies(cfg.TrustedProxies)` with a test that a spoofed `X-Forwarded-For` from an untrusted peer is ignored. |
| I1-3 | F-001 | 06-architecture.md, "Data access", hands the `*sql.DB` to GORM, but F-001 has no model. | `database.Open` returns the `*sql.DB`; F-008, which adds the first model, wraps it with `sqlite.New(sqlite.Config{Conn: db})` and adds the GORM modules at their pinned versions. |

### Implementation (F-002)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I2-1 | F-002 | `make verify` before the CSS, Storybook and generator tooling exists. | F-002's `verify` is `reference-check spec-check lint-go lint-fe format-check typecheck test-go build e2e`; `deps` adds `npm ci`, `build` runs `build-fe` (no stub), `format-check` adds Prettier. `test-fe` and its Vitest config arrive with the first Vitest test (F-005), and the `lint` and `test` aggregates with `lint-css` and `test-fe`. |
| I2-2 | F-002 | 08's `e2e` target names desktop and Pixel 7 projects, but `smoke.spec.ts` is desktop only and no mobile journey exists before F-031. | `playwright.config.ts` has only the `desktop` project (1280×800); F-031, the first mobile journey, adds `mobile` (Pixel 7), and each project's `testMatch` then lists its specs. |
| I2-3 | F-002 | Windows cannot start `bin/wtrain` because the file has no `.exe`. | `make build` writes `bin/wtrain$(go env GOEXE)`, which is `bin/wtrain` on Linux and macOS. The e2e global setup starts `bin/wtrain.exe` on Windows. |
| I2-4 | F-002 | The npm package `flatted` ships a `.go` file, so `./...` matched `frontend/node_modules`. | `go.mod` has `ignore ./frontend/node_modules` (Go 1.25 and later). |
| I2-5 | F-002 | No Prettier options are specified. | Prettier's defaults, with no config file; they match the mockups' `check-styles.mjs`, which F-005 copies into `frontend/tools/`. |
| I2-6 | F-002 | The shell shows "WTrain" before vue-i18n exists. | `App.vue` renders a literal `<h1>WTrain</h1>` in `<main>`; F-007 moves it to a `t()` key. |
| I2-7 | F-002 | Steiger cannot see an import of a `.vue` file. | ESLint's `no-restricted-imports` forbids `@/…/*.vue` (ADR-0019, "Enforcement"). |

### Implementation (F-003)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I3-1 | F-003 | 01 names the backup `wtrain-pre-v<target>` but not the target when several migrations are pending. | One backup per run, named after the newest migration the binary applies. |
| I3-2 | F-003 | The spec gives no mode for backups. | `backups/` is created 0700 and each backup 0600, as `wtrain.db` is: a backup holds the whole history. |
| I3-3 | F-003 | Removing an old backup can fail after the new backup has been written and verified. | The run stops with exit 3 and applies no migration, like any other backup failure; the new backup stays. |
| I3-4 | F-003 | "Only the five most recent automatic backups are kept" does not say how backups are ordered. | By the UTC timestamp in the name; only files named `wtrain-pre-v<N>-<ts>.db` are counted or removed. |
| I3-5 | F-003 | Exit 3 cannot be reached through the real binary while it has no migration, so nothing is pending. | `TestMigrate/backup_failure_aborts_with_exit_3` proves the runner stops with `ErrBackupFailed`, and `TestMigrateFailureExitCodes` maps it to 3. The read-only-directory case runs only on Unix (Windows ignores the read-only bit on directories); the backups-is-a-file case runs everywhere. |
| I3-6 | F-003 | 07 says that before the first release, the upgrade test also starts from the first release's migrations plus the seeded history, but `servicetest.SeedHistory` arrives with F-017. | `TestUpgrade` starts from an empty database and from every `testdata/migrations/v*.db` (none yet). F-017 adds the seeded-history case. |

### Implementation (F-004)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I4-1 | F-004, F-052 | F-004's release must push `ghcr.io/spushjo/wtrain:<version>`, but the Dockerfile belongs to F-052, which depends on F-004. | F-004 writes the `Dockerfile` and `.dockerignore` of 06, "Packaging and installation", the `docker` target and the conditional `docker` job. F-052 keeps `docker-compose.yml`, the compose health check, and the non-root and size checks. |
| I4-2 | F-004 | `make vulncheck` was red on `main`: five vulnerabilities in `golang.org/x/net` v0.51.0 and one in `quic-go` v0.59.0, both indirect through gin. | A separate `chore(deps)` pull request (`chore/deps-vulncheck`) moves them to v0.64.0 and v0.59.1; F-004's branch is stacked on it, so merge that one first. |
| I4-3 | F-004 | The third criterion needs a tag `v0.1.0` on a green `main`, so `release.yml` cannot run before F-004 merges. | Before merge: `make release-artifacts VERSION=v0.1.0` builds the six archives and `sha256sum --check SHA256SUMS` passes; git-cliff renders the changelog with `cliff.toml`; actionlint and shellcheck pass on `release.yml`; the `docker` job builds the image. The owner's first tag is the first full run. |
| I4-4 | F-004 | `lint-sh` names `install.sh` and `deploy/**/*.sh`, which F-051 adds. | `lint-sh` runs shellcheck over the tracked files among `install.sh`, `deploy/*.sh` and the husky hooks (`frontend/.husky/*`), so it lints the shell that exists today. |
| I4-5 | F-004 | Nightly targets whose tooling or input comes later. | `nightly.yml` runs `fuzz-long`, `vulncheck` and `audit-fe`; `a11y` (F-011), `install-test` (F-051) and `mutation` (the first feature that creates a package of `MUTATION_PKGS`) add their jobs. `fuzz-smoke` and `fuzz-long` find no `Fuzz*` target before F-012 and pass. |
| I4-6 | F-004 | commitlint's scope list rejects the scopes F-001 to F-003 used (`database`, `web`, `cli`, `frontend`, `config`, `features`). | The list of 08, "Commits", stands: `db` replaces `database`, and a commit outside every area has no scope. |
| I4-7 | F-004 | `release-artifacts` needs a zip tool, and Git Bash on Windows has none. | Windows archives are written with `python3 -m zipfile`; Python is already required by `tools/`. |

### Implementation (F-005)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I5-1 | F-005 | "Every story renders in both themes" does not say how one Vitest run covers two themes. | `.storybook/preview.ts` renders each story twice, in a `data-theme="light"` frame and a `data-theme="dark"` frame side by side, so one axe run (WCAG 2.2 AA tags, as in `e2e/support/axe.ts`) checks both. Each frame sets its own background and a `transform`, so a `position: fixed` block such as `action-bar` stays inside its frame. Play functions act on the light frame. |
| I5-2 | F-005, F-007 | The kit's visible text (stepper button names, legends, labels) needs translation keys, and F-007 is not merged. | Kit components hold no strings: every text arrives through props or slots, and the pages that use them pass `t()` values. Stories use literal copy from 05. |
| I5-3 | F-005, F-017 | 05, "Accessibility", gives the stepper arrow, Page Up and Down, Home and End keys and typed digits; F-017 owns the test `NumberStepper.test.ts › supports arrow, page and home keys`. | F-005's `NumberStepper` has the `spinbutton` role, its `aria-value*` attributes and the minus and plus buttons (clamped to `min` and `max`); F-017 adds the keys and typing, test first. |
| I5-4 | F-005 | The mockup names the stepper value with `<label for>` on an `<output>`; `vuejs-accessibility/label-has-for` rejects a label without a nested control. | The label is a `span` and the `spinbutton` names itself with `aria-labelledby`; the accessible name is the same. |
| I5-5 | F-005 | Scoped styles do not reach slot content, so `panel__link` cannot style a parent's `<a>`. | `AppPanel` wraps its `link` slot in `span.panel__link`; the link inherits colour from it (Tailwind's preflight sets `a { color: inherit }`), and the underline on hover propagates. |
| I5-6 | F-005 | The `component` Vitest project (jsdom, Testing Library, MSW) has no test yet. | `vitest.config.ts` has the `unit` and `storybook` projects; the first `ui`-segment component test (F-011 or F-017) adds the `component` project and its packages. |
| I5-7 | F-005 | `tailwindcss` and `@tailwindcss/vite` are build tools, but `make audit-fe` audits only runtime packages. | They are devDependencies, with Vite; the runtime list of 06, "Pinned versions", is `dependencies`. |
| I5-8 | F-005 | The mockup's `segmented__option` was 44 px high against 05's 48 px, and its grid had six fixed columns. | The mockup block now has `min-h-12` and `auto-cols-fr grid-flow-col` (same six-column look), `dist/app.css` is rebuilt, and `SegmentedControl` copies it. The screenshots in `docs/mockups/screenshots/` predate the 4 px change. |

### Implementation (F-006)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I6-1 | F-006 | 04-api.md said every generated file starts with a `//` comment, which JSON cannot hold. | `openapi.json` carries the same sentence as its first member, `x-generated` (an OpenAPI extension); 04-api.md now says so. |
| I6-2 | F-006, F-008 | 04-api.md does not say how a scope appears in the OpenAPI document. | As a `security` requirement: `public` is `[]`, and `read` is a `session` cookie or a `bearer` token with `["read"]` (OpenAPI 3.1 allows role names for non-OAuth schemes). The generator fails on any scope it has no mapping for, so F-008 adds `session` (cookie only), `write` and `admin` to `security()` in `tools/openapigen/emit.go` with the scope middleware. |
| I6-3 | F-006 | "Any JSON endpoint" rejects unknown fields, but no route has a request body yet. | `server.go` adds `controller.BindJSON(r.Request)` to every registry route with a `Request`, and handlers read the value with `controller.Body[T]`. `TestRequestBodies` drives that wiring with a test route; the first real body (F-008 login) is its first live use. |
| I6-4 | F-006 | `encoding/json` matches field names case-insensitively, so `{"Reps": 8}` binds to `reps`, and it names a nested unknown field without its parent path. | Accepted: the shapes are flat, and a case variant still means the field the client intended. A stricter decoder is a change of its own if a nested request shape arrives. |
| I6-5 | F-006, F-007 | 04-api.md has F-006 add the `api.field.*` keys of the codes it first emits (`unknown_field`, `invalid_format`) and the error envelope renders `api.error.*`, but `en-US.json` arrives with F-007, which F-006 does not depend on. | F-007 creates `en-US.json` with `api.error.bad_request`, `api.error.validation_failed`, `api.error.not_found`, `api.error.unavailable`, `api.field.unknown_field` and `api.field.invalid_format`, using the copy of 04-api.md. |
| I6-6 | F-006, F-008 | The error envelope and `FieldError` are not reachable from a route, and `FieldError.params` is `map[string]any`, which the generator refuses. | They are not generated yet. When `client.ts` (F-008) needs an envelope schema, `params` gets an expressible type (for example `map[string]string`, or a struct of the known params) and the envelope becomes a generated shape. |
| I6-7 | F-006 | The generator has no status code per route, no path parameters and no optional fields; the registry needs none of them yet. | Each is added by the first feature that needs it (F-008: `204`; F-010: `{id}` paths, which the contract test must then match against 04-api.md's `{id}`; F-009: optional `ProfilePatch` fields), test first in `tools/openapigen/main_test.go`. |

### Implementation (F-007)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I7-1 | F-007 | 04-api.md gives en-US copy for `api.field.*` but none for `api.error.*`, which I6-5 has F-007 create. | F-007 wrote plain copy for the four codes emitted today ("The server couldn't read that request.", "Some fields need attention.", "This doesn't exist or has been removed.", "The server can't reach its database right now."). The owner may reword them in `en-US.json`; no code depends on the text. |
| I7-2 | F-007 | 06 gives `apierr` a "code→status table", but the codes lived in four literals with their own `Status` fields, so nothing listed them for the key check. | `apierr.Statuses` is that table and `Write` takes the status from it; `Error` no longer carries one. It holds the codes emitted today, not all of 04-api.md's: the feature that first emits a code adds it, and `TestErrorKeysExist` then requires its `api.error.<code>` key. |
| I7-3 | F-007 | The spec names dotted keys but not the file's shape. | Nested JSON groups, vue-i18n's native form (it does not resolve flat keys that contain dots). Go's `i18n.Messages` joins the groups into the same dotted keys. |
| I7-4 | F-007, F-027 | The dead-and-missing-key test can see only keys written literally. | It reads keys from `t(`, `$t(`, `te(` and `keypath=` in every `.vue` and `.ts` file under `src/` except tests. A key built at runtime is invisible, so outside `api.` every key appears literally somewhere: F-027's `formatValue` names each `_time` sibling in full rather than appending `_time`. |
| I7-5 | F-007 | Nothing checked that a view renders its text through `t()`. | ESLint's `vue/no-bare-strings-in-template` (in eslint-plugin-vue, no new dependency) fails on literal template text and on literal `aria-label`, `title`, `placeholder` and `alt`. Its allowlist is only the stepper's `−` and `+` glyphs; it replaces the plugin's default list. |
| I7-6 | F-007, F-017 | `api.field.*` keys have no Go-side check; `bind.go` writes its two field codes as literals. | Non-blocking. When F-017 adds the remaining field codes, a field-code table beside `apierr.Statuses` and a matching case in `TestErrorKeysExist` would close the gap. |
| I7-7 | F-007, F-011 | `index.html` keeps the literal `<title>WTrain</title>`, which no `t()` reaches. | Left as is: F-011 sets the document title per route through `t()`. |

### Implementation (F-008)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I8-1 | F-008 | I6-6 left the envelope's `params` type open. | `map[string]string`: each param's value as a string, `{}` when the code has none. The envelope types moved to `apitypes` (`ErrorEnvelope`, `ErrorBody`, `FieldError`), and every operation in the OpenAPI document names `ErrorEnvelope` as its `default` response, which makes the envelope a generated shape. 04-api.md's example and shape table say so. |
| I8-2 | F-008, F-009 | I6-2 has F-008 add the `session`, `write` and `admin` security mappings. | F-008 adds `session`, the only new scope its routes use. `write` and `admin` arrive with their first routes (F-009's `PATCH /profile` is `admin`), test first in `tools/openapigen/main_test.go`. |
| I8-3 | F-008, F-009 | The slice map has F-008 create `shared/lib/useForm.ts`. | The login form has no constraint beyond required fields, which the inputs' `required` covers, and no server field errors. `useForm.ts` arrives with F-009's password form, the first form whose generated schema carries a constraint. |
| I8-4 | F-008, F-032 | 05's guard keeps a `wtrain.me` copy for offline starts, and the slice map credits it to F-008's `useMeQuery`. | Deferred to F-032 (offline reload), the first journey that can start the app without the server. Until then the guard asks `GET /auth/me` on every load, and a network failure there stops navigation. The login screen shows "You're offline. Connect to the internet to log in." (`login.offline`) when the login call cannot reach the server. |
| I8-5 | F-008, F-010 | 04 authenticates a request with both a cookie and a bearer token by the token only, but tokens arrive in F-010. | `Authenticate` answers any `Authorization` header with 401 `unauthenticated` until F-010 adds tokens, so no cookie can be used beside a token. |
| I8-6 | F-008 | 05's Login copy has no text for the password toggle or for a failed connection. | `login.show_password` "Show" and `login.hide_password` "Hide" (R4-16; the button sits inside the Password field, which names its context), and `login.offline` as in I8-4. Added to 05's copy table. |
| I8-7 | F-008 | 07 gives each e2e spec file its own binary and owner, but the shared global setup started one binary for all. | `e2e/support/server.ts` exports `serveFreshBinary()`, which a spec calls at top level: the first test of the file runs `bin/wtrain admin init`, reads the framed credentials and starts `wtrain run` on a new data directory; `afterAll` stops it. It starts from the `baseURL` fixture, because Playwright resolves `baseURL` before `beforeAll` hooks. |
| I8-8 | F-008, F-012 | R4-11 has F-008 create `dbtest.CreateUser`. | No F-008 test needs a second user: every one starts from `authsvc.CreateOwner`. The first test with another user's rows (I-01 scoping, from F-012) adds `CreateUser`. |
| I8-9 | F-008, F-053 | 06 says the credentials are printed "inside a framed block, followed by the URL" without a format. | An ASCII frame (`+---+`, `|  Username: owner`, `|  Password: …`) then `Open <url> to log in.`, on stdout for `admin init` and on stderr for the first `run`. The URL uses the listener as `wtrain healthcheck` reaches it (127.0.0.1 for an empty host). `admin init` also writes its "migrations applied" log line to stdout, like `migrate`; the e2e helper and `install.sh` read the framed lines only. |
| I8-10 | F-008 | Nothing sets `X-Request-ID`, so the envelope's `request_id` is empty. | Non-blocking: the RequestID middleware of 06's chain is not in any feature's criteria. The feature that adds request logging adds it; `apierr.Write` already copies the header. |
| I8-11 | F-008 | Usernames are stored lower case (`[a-z0-9._-]`), but nothing says how login treats case. | Login looks the username up exactly, so `Owner` is an unknown user (401, same as a wrong password). The throttle counts usernames lower-cased, so changing case does not dodge it. |

### Implementation (F-009)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I9-1 | F-009, F-011 | The criterion "Settings after setup: change units to Imperial" needs a Settings page, which the slice map credits to F-011, but F-011 depends on F-009. | F-009 creates `pages/settings` with the profile fields and "Change password" and registers the `settings` route; F-011 adds the shell, theme and language. 06's slice map says so. |
| I9-2 | F-009 | I6-7 left optional request fields to F-009. | A pointer field with `omitempty` may be left out: required in no schema, `?:` in TypeScript, `.optional()` in Zod, not nullable. The generator refuses `omitempty` on a non-pointer. Go cannot tell an explicit `null` from a missing key, so `null` is read as "unchanged". |
| I9-3 | F-009 | 04's field codes have nothing for a too-short string or a password equal to the current one. | `too_short` (`min`, "Use at least {min} characters.") and `same_as_current` ("Choose a password different from your current one."), added to 04's table and `en-US.json`; `too_long` gets its key here, its first emission. String lengths are tags (`minLength`, `maxLength`) that the generator writes into JSON Schema and Zod, and `Validate()` enforces in Go. |
| I9-4 | F-009 | 04 says each shape's `Validate()` enforces its constraints but nothing called it. | `BindJSON` calls `Validate()` when the request type has one, after decoding. Rules that need stored data (the current password) stay in the service. |
| I9-5 | F-009 | Go counts a password's length in characters (runes), Zod in UTF-16 units. | Non-blocking: they differ only for characters outside the BMP (an emoji counts 2 in the form, 1 on the server); the server's `too_short` then shows on the field. |
| I9-6 | F-009 | `time.LoadLocation` accepts `""` (UTC) and `"Local"` (the host's zone), which are not IANA names. | `ProfilePatch.Validate` refuses both as `invalid_format`. The zone list is `Intl.supportedValuesOf("timeZone")` plus `UTC` and the stored zone; the binary embeds `time/tzdata`, so every name the browser offers loads. |
| I9-7 | F-009 | 05 gives no copy for the password fields, the step indicator, the zone search or Settings. | The keys in 05's Setup table and Settings paragraph, added there. A wrong current password (401) is shown on the Current password field, not as a session loss. |
| I9-8 | F-009, F-011 | 05 moves focus to the `h1` on route changes (F-011); setup changes step without a route change. | Setup moves focus to the new `h1` after step 1, so the step change is announced. |
| I9-9 | F-009 | Reka's `ComboboxRoot` does not carry the component's scoped-style attribute, so a block class on it gets no styles. | `TimeZoneSelect` wraps it in its own `div.select-input`. The `Filtered` story checks that the list opens under the input, at most 18 rem tall. |
| I9-10 | F-009 | Nothing says what `/setup` does once setup is done. | Non-blocking: it still opens (step 2 only) and re-sending is harmless, since `setup_completed_at` is set once. No redirect was added. |
| I9-11 | F-009 | `PUT /auth/password` has no attempt limit. | Non-blocking: it needs a live session and the CSRF token, and each try costs an argon2id hash. A limit, if wanted, would reuse the login throttle keyed by user. |

### Implementation (F-010)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I10-1 | F-010 | The registry, Gin and 04-api.md write path parameters differently (I6-7). | The registry keeps 04's `{id}`. `web.New` hands Gin `:id` through `ginPath`, the contract test compares Gin's routes through the same function, and the generator declares each template as a required string path parameter. |
| I10-2 | F-010 | 06's request lifecycle names `Principal{UserID, Scopes, Via}`. | `middleware.Principal{UserID, Session, Scopes}`: a non-nil `Session` is a browser session, which has every scope. `SessionOf` is valid only on routes that `RequireScope("session")` guards. CSRF applies to sessions only, since a browser never sends a bearer token on its own. |
| I10-3 | F-010 | Token authentication could live in `authsvc` or `tokensvc`. | `authsvc.AuthenticateToken`, where the tests_first test sits. `tokensvc.Hash` is the one definition of the stored hash, and both services use it. |
| I10-4 | F-010 | 04 names no field code for an empty token name or an empty scope list. | `required`; 04's row now says "missing, null or empty". `useForm` reads Zod's string minimum of 1 as `required`. The generator has no array minimum, so the Security form refines `scopes` to be non-empty. Names are not trimmed (01 says 1–64 characters). |
| I10-5 | F-010 | 04 lists 400 for an unparseable path parameter, but the token and session `DELETE` rows list none. | A malformed id is `404 not_found`, like an unknown one. |
| I10-6 | F-010 | No order for `GET /auth/sessions`. | Most recently seen first, expired sessions left out. The page puts "This device" first (05). |
| I10-7 | F-010 | Tokens that `wtrain token create --expires` made can expire, and 05 shows only "Revoked". | An expired token shows "Expired" (`security.expired`) and, like a revoked one, has no "Revoke". |
| I10-8 | F-010, F-011 | Nothing links to Security until F-011's navigation. | Settings' header links to it ("Sessions and API tokens", `settings.security_link`). F-011 may replace the link with its own sub-navigation. |
| I10-9 | F-010 | The Clipboard API needs a secure context, and a LAN install over plain http has none. | "Copy" then selects the field's text for a manual copy, and "Copied" shows only after a successful write. |
| I10-10 | F-010, F-019 | `api.field.too_early` interpolates `{min}` as a raw RFC 3339 instant. | Non-blocking: no F-010 screen renders it (there is no expiry control). F-019, which first renders the code, formats `min` with `format.ts`. |
| I10-11 | F-010 | R5-7 gives exit 2 for a bad flag, but a past `--expires` is refused by the service, not the flag parser. | It exits 2 as well. stderr names each field and code as the envelope does (`expires_at too_early`). |
| I10-12 | F-010 | 04's scope table put password and sessions under `admin`, while their endpoint rows, which the contract test checks, say `session`. | The rows stand, because a leaked token must not lock the owner out. The scope table now lists `admin` as profile, tokens and backup, and says that password and sessions need a browser session. |
| I10-13 | F-010 | I8-8 left `dbtest.CreateUser` to the first test with another user's rows. | F-010's `TestUserScoping` adds it: a user with an unusable password. |

### Implementation (F-011)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I11-1 | F-011 | 05 credits the `toast` block to F-011, but no F-011 screen shows a toast; Settings confirms with `FormMessage` ("Saved."). | Not built, as nothing would use it. 05 gave it to the first feature that shows one until F-056 removed it (I56-6). |
| I11-2 | F-011 | 05 gives the shell to "every signed-in route" and the focused layout to Log session and Setup; it does not say whether setup and login show the navigation. | Both use the focused layout without navigation (`meta: { focused: true }`): during setup every destination redirects back, and login has none. The shell still gives them "Skip to content", `<main id="main">`, the live region and the focus move. |
| I11-3 | F-011, F-007 | I7-7 left the document title to F-011 without a format. | "{page} · WTrain" (`app.document_title`), with the page's `h1` text, set after every navigation. `smoke.spec.ts` now expects "Log in to WTrain · WTrain". |
| I11-4 | F-011 | 05 moves focus to the `h1` on route changes but does not say what the first load does. | The first load leaves focus at the document start, so "Skip to content" is the first Tab stop; every later navigation moves focus. |
| I11-5 | F-011 | The language select has one locale, so no choice can change it. | `SelectInput` shows `en-US` with no save handler. The feature that ships a second locale saves it like the time zone. |
| I11-6 | F-011, F-031 | The error state's offline copy ("You're offline and this hasn't been loaded before.") needs `useOnline`, which F-031 creates. | Non-blocking: F-011 shows the envelope's message, or `api.error.internal` for a failure without one (`messageKeyOf`). F-031 adds the offline case and `common.offline_uncached`. |
| I11-7 | F-011 | TanStack Query retries a failed query three times with backoff by default, so the error state shows after about 7 s. | Non-blocking: left at the default, which rides out a brief outage. A later feature may turn retries off for 4xx answers. |
| I11-8 | F-011 | The a11y sweep must reach "every route", but most routes come with later features. | `a11y.spec.ts` lists the routes F-011 registers (login, setup, today, history, exercises, settings, security and an unknown path). A feature that adds a route adds it to that list. |
| I11-9 | F-011, F-010 | I10-8 let F-011 replace the Settings link to Security with its own sub-navigation. | The link stays: the navigation has four destinations and no sub-navigation, and it marks Settings on Security. |
| I11-10 | F-011, F-015 | 07 and 08 give `e2e` desktop and Pixel 7 projects; only `desktop` exists. | Non-blocking: the shell checks set 390 px widths themselves. F-015, whose `log-session.spec.ts` is the first mobile journey, adds the Pixel 7 project. |
| I11-11 | F-011 | `NavBar` and `AppShell` stories need a router and a query client. | `.storybook/preview.ts` installs a memory router with the four destinations' route names and a `QueryClient`. |


### Implementation (F-012)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I12-1 | F-012, F-015 | R5-13 has F-012 build `AppDialog`, but no F-012 screen opens a dialog (archiving needs no confirmation, I12-7). | Not built, as with `toast` (I11-1). 05 gives it to F-015, whose `ExercisePicker` is the first dialog. |
| I12-2 | F-012 | `golang.org/x/text` v0.45.0's `cases.Fold` maps the 86 Cherokee capitals to small letters and the small letters to capitals; CaseFolding.txt folds both to the capitals. `FuzzNormalizeKey` found the resulting non-idempotent key within seconds. | `textkey.Normalize` finishes the fold by mapping Cherokee letters to capitals; the fuzzer's input is kept as a seed. Against Python 3.15's `str.casefold` (both Unicode 17.0) this was the only difference over every code point. Drop the step when x/text is fixed and the test still passes. |
| I12-3 | F-012 | `reference.py`'s `name_key` skipped NFKC and collapsed Python's `\s`, which also matches U+001C–U+001F, unlike Unicode White_Space and Go. | `name_key` now applies NFKC and collapses White_Space only; Go and Python agree on all 3.3 million probes (each code point alone, between letters and padded). `reference.json` is unchanged, as the fixture's names are ASCII. |
| I12-4 | F-012 | The criterion lists `PULL‑UP` (U+2011) beside the two names that give `pull-up`. | NFKC maps U+2011 to U+2010 HYPHEN, not to the ASCII hyphen-minus, so its key is `pull‐up` and it does not collide with `Pull-up`. `TestNormalize` pins this; folding dash variants together would go beyond 01's definition. |
| I12-5 | F-012 | 04 does not say how `include_archived` is read. | `true` or `false`, absent meaning `false`; anything else is `400 validation_failed` with `include_archived invalid_format`, like R5-17's malformed filters. 04's row lists the 400. |
| I12-6 | F-012, F-015 | `Exercise.session_count` and `last_trained_local_date` derive from workouts, which F-015 adds. | The controller answers 0 and null. The list already words a date as days since, counted from today in the profile zone (`daysSinceLocalDate`), so F-015 only fills the fields. Moved to F-017 (I15-3). |
| I12-7 | F-012 | R5-12 lets rows link nowhere until F-043, which would leave rename and archive with no way in. | Each row has "Edit" (`exercises.edit`, named "Edit {name}") to `exercise-edit`. Archive and Unarchive are on the edit form, take effect at once without a dialog (each undoes the other) and return to the list. |
| I12-8 | F-012 | 05 names the "Show archived" toggle but not its control. | A labelled native checkbox: a ghost button with `aria-pressed` looked the same on and off in the screenshots. |
| I12-9 | F-012, F-027 | The rest stepper is specified in m:ss ("0–15:00, default 2:00"), but `NumberStepper` showed only the number. | `NumberStepper` takes `display` (shown in place of the number; `aria-valuenow` stays the seconds) and `format.ts` gains `formatDuration`. F-027's duration format can reuse it. |
| I12-10 | F-012, F-017 | 05 has F-012 add `formatValue` for reps, but no F-012 screen shows a set value. | Not added; F-017, which creates `units.ts` and shows the first value, adds it. 05 says so. |
| I12-11 | F-012 | "New exercise" is a header action that navigates, but `AppButton` rendered only a `<button>`. | `AppButton` takes `to` and then renders a `RouterLink` with the same classes (story `Link`). `EmptyState` takes its actions in its default slot. |
| I12-12 | F-012 | The generator has no numeric range tags, so `default_sets` (1–20) and `default_rest_s` (0–900) are not in the OpenAPI document or Zod. | Non-blocking: `Validate()` and the table's CHECKs enforce them (`out_of_range`), and the form's steppers cannot leave them. A later feature that needs a range in a form adds `minimum` and `maximum` tags. `api.field.out_of_range` is still added by F-017, the first screen that can show it. |
| I12-13 | F-005, F-012 | 05's Accessibility gives the stepper's spinbutton Arrow, Page and Home/End keys; `NumberStepper` has only its two buttons. | Non-blocking: both buttons are keyboard operable, so the form is complete without a pointer. F-017, whose log screen depends on the stepper, adds the keys. |

### Implementation (F-040)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I40-1 | F-040, F-041 | No section says what a metric does with a workout started after the as-of instant (a client clock behind the server's). `reference.py` would fail on it in M-05. | `Weekly` ends with the as-of week and leaves later workouts out. The other functions read the series they are given. Non-blocking: F-041 should pass only sessions started at or before `as_of`, so that every metric sees the same data. |
| I40-2 | F-040 | M-08's `delta_pct` divides by the value before the gap. A value of 0 (a set of 0 reps is allowed) makes it infinite. | The pair keeps its absolute change, `DeltaPct` is null, and it stays out of both pooled medians. The event copy uses only "{before} → {after}", so nothing shown changes. |
| I40-3 | F-040 | M-03's relative rate divides by the median value, which can be 0. | `RelativePctPerWeek` is null while the slope is still given. "A constant series has trend 0" holds. |
| I40-4 | F-040 | M-05 does not say where the weeks start. `reference.py` starts at the first-started workout's week. A later-started workout in a zone further west can have an earlier local date, and the reference fails on it. | Weeks start at the week of the earliest local date. On the fixture this is the same week. |
| I40-5 | F-040 | M-06 needs 4 complete weeks for last4 and 8 for the comparison. `reference.py` computes from whatever weeks exist. | Go follows the spec: `Last4PerWeek` is null below 4 complete weeks, `Prev4PerWeek` below 8, and `AllCompleteWeeksPerWeek` with none. The fixture has 10, so `reference.json` is unchanged. |
| I40-6 | F-040 | M-09 says "every active exercise" but not when "active" applies. | Archived means archived now. An archived exercise is neither waited for nor picked as least recently trained. With no active exercise, no workout is eligible. |
| I40-7 | F-040, F-041, F-044 | F-040's first criterion says "every value" of `analytics.exercises`. The list in brackets covers the metric values only. | `internal/analytics` covers M-01 to M-10, `gap_effect`, `weeks`, `consistency` and `rotation`. `next_target`, `next_session` and `dashboard*` are NS-1, NS-2 and the dashboard (F-044, F-041). `first`, `last`, `change_abs`, `change_pct`, `total_all_time` and `median_delta_after_normal_gap` have no definition in 03 and no field in 04. They are plain reads of the series, so they get no function until an endpoint asks for one. |
| I40-8 | F-040 | Golden tests compare unrounded Go values. M-08 rounds `delta_pct` and the pooled medians to one decimal, and the medians are taken over rounded values. | Go rounds those values, and only those, with `round1`: from the exact binary value, ties to even, like Python's `round`. The other results are unrounded. Rounding for display is the client's job. |
| I40-9 | F-040 | 06's rule 3 bans `time.Now()` in `internal/analytics`, but depguard checks only imports. | golangci-lint's `forbidigo` now forbids `time.Now`, `time.Since` and `time.Until` in that package's code; its tests may time themselves. golangci-lint reports one finding per line, so a clock call on a line that has another finding shows only the first. |
| I40-10 | F-040, F-044 | `TestComputeLatency` should time "every metric of 03", but NS-1 and NS-2 do not exist yet. | It times `BuildHistory` and M-01 to M-10 over all 12 synthetic exercises and takes the fastest of three runs. Here it was about 75 ms; sorting the slopes instead of selecting them took about 300 ms, which fails the 200 ms limit. F-044 adds NS-1 and NS-2 to `computeAll`. |

### Implementation (F-044)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I44-1 | F-044, F-041 | NS-1 ranks by M-04, which reads the "latest session". 04's `days_since.last_value` may be null, which hints that a session without a value still counts there. NS-2 skips such sessions, so a target needs a session that has a value. | NS-1 counts only sessions with a value, as `DaysSince` (F-040) does, and breaks ties on that session's `started_at_ms`. An exercise whose sessions all lack a value goes to `not_trained_yet`. The suggestion and its target therefore come from the same session. Non-blocking: the result differs only for a session with no work sets or a NULL measured field. F-041 decides whether `days_since` follows NS-1 or shows the latest session with a null value. |
| I44-2 | F-044 | NS-1 does not say how `not_trained_yet` is ordered. | By `name_key`, the catalogue's order, so the list does not depend on the order the caller passes the exercises in. Archived exercises are in neither list ("among active exercises"). |
| I44-3 | F-044, F-041 | 04's `NextSession` carries names and ids; `internal/analytics` reads no names. | `analytics.NextSession` returns a `Suggestion` holding `Exercise` values, the whole NS-1 `Ranking` with days since, and `NotTrainedYet` as exercises. F-041 maps them to `exercise_id`, `name` and `{exercise_id, name}`. It can reuse `Ranking` for `Dashboard.days_since`, which 04 sorts with NS-1's tie-break. `analytics.Exercise` gains `DefaultSets`. `SplitTarget` relies on the column's 1–20 check, because it divides by the set count. |
| I44-4 | F-044 | I40-10 left NS-1 and NS-2 out of `TestComputeLatency`. | `computeAll` now runs `NextSession` too. The synthetic exercises use the default of 5 sets. The run still takes about 75 ms for 5 000 workouts. |

### Implementation (F-015)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I15-1 | F-015 | `tests_first` places `TestSchema/exercise_with_history_cannot_be_deleted` in `internal/database/schema_test.go`, but `TestSchema` and every schema helper live in `internal/database/migrations/schema_test.go`, as migrations import `database`. | The subtest is in the existing `TestSchema`, with the same name; `TestWorkoutSchema` beside it covers the other constraints of the two tables. |
| I15-2 | F-015, F-042 | The criterion presses "Start {name}" on Today, but `next_session` comes with F-042's dashboard (R2-21). | Until then the hero is 05's "no suggestion" state, "Pick an exercise to start", with "Start {name}" for the exercise the picker lists first and "Choose another". F-042 swaps in `next_session`; "shows Resume" stays green. |
| I15-3 | F-015, F-017 | I12-6 had F-015 fill `Exercise.session_count` and `last_trained_local_date`, but with no sets every started workout would count, even an abandoned one, unlike NS-1's sessions (I44-1). | They stay 0 and null; F-017 fills them, counting a workout exercise with at least one work set as a session. The picker's order already reads `last_trained_local_date` (`byDaysSince`). |
| I15-4 | F-015 | ADR-0008 asks for a well-formed client id but names no field or form. | The path id must be a canonical lower-case UUID (any version); otherwise `400 validation_failed` with `id invalid_format`. Body ids (`workout_id`, `exercise_id`) follow the same rule. |
| I15-5 | F-015 | `position` has a minimum (0) and no maximum, but `out_of_range` carries both. | A negative position is `out_of_range` with `min` 0 and `max` 2147483647. |
| I15-6 | F-015 | "Started in the last 12 hours" does not say whether exactly 12 hours counts. | It counts (`started_at_ms >= now - 12 h`); a workout started in the future also counts. |
| I15-7 | F-015, F-043 | The slice map lists `StartWorkoutButton`, but Today is the only page that starts a workout, and its hero and picker share one start action and one error message. | Not built; Today uses `useStartWorkout` with `AppButton`. F-043, the second page, builds it if it needs one. |
| I15-8 | F-015, F-031 | ADR-0007's `enqueue(method, path, body)` cannot parse a response. | `enqueue` takes the response's Zod schema as an optional fourth argument. Starting waits for both writes before opening `log`; F-031, which queues writes offline, must open it without waiting. |
| I15-9 | F-015, F-017, F-019 | The Log screen is in the focused layout without navigation, and Finish comes with F-019. | The F-015 screen shows the eyebrow "Workout" (`log.title`), the latest exercise's name and "Coming soon."; the browser's back button and Today's "Resume" are the ways out until F-017 and F-019 add the action bar and Finish. |
| I15-10 | F-015 | The Storybook preview renders every story in both themes at once, and two open modals hide each other from assistive technology. | `AppDialog` has no portal (it stays in its themed frame), and a story may set `parameters.theme` to render one frame; dialog stories have a light and a dark story. |
| I15-11 | F-015 | The OpenAPI document listed only `201` for a `PUT` that creates. | `openapigen` adds `200` with the same body to every `PUT` whose route status is `201` (ADR-0008); 04, "Idempotency", says so. |
| I15-12 | F-015, F-017 | I11-10 gave the Pixel 7 project to F-015's `log-session.spec.ts`, but that journey logs sets and belongs to F-017. | Non-blocking: `start-workout.spec.ts` runs on `desktop`; F-017 adds the Pixel 7 project with `log-session.spec.ts`. |

### Implementation (F-017)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I17-1 | F-017 | 04 says every key of `SetPut` is required, but Go's decoder cannot tell a missing key from `null`. | The generated Zod schema and the OpenAPI document require every key; the server reads a missing nullable key as `null`. Non-blocking: no value the server stores differs. |
| I17-2 | F-017, F-012 | 04's 409 on changing `laterality` or `measure` of an exercise with sets has no field code in the table. | `409 conflict` with `fields: []`; the edit form shows `api.error.conflict`. Only a changed value conflicts, so the form may resend the current ones. |
| I17-3 | F-017 | I15-3 counts sessions but does not say what one workout with the same exercise twice counts. | Each workout exercise with a work set is one session, the unit of M-01 and NS-1. `last_trained_local_date` is the local date, in its own zone, of the latest such workout. |
| I17-4 | F-012, F-015, F-017 | `out_of_range` has been emitted since F-012, but `en-US.json` had no `api.field.out_of_range`, so a form would show the raw key. | Added with 04's copy, together with `must_be_null` and `side_mismatch`, which F-017 emits first. |
| I17-5 | F-017 | 07 asks `TestPutSetLatency` to run against "the 5 000-workout fixture" but not how it gets there; replaying about 52 000 sets through the API takes minutes. | The test writes F-040's `SyntheticHistory(5000)` straight into the temp database, then times the 200 PUTs through the router. It lives in `internal/web`, as depguard keeps GORM and the model out of controller tests. |
| I17-6 | F-017, F-019 | 05 turns the primary button into "Finish {name}" with "Add another set" after the last planned set, but finishing is F-019. | Until F-019 the button keeps "Log set {n} · {value} reps" and a logged last set adds a row. Finish replaces it then. |
| I17-7 | F-017 | 05 gives the Log screen a `segmented` row to switch exercises and "Add exercise", but no feature lists either. | Not built: the screen logs the workout's latest exercise, as F-015 left it. Non-blocking; the owner decides which feature adds a second exercise to a workout. |
| I17-8 | F-017, F-027 | 05: "Page Up and Down by five" does not say five of what on a stepper whose step is not 1. | Five steps: 5 reps, and 25 s on F-027's timed stepper. Typing digits replaces the value; the `output` spinbutton has no on-screen keypad (`inputmode`), so phones step with − and + (F-027 may revisit). |
| I17-9 | F-017, F-027 | The side control, timed sets and load come with F-027, but an owner may start any exercise. | Until then a unilateral exercise logs `side = each` (05's default) and the rest as reps; a timed or external-load exercise is refused with I-07 or I-08 and the message shows under the button. |
| I17-10 | F-017, F-027 | The slice map and I12-10 had F-017 create `shared/lib/units.ts` with `formatValue` for reps, but a reps value shows as its plain integer, so the function would only call `String`. | Not created; F-027, the first feature with a value to convert or format, creates both (05 and 06 updated). |
| I17-11 | F-017, F-016 | Until F-016 prefills it, set 1 has no target. | Set 1 starts at 0; each later set at the value just logged, and after a reload at the set before it. A correction keeps the set's `kind`, `load_g` and original `completed_at`. `log-session.spec.ts` types the 8; F-016, F-018, F-019 and F-045 extend the journey. |

### Implementation (F-016)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I16-1 | F-016 | Prefill runs "as of now" while the owner logs, so the workout in progress would become the last session: after set 1 (or a reload) NS-2 would aim past it and the remaining targets would move, against R1-5. | The workout in progress is the session being planned and is left out: unfinished and started within 12 hours of `as_of`, the window of `GET /workouts/active`, measured from `as_of` so the browser's clock decides. An unfinished workout older than that counts as history, since there is no Finish until F-019. |
| I16-2 | F-016, F-041 | I40-1 asks F-041 to read only sessions started at or before `as_of`. Prefill reads the same series. | Prefill already does so. |
| I16-3 | F-016 | NS-2 takes "the load of the previous session's work set at the same position", but the target may have more sets than last time. | The n-th work set of the last session, warm-ups skipped; a planned set with no such work set has `load_g` null. A re-entry repeat renumbers the work sets from 0 and drops the warm-ups. |
| I16-4 | F-016, F-027 | The Log screen has no Load stepper or side choice until F-027, so a prefilled load would be stored without the owner seeing it. | The Log screen sends the planned `side` (each for a target; left or right in a re-entry repeat) but not the planned `load_g`, which waits for F-027's Load stepper. A correction keeps the set's own side. |
| I16-5 | F-016 | `Prefill.target` is a `NextSession`, whose `not_trained_yet` belongs to the NS-1 ranking that a single exercise's target does not have. | `not_trained_yet` is `[]` in a prefill. `target` is present for both `target` and `last_session` (reason `ns.reason.reentry`) and null for `defaults`. `rest_target_s` is the exercise's `default_rest_s`. |
| I16-6 | F-016 | 04 listed no 400 for the prefill, though `as_of` can be malformed. | 400 `bad_request` with `fields: []`, as R3-22 sets for F-041; the row now lists it. A missing `as_of` is the server's now. |
| I16-7 | F-016, F-017 | I17-11 started set 1 at 0 and each later set at the set before it. | Each set starts at its target from the prefill; with no target (`defaults`, or past the plan) at the set before it, then 0. The stepper's hint sits in its label as the mockup draws it, so its accessible name is "Set n reps Last time {total} in total". |

### Implementation (F-018)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I18-1 | F-018 | 05 starts the timer after a logged set, and a tap on a logged set sends it again as a correction. | Only a new set starts the rest; a correction leaves the running timer as it is, since no new effort was made. |
| I18-2 | F-018 | 05 draws only the running timer, so what "+30 s" and "Skip" do after "Rest over" is open. | Both stay. "+30 s" after the end counts 30 s from now, not from when the rest ended; "Skip" closes the timer. The timer counts toward an end time, so a phone that slept mid-rest shows the right time when it wakes. |
| I18-3 | F-018 | "Rest over" is announced once, but the Pinia store outlives the Log screen. | `RestTimer.vue` announces and vibrates when it sees the rest end. A rest that ended while the owner was on another screen shows "Rest over" on return without a second announcement or buzz. A reload forgets the timer. |
| I18-4 | F-018, F-019 | The store is not tied to a workout, so a rest still running at Finish would show on the next workout's Log screen. | Non-blocking until F-019 adds Finish; F-019 closes the timer when a workout is finished. |
| I18-5 | F-018 | 05 asks 48 px targets for the stepper, set rows, segmented options and primary actions, and the mockup draws the timer's buttons at 44 px. | The timer's buttons keep the mockup's 44 px; they are not in 05's 48 px list and meet the 24 px minimum. |
| I18-6 | F-018 | The lint rule against skipped tests flags any `.skip(` call. | The store's method behind "Skip" is `close()`, and the component's event is `skip`. |

### Implementation (F-019)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I19-1 | F-019 | A `PATCH` may send the start, the end or both, and I-03 is checked against the stored value of the other, but 04 named only `too_early` on `ended_at`. | The service checks the merged workout. When the `PATCH` sent `ended_at`, the error is `ended_at too_early {min}`; otherwise it is the moved start, `started_at too_late {max}`, a new field code (04's table, `api.field.too_late`), so the message lands on the field the owner changed. |
| I19-2 | F-019 | 04's `WorkoutPatch` fields are optional, and the generator makes an optional field non-nullable, so a `PATCH` cannot set `bodyweight_g` back to null. | A field left out keeps its value, as `ExercisePatch` does. The Workout screen refuses an emptied bodyweight when one is stored (`api.field.required`) rather than ignoring it. Non-blocking; clearing a bodyweight needs an optional nullable field in `openapigen`. |
| I19-3 | F-019, F-027 | R5-14 converts bodyweight through `units.ts`, which I17-10 left to F-027. | F-019, the first feature with a value to convert, creates `units.ts` with `massValue` and `gramsOf` (1 lb = 453.59237 g, one decimal); F-027 adds `formatValue`. 05 and 06 say so. |
| I19-4 | F-019, F-027 | Edit "switches the sets to steppers", but there is only a reps stepper until F-027. | Edit puts the sets of a reps exercise on steppers and offers "Add set" for it; timed sets stay read-only and show `m:ss`. An added set copies the side and load of the set before it, else `each` or `none` from the exercise's laterality (I-05), as `kind = work`. F-027 adds the rest. |
| I19-5 | F-019 | 05 shows both a header "Finish" and "Finish {name}" after the last planned set, but not what the set form shows then. | The header "Finish" ends the workout at any time; once the plan is logged the stepper and RIR control are hidden and the action bar holds "Finish {name}" over "Add another set", which opens one row past the plan. Finish waits for the `PATCH` as starting does (I15-8; F-031 must not wait offline), closes the rest timer (I18-4) and invalidates the prefills, since a finished workout is history for the next plan. |
| I19-6 | F-019 | 05 does not place "Edit" and "Delete workout". | "Edit" is the header's action; "Delete workout" is a ghost button below the details, because the header could not hold both beside the date at 390 px. The dialog's title is "Delete workout" and its body is 05's sentence. |
| I19-7 | F-019 | Edit can add a set but 05 offers no way to remove one. | Non-blocking: `DELETE /sets/{id}` exists; a remove control waits for the owner to ask. Cancel discards an added set before Save. |
| I19-8 | F-019 | Node unit tests could not import `@/shared/lib`, because `basePath` read `document` on import (F-018's note). | `basePath` is now a function read where the router and the API client need it. |
| I19-9 | F-019, F-046 | The Workout screen of an unfinished workout has no way back to the Log screen. | Non-blocking: the screen is reached from Finish and, with F-046, from History; Today's "Resume" still opens the Log screen. |

### Implementation (F-027)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I27-1 | F-027 | 05 gives the Log screen a "Load" stepper for `load_mode = external` only, but F-027's criterion logs +10 lb of added load on a bodyweight exercise. | Bodyweight exercises get an "Added load" stepper, compact like "Load", starting at 0; 0 stores `load_g` null (01: NULL means none). An external load is sent even at 0 (I-08). Rows show an added load as "+10.0 lb" and an external one as "60.0 kg". |
| I27-2 | F-027 | 05: the side control "precedes it", which could mean the Load stepper or the main stepper. | Main stepper, then Side, then the load stepper, then RIR: the value stays right under the set list, as before F-027. |
| I27-3 | F-027, I19-4 | I19-4 left "the rest" of Edit to F-027, but no F-027 criterion covers the Workout screen. | Edit now puts timed sets on `m:ss` steppers in 5 s steps; load and side keep their logged values and the Workout screen does not show them yet. Non-blocking: a load and side column on the Workout screen, and editing them there, wait for a feature or the owner. |
| I27-4 | F-027 | 05 says the side control defaults to Each side but not what the next set starts on after Left. | Each set starts on its planned side (`each` for a target, `left` or `right` in a re-entry repeat), else the side of the set before. Left then Right are two rows and use two planned positions; "Add another set" continues past the plan. |
| I27-5 | F-027, I16-4 | One decimal of a pound is about 45 g, so a load sent back from its display (60 000 g is 132.3 lb, which is 60 010 g) would change a load the owner never touched. | `loadToSend` sends the stored or planned grams when the shown value is unchanged, and converts only a moved load. The Log screen now sends the planned `load_g` (I16-4 is closed). |
| I27-6 | F-027, I17-8 | The timed stepper's unit, value text, bounds and Page step were not given. | No unit under `m:ss`; `aria-valuetext` is the same `m:ss`; 0 to 86 400 s (01's `duration_ms` bound); Page Up and Down move five steps, 25 s (I17-8). Labels that name reps get `_time` siblings (`log.stepper_label_time`, `log.decrement_time`, `log.increment_time` and the `workout.` ones). |
| I27-7 | F-027, F-041, F-042 | 05 names `_time` siblings for Today's keys (`today.since_last_time`, `today.target_unit`, `ns.reason.last_plus_one_time`), but Today shows no set values yet. | Non-blocking: the feature that renders those values adds the keys with `formatValue`; the dead-key test forbids adding them unused. |
| I27-8 | F-027, F-019 | The Workout screen's bodyweight drops a trailing zero ("80 kg"), while 01 asks for one decimal and loads now show "80.0 kg". | Non-blocking: left as F-019 built it; switching it to `formatMass` is a one-line change for whoever next touches the details panel. |
| I27-9 | F-027, I7-4 | The dead-key test sees a key only as the first argument of `t(`, so `formatValue` cannot take keys as strings. | `formatValue(value, measure, { reps, time })` takes one function per measure, each a `t("…")` call with its key written in full, and calls the one the measure picks with the formatted value. |

### Implementation (F-031)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I31-1 | F-031, R3-7 | R3-7 names `createOutbox({dbName, fetch})`, but a raw `fetch` would repeat `client.ts`'s base path, CSRF header and error envelope. | `createOutbox({dbName, send, reauthenticate, isOnline, origin})`: `send` is `apiRequest`, and an error with a numeric `status` is a server answer, anything else a network failure. `outbox.ts` imports no Vue; `useOutbox.ts` holds the app's one instance in a Pinia store and keeps `enqueue(method, path, body, schema)` for callers. |
| I31-2 | F-031 | A write must be stored before it is sent, but a row has to read "Waiting to sync" the moment the owner taps. | A write is listed at once under an in-page `seq` and sent only once IndexedDB holds it under a generated key, so two open tabs never write over each other's entries. Nothing is sent before the stored writes are read, as they are older. |
| I31-3 | F-031, ADR-0007 | A refetch of the workout while a set is still queued, or after it was refused, replaced the cached workout and hid the set. | The Log screen lists the server's sets with the outbox's newer copies over them (`pages/log/model/queued.ts`), as ADR-0007's "the UI updates optimistically from the outbox" says. A set that leaves the outbox, even one queued before a reload, refetches the workout; a sent one stays cached until the server's copy arrives. |
| I31-4 | F-031 | 05's failed banner links "to the workout", but the Workout screen does not show unsaved sets or Retry. | "Review" opens the screen the write was made on, stored with the entry (`origin`), where its row shows "Not saved" and "Retry". `sync.failed` holds the sentence and `sync.review` the link. |
| I31-5 | F-031 | What clears a failed entry besides Retry. | A later write to the same method and path that is saved supersedes it, so correcting a "Not saved" set clears it. Retry queues the write again after the writes already queued. |
| I31-6 | F-031 | 05's `{n}` counts sets, but the outbox also holds workout writes (Finish's `PATCH`). | `{n}` counts every queued write; during logging they are sets. |
| I31-7 | F-031, R3-10 | Whether a backoff retry after a network error is "replaying". | Yes: each attempt after a network error shows "Syncing" until it fails again, so a weak signal alternates Offline and Syncing. A new write never cuts a backoff wait short; only the `online` event does. |
| I31-8 | F-031 | The mockup draws the banner under the Log screen's header with `role="status"`. | It sits at the top of `app-shell__main` on every signed-in screen, above the page header, since a widget cannot be placed inside a page. It has no role of its own: a change of state, not of count, is announced once through the app's polite live region (05, "Accessibility"). The signed-out state has its own `--signed-out` modifier in caution colour. |
| I31-9 | F-031, I15-8, I19-5 | Starting and finishing must not wait for their writes offline. | Finish no longer waits while the outbox is offline; the Workout screen opens from the cached workout, which holds the sets logged offline. Starting offline still waits: the Log screen of a new workout needs its reads cached, which is F-032's. The Workout screen's Edit still waits for its writes, so offline its Save stays busy until they sync. Non-blocking; F-032 decides both with the offline reads. |
| I31-10 | F-031, I11-6 | I11-6 left the error state's offline copy (`common.offline_uncached`) to F-031. | Deferred to F-032: with TanStack Query's default network mode a query pauses offline instead of failing, so there is no error to word until F-032 sets `offlineFirst` (R4-27). |
| I31-11 | F-031 | Node and jsdom have no IndexedDB. | `fake-indexeddb` 6.2.9 (06, "Pinned versions"): the unit test imports it, and the component project's setup file gives each test an empty database. A Log test waits for its outbox to drain, so no write reaches the next test's server. |

### Implementation (F-032)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I32-1 | F-032, ADR-0007 | Stale-while-revalidate answers online with the previous response first: after Finish, Today would offer "Resume" for the finished workout, and a refetch after a set would hide it. | Network-first: the server's answer online, the last cached answer when the request fails. ADR-0007 is amended. |
| I32-2 | F-032, R3-17 | R3-17 has the client omit `as_of` on cached reads, but 05 ("Today") sends it on every prefill and analytics call so the targets follow the device's clock and e2e specs can pin it. | The client keeps `as_of`; the service worker keys its cache by origin and path, without the query string (`routes.ts`, `cacheKey`). |
| I32-3 | F-032, R4-26 | The Log screen reads `GET /exercises/{id}` (R4-26) and both Today and the Log screen read `GET /profile` (zone and units), so neither opens offline from the four reads ADR-0007 listed. | Both join the cached list. |
| I32-4 | F-032, R3-19 | Whether the page reloads when a new worker takes over. | No: the page keeps the code it loaded, which needs no chunk the new worker dropped, as the app is one bundle; the new shell loads on the next launch. Taking over needs no open workout (`GET /workouts/active` answered with `null`; no answer counts as open) and a route other than `log`, checked when the worker is waiting and after each navigation. No e2e test reaches an update, which needs two builds; `takeover.test.ts` covers the rule. |
| I32-5 | F-032, I31-2 | A row reads "Waiting to sync" as soon as the owner taps, but IndexedDB stores the write a few milliseconds later, so a reload in that gap loses the write. | Non-blocking: a person cannot reload that fast. `log-offline.spec.ts` waits until IndexedDB holds both writes before it reloads. |
| I32-6 | F-032 | `GET /workouts/active` is "started in the last 12 hours" of the server's clock (04), and `seedHistory` pins the browser clock to the reference's as-of instant, days earlier. | The reload journey sets the browser clock back to real time after seeding and takes the planned reps from the buttons. |
| I32-7 | F-032, R4-27 | With `offlineFirst`, a query that failed offline pauses its retries, so a read nobody can answer would stay a skeleton. | Network failures are not retried (`queryDefaults`): the error state says the screen is offline at once, and TanStack Query refetches it on reconnect. A 5xx keeps the three retries; a 4xx is not retried, since the same request gets the same answer (I56-1). |
| I32-8 | F-032, 05 | The guard on a start without signal and without a kept `Me`. | Only a request that got no answer falls back to `wtrain.me`; without a copy the guard goes to `login?next=`, which shows `login.offline` while the browser is offline. A server error still stops the navigation as before. |
| I32-9 | F-032, I31-9 | I31-9 left starting a workout offline, and the Workout screen's Edit offline, to F-032. | Non-blocking, unchanged: the Log screen of a workout started offline has no cached reads, and Edit's Save still waits for its writes. Both need screens drawn from the outbox's writes, which no criterion asks for. |
| I32-10 | F-032 | Finish does not refetch `GET /workouts/active`, so the cached answer still names the finished workout until Today is next opened online. | Non-blocking: only a relaunch offline right after finishing online shows that "Resume"; the Log screen then shows the finished workout. |
| I32-11 | F-032, R3-14 | Icon purpose and how the PNGs are made. | `purpose: any` only. `tools/icons/render.mjs` draws `icon.svg` in Chromium with the light tokens and Roboto 500 (Barlow Condensed before F-057), so the SVG holds no raw colour; rerun it when the accent changes. |
| I32-12 | F-032, 05 | Every `ErrorState` shows a failed query, and the offline wording depends on the error. | `ErrorState` takes `error` instead of `message` and words it itself. |

### Implementation (F-041)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I41-1 | F-041, I44-1 | I44-1 left open whether `Dashboard.days_since` follows NS-1 or shows the latest session with a null `last_value`. | It follows NS-1: one row per trained active exercise, read from its latest session that has a value, so `last_value` is never null and the hero, the list and the long-break card agree. 04 now says so. Non-blocking: it differs only for a session with no work sets or a NULL measured field. |
| I41-2 | F-041 | The third criterion compares `suggestion` with `analytics.next_session`, which holds the reference's working names (`exercise`, `total`, `reason` as text) rather than `NextSession`'s. | `TestSuggestion` compares it with `analytics.dashboard.next_session`, which `reference.py` builds from `analytics.next_session` in the `NextSession` shape. |
| I41-3 | F-041 | 03 does not say whether archived exercises get long-break, new-PR or plateau cards. `reference.py` iterates every fixture exercise (none is archived) and orders same-day PRs by catalogue order. | Cards read NS-1's ranking: trained, active exercises only. PRs of the same date keep NS-1's order. On the fixture both give Pistol squat before Plank. |
| I41-4 | F-041, R3-21 | Whether `gaps.event_count` counts this exercise's long gaps or all of them. | All of them, with `aggregate`: the "{count} long breaks so far" copy explains why the pooled aggregate is missing. `events` lists this exercise's. Archived exercises are pooled too, as their history is a fact. |
| I41-5 | F-041, I40-1 | Which workouts the analytics read. | Every workout started at or before `as_of`, including one in progress, as the dashboard reports what was done. Prefill (F-016) still leaves the workout in progress out, because that is the session it plans. |
| I41-6 | F-041 | What `first_run` counts. | `has_exercises`: any exercise, archived ones included. `has_workouts`: any workout started at or before `as_of`. |
| I41-7 | F-041, R3-21 | Field names inside `ExerciseAnalytics`. | As R3-21, with 04's conventions: `local_date` for dates, `prs.events[]` as `{local_date, value, first_session}`, `prs.current` the last event, `weekly[].reps` the sum of session values (seconds for a timed exercise). `{suggestion}` is the shape `NextSuggestion`. 04 lists them. |
| I41-8 | F-041, F-042, R3-17 | 06 had F-041 create `entities/analytics`, though no screen reads it until F-042. R3-17 also says cached reads omit `as_of`, while 06 says every analytics query sends it. | F-042 creates the slice with its first query, and F-043 adds the exercise query. F-042 settles `as_of` against R3-17. 06 now says so. |
| I41-9 | F-041 | `TestAnalyticsLatency` took about 135 ms when GORM scanned the 52 000 set rows. | The set query reads its rows with `Rows()` and a plain `Scan`, giving about 90 ms for each endpoint on this machine. It still goes through GORM, so no raw SQL is involved (rule 7). |

### Implementation (F-042)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I42-1 | F-042, F-043 | Plateau and long-break cards link to the `exercise` route, which F-043 owns. Without it the router cannot resolve the link and Today fails to render. | F-042 registers `/exercises/:id` as a placeholder ("Exercise progress", "Coming soon."), as 05 does for routes ahead of their feature. F-043 replaces the page. |
| I42-2 | F-042, I41-8, I32-2 | I41-8 left `as_of` on cached reads to F-042. | As I32-2: `dashboardQuery` sends the device's `as_of`, its query key leaves it out, and the service worker caches by path. Each visit refetches, as queries are stale at once. |
| I42-3 | F-042 | 05 gives "day" for 1 and "today" for 0 days in "Since last trained" without saying whether 0 keeps its number. | 0 shows only "today"; "0 today" would read oddly. 05 now says so. |
| I42-4 | F-042 | 05 renders a timed hero as `m:ss` followed by "seconds in {n} sets", which reads "2:45 seconds in 3 sets". | Kept as 05 writes it (`today.target_unit_time`). Non-blocking: the owner may prefer "in {n} sets" for a timed target. |
| I42-5 | F-042 | A card's detail line and a checklist row's status word sit inside the link, so they join its accessible name ("Add an exerciseTo do"). | The headline or task is the link's name; the detail or status word is a sibling that the link names with `aria-describedby`. 05 now says so. |
| I42-6 | F-042 | With exercises but no workout, the checklist replaces the hero, so Today has no Start button until the first workout. | "Log your first workout" opens the picker, which starts the workout. `start-workout.spec.ts` now starts there. |
| I42-7 | F-042 | The mockup draws no bar for a week without workouts, but the criterion asks for 12 bars. | Every week has a bar with its `<title>`; an empty week's bar has zero height. 05 gives the titles' copy. |
| I42-8 | F-042, 03 | 03 names `insight.new_pr.detail` as the card's `detail_key`, but its text is the items joined, each as `insight.new_pr.item`. | The catalogue has no `insight.new_pr.detail`; the client builds the line from `params.items`. The dead-key test would reject an unused key. |
| I42-9 | F-042, ADR-0019 | Steiger's `fsd/inconsistent-naming` reads `entities/analytics` as a plural among singular slice names. | The rule is off for `entities/` in `steiger.config.ts`; ADR-0019 notes the exception. |

### Implementation (F-043)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I43-1 | F-043, F-041 | 05's Sessions table has a Sets column, but `ExerciseAnalytics.series` carried no set count, so the client would need one request per workout. | Each series point gains `work_sets`, the session's number of work sets (04, "Shapes"), an additive field; `TestExerciseAnalytics` checks it against `work_sets` of `reference.json`. |
| I43-2 | F-043, 05, 03 | 05 had the Typical change stat read "Needs 4 sessions over 3 weeks", while 03's `MinSessionsTrend` is 6. | 03 wins: "Needs 6 sessions over 3 weeks". 05 is fixed. |
| I43-3 | F-043, 05 | 05 and the mockup wrote the meta line "Both arms", which the domain cannot know (a plank is bilateral too). Without sessions there is no "{n} sessions since {date}". | "Both sides", as the opposite of "Per side"; the count is left out without sessions. `build_mockups.py` and `exercise-progress.html` say "Both sides"; the mockup screenshots were not retaken for one word. |
| I43-4 | F-043, 05 | The criterion asks for the trend note's sentence to equal 03's `copy-trend` line, but the mockup splits it into a sentence and a meta line with the badge and "Based on 13 sessions." | One sentence equal to the line, with the reliability word drawn as its badge (`<i18n-t>`); the meta line explains the badge ("From 10 sessions on, a trend is established." or the mockup's tentative line). |
| I43-5 | F-043, 05 | A grid at steps of 5 draws 15 lines over the plank's 1:30 to 2:40, and the labels collide. | Steps of 5 while the range needs at most six; otherwise the first of 10, 15, 30, 60, 120, 300 or 600 that fits. The fixture's reps keep steps of 5. |
| I43-6 | F-043, 05 | 05 asks for a hover and focus tooltip per dot. Mouse handlers on SVG elements break `vuejs-accessibility/no-static-element-interactions`, and focus shows no native tooltip. | Hover uses each dot's `<title>`; focus draws the same text as `chart__tooltip` from a `focusin` listener on the SVG. Axe accepts the focusable dots inside `role="img"` in the stories and the sweep. |
| I43-7 | F-043, 07 | `progress.spec.ts` opens Pull-up from the exercise list, which linked only to Edit. | Each name in the list links to the `exercise` route; 05, "Exercises", says so. |
| I43-8 | F-043, I15-7 | I15-7 left `StartWorkoutButton` to the second page that starts a workout. | Not built: "Log it now" uses `useStartWorkout` with `AppButton`, as Today does; a button component would only wrap those two. |
| I43-9 | F-043, ADR-0007 | The service worker does not cache `GET /analytics/exercises/{id}`, which ADR-0007 does not list. | Unchanged: offline without a cached answer the screen shows `common.offline_uncached`. Non-blocking: the owner may want the screen offline. |
| I43-10 | F-043, 05 | "Next time" reuses Today's target block, whose label is "Target for today"; the mockup reads "Target". The Change column of a timed exercise has no stated format. | `NextTarget` takes a `label`; the screen passes "Target". A timed change is signed `m:ss` ("+0:10"). |

### Implementation (F-045)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I45-1 | F-045, 05 | 05 says the Workout screen "opens with the summary panel on top" after finishing, and 03 says M-10 shows on the workout detail screen too. Whether a later visit shows it was open. | Every visit shows it: the screen has no way to know it was opened by Finish, and History (F-046) links to the same screen. |
| I45-2 | F-045, 03, 04 | 03 does not say what M-10 gives for a session with no work sets, whose M-01 value is undefined. | `value`, `previous_value`, `delta` and `previous_best` are null and `is_pr` false: nothing is compared. The screen leaves such an exercise out, and the whole panel when none has a value. |
| I45-3 | F-045, 05 | The panel's title, the first-session copy and the timed change had no copy. | "Compared with last time"; a first session reads "{value} reps" with a neutral "First session" badge; a timed change is signed `m:ss` as on Exercise progress (I43-10), now `formatChange` in `shared/lib/units.ts`. |
| I45-4 | F-045, 04 | `WorkoutSummaryReport` carries no measure, which the screen needs to write `m:ss`. | The screen reads it from the workout it already shows: a timed exercise's work sets carry `duration_ms` (I-07). 04 is unchanged. |
| I45-5 | F-045, 07 | `log-session.spec.ts` logged set 2 two under target and corrected set 1 one over, a session of 39, while 07's journey ends on 40, "+1 vs last time" and "New best". | Set 1 is corrected two over, so the corrections cancel and the session totals `next_session`'s 40. Set 2 still takes three taps (two minus, then Log), the 00 metric. |
| I45-6 | F-045, ADR-0007 | Offline, Finish opens the Workout screen while the sets and the PATCH wait in the outbox, and the service worker does not cache the summary. | Non-blocking: the panel shows `common.offline_uncached` and loads when the network returns; it may then miss sets still queued until the next visit. |


### Implementation (F-046)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I46-1 | F-046, 04 | `from` and `to` are local dates, and a workout's local date is the one of its own zone (ADR-0005), so SQL alone cannot filter them. | The service bounds `started_at_ms` by the dates widened by the zone range (14 hours ahead, 12 behind), then checks each workout's own local date while reading rows newest first, until it has `limit` plus one. A page still holds `limit` workouts when the filter skips some. |
| I46-2 | F-046, 05 | 05 gives the empty state only for no workouts at all; with filters set, "No workouts yet." would be wrong. | "No workouts match these filters." without the link to Today. There is no "Clear filters" button: "All exercises" and empty dates do it. |
| I46-3 | F-046, 04 | The query parameters other than `cursor` had no error codes, and an `exercise_id` that is no exercise of the owner was open. | `invalid_format` on `exercise_id`, `from`, `to` and a non-integer `limit`, `out_of_range` on `limit` outside 1 to 200, as field errors of `validation_failed`; a cursor is `bad_request` as 04 says. An unknown exercise matches nothing, so another user's exercise reads as empty, not 404. `from` after `to` is an empty page. |
| I46-4 | F-046, 04 | `WorkoutSummary` carries no measure, which a timed total needs to read `m:ss`. | The screen reads each measure from `GET /exercises?include_archived=true`, which the exercise filter loads anyway; 04 is unchanged. |
| I46-5 | F-046, ADR-0007 | The service worker does not cache `GET /workouts`. | Non-blocking: History offline shows `common.offline_uncached` until it has loaded once online in that page's life; TanStack Query keeps a loaded list while the tab is open. |

### Implementation (F-020)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I20-1 | F-020, 05 | 05 put "Add exercise" in a header menu, which does not exist, while F-020's criterion puts it in the action bar after the last planned set. | The action bar, under "Finish {name}" or "Finish workout" and "Add another set", once the current exercise's plan is logged; the header keeps only "Finish". Answers I17-7. Non-blocking: adding before the plan is done needs "Add another set" first or a header menu later. |
| I20-2 | F-020, 05 | The criterion keeps the chosen exercise in the query string but names no parameter, and says nothing of a correction or "Add another set" open at the switch. | `?exercise=` the workout exercise's id; one the workout does not hold falls back to the latest added. A switch replaces the address (Back does not step through switches) and drops an open correction, "Add another set" and the RIR choice; the rest timer runs on. |
| I20-3 | F-020 | What the picker offers on the Log screen when every exercise is in the workout, and whether it offers archived ones. | Active exercises only, as on Today; "Add exercise" is left out when none remains. |
| I20-4 | F-020, ADR-0007 | Offline, an exercise added or switched to opens only if its prefill and `GET /exercises/{id}` were read before, which ADR-0007's cached reads do not ensure. | While online, the Log screen reads both for every active exercise once per page life (`staleTime: Infinity` on the prefetch), so the service worker and TanStack Query hold them. Non-blocking: `GET /exercises` is not a cached read, so after a reload without signal the picker is empty and an exercise added offline shows without its name until the list loads. |
| I20-5 | F-020, ADR-0007 | A refused `PUT /workout-exercises/{id}` leaves its exercise and sets on screen from the outbox, and its sets fail with 404. | Non-blocking: the sets show "Not saved" with Retry, and the error shows under the action bar; there is no Retry for the workout exercise itself, as no criterion asks for one. |

### Implementation (F-026)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I26-1 | F-026, 02 | 02 said both exports are streamed, but every SQLite transaction here takes the write lock (`_txlock=immediate`), so a snapshot held open while the client downloads would stall every write, the Log screen's included. | The CSV is one `SELECT` streamed row by row, a snapshot by itself. The JSON needs five reads, so it reads them in one short transaction and writes the body after it ends. 02 now says so. Non-blocking: the JSON is held in memory, a few MB for years of training. |
| I26-2 | F-026, 02, 04 | `FullExport` listed `exercises` and `workouts` without their fields, and whether they carry derived values (`session_count`, `session_value`, `local_date`) was open. | Stored rows only, in their integer units, in new shapes `ExportExercise`, `ExportWorkout` and `ExportWorkoutExercise` (04, "Shapes"); sets reuse `SetEntry` and the profile `Profile`. Archived exercises are included. Derived numbers stay with the API that computes them. |
| I26-3 | F-026, 04 | The date in the export file names had no zone. | Today in the owner's profile time zone, the day the owner sees on Today. |
| I26-4 | F-026, 04 | The OpenAPI document gives `GET /export/sets.csv` a `200` without a media type, as it does `GET /openapi.json`: `tools/openapigen` describes only JSON bodies. | Non-blocking: the row in 04 names `text/csv`; teaching the generator other media types can wait for a client that reads the document for them. |
| I26-5 | F-026, 05 | 05 named no way to reach Data and no copy for it. | Settings' header links to it under "Sessions and API tokens"; the copy is in 05's table. Non-blocking: at 320 px the Settings header is 20 px too wide, as it was on main, because `page-header__actions` does not shrink and "Sessions and API tokens" is wider than the space left; a fix belongs in `PageHeader` for every page. |
| I26-6 | F-026, ADR-0007 | Offline, an export link cannot answer. | Non-blocking: the browser's own download shows the failure; the service worker leaves `api/` alone, so it never answers a download with the app shell. |

### Implementation (F-050)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I50-1 | F-050, CLAUDE.md | "Every service method takes `userID`", but a backup is the whole installation (every table, password hashes and sessions included) and cannot be scoped to one user. | `backupsvc` takes no `userID`; the admin scope guards the download and restore is CLI-only. Non-blocking: for review, as it departs from the house rule. |
| I50-2 | F-050, 04, 06 | The time in `wtrain-backup-<yyyymmddThhmmss>.db` had no zone, while the export file names use the owner's zone (I26-3). | UTC, as in every other backup file (01, "Migration and versioning policy"), so `--keep` orders them by name across DST changes and zone edits. |
| I50-3 | F-050, 06 | 06 says restore "refuses while the server holds the database lock", but a WAL database has no lock a server holds on purpose. | SQLite's own shared lock: every open WAL connection keeps it until it closes, so `PRAGMA journal_mode=DELETE` fails with `SQLITE_BUSY` (exit 1) while the server's pool is open, and otherwise folds the WAL into the file before it is moved. No lock file. |
| I50-4 | F-050, 06 | Restore steps did not say what happens if the copy fails half-way. | The backup is copied to a temporary file in the data directory and synced before the current database is moved; the move and the final rename are the only steps after that, and a failed rename puts the old database back. |
| I50-5 | F-050, 06 | Should `wtrain backup` migrate the database first, as `run` and `migrate` do? | No: it runs beside the server from a timer and only copies, so a newer binary on disk cannot migrate a database the running server still uses. It refuses (exit 1) when there is no `wtrain.db`, instead of creating an empty one. |
| I50-6 | F-050 | A server killed while a download is being written leaves its `download-*` directory under `backups/`. | Non-blocking: it is never counted by `--keep` and can be deleted by hand; a sweep at start can come if it is ever seen. |

### Implementation (F-051)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I51-1 | F-051, 06 | 06 says the installer fetches the "latest version" but not how it learns that version, which the tarball's name carries. | `https://github.com/spushjo/wtrain/releases/latest/download/SHA256SUMS`, GitHub's redirect to the newest release's asset, and the tarball's name from its `wtrain_*_linux_<arch>.tar.gz` line. No API call and no parsing of redirects; `--version vX.Y.Z` reads `releases/download/<tag>/` the same way. |
| I51-2 | F-051, 06 | The installer must install `deploy/systemd/`'s units, but it is run as one file and the release artifacts held only the binary. | The Linux tarballs also hold the three units, so they are checksummed with the binary and always match its version; an upgrade replaces them. Non-blocking: local changes to the units belong in drop-ins (`systemctl edit wtrain`), which an upgrade keeps. |
| I51-3 | F-051, 08 | The upgrade criterion needs a pre-migration backup, so the test needs a release whose schema is older than the one under test, and no older release is published yet. | `deploy/install-test.sh` builds it from the parent of the newest commit that added a migration (schema 4 today), with `make dist-stub` instead of the frontend; the CI job checks out the full history. The first install is that release; the release under test is checked after the upgrade, and its `wtrain-backup.service` is started once. |
| I51-4 | F-051, 06 | What a second run without `--upgrade`, or `--upgrade` on a fresh host, does. | Both are refused before anything is downloaded: a first install where `/etc/default/wtrain` exists, an upgrade where it does not. Non-blocking: a first install that fails after writing the env file (for example `admin init` finding an owner in a leftover `/var/lib/wtrain`) is finished with `--upgrade`. |
| I51-5 | F-051, 06 | 06 asks for "the URL" while `wtrain admin init` prints one with 127.0.0.1, which only works on the server. | The installer prints the framed credentials of `admin init` and its own line with the host name (`uname -n`) and 127.0.0.1, `https` when `WTRAIN_TLS_CERT_FILE` is set. |
| I51-6 | F-051 | How hardened the units are. | `NoNewPrivileges=yes` only. Non-blocking: `ProtectSystem=strict` and similar sandboxing need namespaces some container hosts refuse; they can come with a test that runs them. |

### Implementation (F-052)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I52-1 | F-052, 06 | The image runs as uid 65532, but on Linux Docker creates a missing `./data` bind-mount directory owned by root, so `docker compose up` crash-loops on `open /data/wtrain.db: permission denied` (reproduced with Docker's Linux file system). | `docker-compose.yml` starts a one-shot `busybox:1.37.0` service, `data-owner`, that runs `chown 65532:65532 /data`; `wtrain` waits for it to complete. The owner needs no step before `docker compose up`. Non-blocking: the files in `./data` then belong to 65532 (the database 0600), so the host user reads them with `sudo` or copies one out with `docker compose exec wtrain /wtrain backup --out /data/<file>`. The alternative, `user: "<uid>:<gid>"` with a `./data` the owner creates first, keeps host ownership but needs that step and the right ids. |
| I52-2 | F-052, 06 | "Its size is under 30 MB" does not say which size. With Docker 29's containerd store, inspect reports 46.8 MB of disk use (compressed and unpacked copies together), the download is 11.9 MB, and the unpacked file system is 32.5 MB, of which the stripped binary is 29.4 MB (mostly the pure-Go SQLite driver and the standard library). | The gzip-compressed image as `docker save` writes it, which is what `docker pull` downloads and registries show, and is the same with either image store: 11.9 MB today. `make docker` prints the unpacked size too. For the reviewer: under 30 MB unpacked would need a smaller binary (dropping a dependency, or UPX, which slows starts and trips scanners). |
| I52-3 | F-052 | The `HEALTHCHECK` has Docker's default 30 s interval, so a new container reports healthy after about 30 s. | Kept: 06 names the health check without timing, and `docker compose up --wait` in the test allows 120 s. Non-blocking: `--start-period` and `--start-interval` can shorten it if an owner asks. |
| I52-4 | F-052 | `docker-compose.yml` names `ghcr.io/spushjo/wtrain:latest`, which exists only after the first release pushes it. | Kept: the release job pushes `:<version>` and `:latest`; the test runs the file with the image under test through an override, so it never pulls. |

### Implementation (F-054)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I54-1 | F-054, 06 | 06's chain put Recover before AccessLog, so a panic unwound through AccessLog before Recover wrote the 500, and the request had no access line, against "one access log line per request". | AccessLog runs before Recover; 06's diagram now shows that order. |
| I54-2 | F-054, 06 | F-054 names `X-Frame-Options: DENY`, 06 did not; 06 names `Permissions-Policy`, F-054 did not. 06 did not say where the nonce goes. | Both headers are sent and 06 lists both; the nonce is a `'nonce-…'` source in `script-src`, and every `<script` of `index.html` carries it. |
| I54-3 | F-054 | The service worker precaches `index.html` with its headers, so offline and installed launches reuse the nonce of the response it cached until the next release. | Kept: header and body stay matched, so the theme script runs offline. Non-blocking: the nonce guards against injected markup, and the shell has no server-rendered input to inject into. |
| I54-4 | F-054, 06 | Whether HSTS is sent behind a TLS-terminating proxy, as `WTRAIN_COOKIE_SECURE=auto` does for cookies. | No: 06 says "when serving TLS", so only when the binary serves TLS itself. A proxy that terminates TLS sets its own HSTS. |
| I54-5 | F-054, 06 | What `route` is when no registry route matched. | Empty: the SPA fallback, files and unknown paths have no template, and the raw path may hold ids. |
| I54-6 | F-054 | Whether a client's `X-Request-ID` is kept. | No: every request gets a new UUIDv7, so the id in a log line is always the server's own. |
| I54-7 | F-054, 06 | 06's CSP had `base-uri 'none'`, which makes the browser ignore the `<base href="{base}">` that 06 has the server write into `index.html`; under it the app loaded nothing (seen with `bin/wtrain` in Chromium: "Setting the document's base URI … violates … base-uri 'none'"). | `base-uri 'self'`: the base path works, and an injected `<base>` still cannot point at another origin. 06 is fixed. |

### Implementation (F-053)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I53-1 | F-053, 06 | The criterion's `http://<host>:8484/k3d9x2qv/` does not say what `<host>` is for `WTRAIN_LISTEN=:8484`. | The host name (`os.Hostname`), for `:port`, `0.0.0.0` and `::`, the same name `install.sh` prints with `uname -n` (I51-5); a listener bound to one address prints that address. `admin init` and the first start keep printing 127.0.0.1, which works on the server itself. Non-blocking: in a container the host name is the container's (`docker compose exec wtrain /wtrain admin url` printed `http://dee819bd9186:8484/k3d9x2qv/`), so with Docker the owner puts the Docker host's name in its place. |
| I53-2 | F-053, 06 | Whether `admin reset-password` also revokes API tokens. | No: 06 names sessions only, and a token is revoked on its own in Settings or by its expiry. For the reviewer: revoking every token on a reset is a one-line change if a forgotten password should also be treated as a leak. |
| I53-3 | F-053, 06 | Whether `admin reset-password` needs the server stopped, as `restore` does. | No: it writes through SQLite like the server (WAL, `busy_timeout`), and the server finds a deleted session at its next request and answers 401. Checked against `bin/wtrain` with the server running (see the pull request). |
| I53-4 | F-053 | `TestUnknownCommandExits2` (F-003) and the second-`admin init` check of `TestAdminInit` (F-008) cover what F-053's `TestCLI` names. | Both moved into `TestCLI`: `unknown_command_exits_2` now also runs `admin nope` and `admin` and wants the usage with every admin command; `admin_init_with_an_owner_exits_1_and_changes_nothing` compares the owner's row and sessions before and after. |

### Release cleanup (chore/release-cleanup)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| IRC-1 | F-001, F-053 | Their `tests_first` name `main_test.go`; the CLI tests moved to `tests/cli/cli_test.go` and call `internal/cli.Run`. Agents may change only `passes` in the backlog. | The test names are unchanged; read the paths as `tests/cli/`. For the reviewer: correct the paths in the backlog. |
| IRC-2 | F-017 | Its `tests_first` `TestSeedHistory/writes_the_whole_fixture` and `seed.spec.ts` are deleted: they tested the seeding helpers. | F-017 stays passing. A wrong fixture write fails the analytics API tests against `reference.json` and the seeded journeys. |
| IRC-3 | none | Code Review for Claude Code reads a `REVIEW.md` at the repository root, but it lives in `.claude/REVIEW.md`. | Resolved: the owner keeps agent files out of the root, so `.claude/CLAUDE.md` tells every review to read `.claude/REVIEW.md` first. A managed review on GitHub would not apply it. |
| IRC-4 | many | ADR-0022 moved every Go test to `tests/` and deleted the service, pure-package, database-runner and Vitest unit and component tests, so many `tests_first` paths and names (layers `go-unit`, `go-service`, `fuzz`, `vue-unit`, `vue-component`; e.g. F-012's fuzz target, F-015's `TestSchema`, F-055's `TestMigrate/upgrades_every_fixture`) no longer exist. | Passing features stay passing: their behaviour is covered at the API, CLI, migration, analytics-oracle or journey layer (07's invariant table). An open feature writes its `tests_first` at the nearest black-box layer under the same name and says so in its PR. For the reviewer: rewrite the backlog's `tests_first` to the layers 07 now lists. |
| IRC-5 | none | Claude Code loads `./CLAUDE.md` or `./.claude/CLAUDE.md` on its own, and the guide was in `.github/claude/`. | Resolved: every agent file moved to `.claude/`. |
| IRC-6 | F-055 | A criterion asks to review mutation survivors in `internal/analytics` and `workoutsvc`, but the planned `mutation` job, was dropped by ADR-0022: it mutated a package and ran that package's own tests, and none remain. | Non-blocking: F-055 skips that part of the criterion. For the reviewer: remove it from the backlog. |
| IRC-7 | F-007 | The dead-key test (`keys.test.ts`) was deleted with the Vitest unit tests, so nothing fails on an unused or missing translation key. | A missing key shows its raw name in a journey or story; an unused key is a review finding. Non-blocking: an ESLint rule could restore the check. |
| IRC-8 | F-012 | `FuzzNormalizeKey` was deleted, so the Cherokee fold of I12-2 is no longer re-checked. | The duplicate-name API tests cover the normalization the owner sees. Non-blocking. |

### Implementation (F-055)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I55-1 | F-055, ADR-0004, 01 | ADR-0004 and 01 keep one fixture per released schema version (`v<N>.db`, which would make the 1.0 fixture `v5.db`), while 09 and F-055 name it `v1.db`, made by `make fixture-db VERSION=1`. | The backlog's `v1.db`: the upgrade test reads the schema version from the file, so the name is only a label. For the reviewer: say whether `N` is the release's major version or the schema version, and align ADR-0004, 01 and 08. |
| I55-2 | F-055 | Its `tests_first` names `internal/database/migrate_test.go`, deleted by ADR-0022 (IRC-4). | The test is `TestMigrate/upgrades_every_fixture` in `tests/migrations/upgrade_test.go`; `TestUpgrade` became `TestMigrate`, so F-001's `TestMigrate/empty_database_reaches_latest` exists again, and `make migration-test` runs it. |
| I55-3 | F-055, 07, 09 | 07 and 09 build each intermediate schema in the upgrade test only "until v1.0.0" commits a fixture. | The four `from_v<N>_with_an_owner` cases are gone: no owner's database is at schema 1 to 4. `v1.db` (schema 5) guards every later migration. |
| I55-4 | F-055 | The mutation part of the first criterion has no job to run (IRC-6). | Skipped, as IRC-6 says. The rest of the criterion, `make verify` and the nightly jobs (`vulncheck`, `audit-fe`, `a11y`, `install-test`), ran locally; results in the pull request. |
| I55-5 | F-055 | `seed` replays history through the services with `time.Now`, so `v1.db`'s `created_at_ms` and `updated_at_ms` and the owner's password hash differ between runs. | Kept: the fixture is made once and never rewritten (`fixture-db` refuses an existing file), and nothing reads those values. |

### Implementation (F-056)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I56-1 | F-031, F-017 | The Log screen can vanish when the connection drops. `LogPage.vue` shows `ErrorState` when any of its four queries `isError`, even with cached data, and a `GET /profile` refetch that fails as the network goes sets that. `log-offline.spec.ts` fails on it now and then (1 of 12 repeats). | Fixed on every page in `fix/keep-loaded-content`: the error shows only when a query has no data or the server answers 404, and the connection banner says when a refresh got no answer or the session ended. `shell.spec.ts` guards it. |
| I56-2 | F-042, F-043, F-057 | The owner dropped "Show as table" and asked for better charts with a tooltip. The owner then wanted the weekly chart to look like the session totals. Acceptance criteria of F-042 and F-043 still ask for the table, 12 bars with the last outlined, the shaded break and the end label, and agents may change only `passes` in the backlog. | 05, "Charts", wins over those criteria. F-057 (part 5) removed the toggle, its keys and its steps in `today.spec.ts` and `progress.spec.ts`; they test the readout by pointer and keyboard instead. The "Sessions" table stays: it is a list of its own, with sets and changes the chart does not show. |
| I56-3 | F-042, F-043, I43-6, R3-32 | I43-6 (native titles and a focus tooltip per dot) and R3-32 ("Show as table" as a button) describe the old charts. | Replaced by 05, "Charts", which F-057 (part 5) built. So are R3-25 (bars) and the single sentence of I43-4: the trend note has two lines, as in the mockup, with the same words as 03's `copy-trend`. |
| I56-4 | F-005, F-057 | The app ignores `prefers-reduced-motion`: the rule in `app/styles/base.css` is in the base layer, so a component's own transition wins. In the built app a button still changes in 150 ms. | Fixed in F-057's first part with the mockups' `base.css`; `smoke.spec.ts` guards it. |
| I56-5 | F-012, F-057 | 05, "Exercise form", locks "How is it done?" and "What do you count?" once an exercise has sets, with the hint "Can't change once you have logged sets." The app does neither: the string is not in `en-US.json`, and the refusal comes only from the server on save. | Fixed in `fix/lock-exercise-measure`, with the mockup `exercise-form-edit.html`. The form locks both when `session_count` is above 0. An exercise with only warm-up sets, which the app cannot log, stays open and the server refuses the change on save. |
| I56-6 | F-011, I11-1 | No feature shows a `toast`; confirmations use `form-message`. | Removed from 05 and `dtf-map.json`. A feature that needs one adds it again after DTF's Alert. |

### Implementation (F-057)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| I57-1 | F-010, F-057 | The approved `security` mockup cuts a session's browser name after two lines. On a phone, Chrome and Edge on one computer then read the same, because only the end of a user agent tells them apart. | The owner chose the short name on 2026-12-25: "Edge on Windows", read from the user agent in `pages/security/model/browserName.ts`. The API still sends the user agent as stored. Fixed in `fix/session-names`; `security.spec.ts` guards it. |
| I57-2 | F-018, F-057 | The rest timer can be out of sight while the owner rests. It follows the controls, as in the approved mockup, and on a phone the action bar covers it: with set 2 of Pull-up open, in Safari on an iPhone 15 (393 x 659) none of its 98 px show, in the installed app (393 x 759) 35 px, on a Pixel 7 (412 x 839) all. The old mockup left out "Added load", which pushes it down by 68 px. | The owner chose the timer as the top row of the action bar, 48 px high, at every width. The bar is then 120 px high instead of 64, so the page scrolls the stepper clear of it when the rest appears, and on a phone held sideways the timer sits beside the button. |
| I57-3 | F-057, 05 | With the browser's text size at 150 % and a 320 px window, or at 200 % and 375 px, the Log screen's steppers are wider than the screen and "+" is partly or wholly outside it, although 05, "Accessibility" asks for text that resizes to 200 % without loss. The page zoom, which reflows the page, is not affected. | Non-blocking: let the stepper's value shrink or wrap in part 6's final sweep. |
| I57-4 | F-032, F-042, ADR-0007 | Opened without a connection and without an open workout, Today says "this hasn't been loaded before", although the service worker holds its dashboard. The missing read is `GET /exercises`, which Today needs for the measures and the picker and which ADR-0007 does not list. | Decided by the owner: the list of active exercises is cached too (ADR-0007), so the owner sees what to train. Starting that workout offline stays I32-9; "Start" says it needs a connection instead of waiting with a spinner, and Today says which day kept numbers are from. |
| I57-5 | F-042, F-043 | Short dates have no year. After a year of training, "Jan 15" in the chart, the "Sessions" table or "since Jan 15" can be either year. | Decided by the owner: a short date that is not of the current year carries it ("Jan 15, 2025"). Dates in "Since last trained", the new bests and the weekly chart stay short, because each is recent or stands beside its days. The chart's month labels name the year once the history is longer than twelve months. |
