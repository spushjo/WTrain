# Open questions

Summary: questions only the owner can answer, ranked by how much a wrong guess would cost, each with the default adopted in `assumptions.md` and what changes under each answer. The last section holds non-blocking leftovers from the spec review.
Read this when: you are about to make a decision that looks like product scope or data meaning, or the owner has answered one of these and you need to know what to change.

An implementing agent never answers these itself. If a feature cannot be finished without an answer, it records a blocker as described in `docs/agent/SESSION_PROMPT.md` and moves to the next eligible feature.

## The batch for the owner

These five were prepared as one batch, in this order, for the owner to answer. Until they answer, the defaults hold.

| Rank | Question | Default (assumption) | If the answer differs | Cost of a wrong guess |
| --- | --- | --- | --- | --- |
| 1 | What does "Result" mean: total reps across all sets, reps in the best set, or reps in each set? | Total across sets (A-01). | `best_set`: progress per set looks about 5 times larger and every per-set prefill changes. `per_set`: volume is 5 times larger. Run F-024 "reinterpret imported history"; no code change. | High impact on every number shown, low cost to correct because the original rows are preserved and reinterpretation is one action. |
| 2 | Must logging work with no connection at the gym? | Yes: outbox plus installable PWA (A-04, ADR-0007). | If no, drop F-031 and F-032 (about two sessions of work saved). | Medium: building it unnecessarily costs two sessions; not building it when needed loses sets mid-workout, which destroys trust. |
| 3 | Who uses the platform: only you, a household, or a coach with athletes? | Only the owner (A-03). | Household: add user management (one milestone). Coach: add a sharing model and athlete switcher (larger). Both are additive because of invariant I-01. | Medium. |
| 4 | For pistol squats, is the number per leg or both legs together? | Per leg (A-02). | Reinterpret with `unilateral_counting = both_sides_total`. | Low. |
| 5 | Which time zone were the timestamps typed in? | UTC+3, `Europe/Istanbul` (A-05). | Delete the import batch and import again with the right zone. Only the hour shifts; with UTC+3 no workout crosses midnight, but another zone might move a workout to a different local date. | Low. |

## Further questions, ranked by cost

| Rank | Question | Default | If the answer differs | Cost |
| --- | --- | --- | --- | --- |
| 6 | Is "train the least-recently-trained exercise next" the intended program, or is there a fixed order or a weekly schedule? | Least recently trained (A-10). | Replace `analytics.PickNextExercise`; the dashboard card copy changes. | Low. |
| 7 | Is "+1 rep on the session total" an acceptable progression rule? | Yes (A-15). | Replace `analytics.NextTarget`; golden expectations regenerate from the reference script. | Low. |
| 8 | Metric or imperial for display? | Metric (A-08). | Profile setting. | None. |
| 9 | Will the owner terminate TLS in a reverse proxy, or should WTrain serve TLS itself? | Both supported via `WTRAIN_TLS_CERT_FILE` / `WTRAIN_TLS_KEY_FILE` (06-architecture.md). | Nothing. | None. |
| 10 | Is a weekly workout target (for example 3 per week) wanted for consistency, or only the comparison with the previous four weeks? | Comparison only; no target setting (no speculative knobs). | Add one profile field and a line on the consistency card. | Low. |
| 11 | Must WTrain run against a PostgreSQL server (for example a managed database you already operate), or is one SQLite file on the host enough? | One SQLite file (ADR-0003, ADR-0016). Milestone M6 (F-060, F-061) stays unscheduled until the answer is yes. | Build M6: a PostgreSQL dialect behind the same GORM services, migrations in both dialects, and a copy command. | None now; about three sessions if wanted later. |

## Non-blocking leftovers from the spec review

Leftovers from the fresh-context reviewer runs are listed here with the round they came from. None of them blocks a feature; each names the default an implementing agent should follow.

<!-- reviewer leftovers are appended below this line -->

### Round 1 (features F-017, F-042, F-022)

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| R1-2 | F-017 | Which `completed_at` a correction of an already logged set sends. | Resend the original `completed_at`, so rest times stay stable and an unchanged correction is a true 200 no-op. |
| R1-3 | F-017 | Shape and file of the 5 000-workout fixture for `TestPutSetLatency`. | Reuse F-040's synthetic generator (3 exercises, one workout exercise each, 5 sets per workout exercise); the benchmarks live in `internal/web/controller/sets_latency_test.go`. |
| R1-4 | F-017 | The stepper's `aria-valuetext` key and its upper bound. | Key `log.stepper_valuetext`, plural `1 rep \| {n} reps`; End jumps to 1000, the mockup's `aria-valuemax`. |
| R1-5 | F-017 | Which set is current after an earlier one is corrected. | The first unlogged set; the remaining targets stay as prefilled. |
| R1-7 | F-042 | Copy without a listed key: the "next" badge, "today/day/days", "Done/To do", the weekly table headers, "Week of {date}", the consistency detail line and bar titles. | Name them `today.<element>` as 05-ux-and-design.md does for the screen, pluralise with vue-i18n's `\|` form, and add them in the commit that uses them. |
| R1-8 | F-042 | Which fields a `weekly` entry carries. | The generated `Dashboard` type from F-041 (`week`, `monday`, `workouts`, `complete`); "Week of Dec 7" formats `monday`. |
| R1-9 | F-042 | Order of since-list rows with equal `days`. | NS-1's tie-break order, as 04-api.md's `Dashboard` row states. |
| R1-11 | F-022 | The E-07 error envelope. | `validation_failed` with `fields[0] = {field: "options.alias_map", code: "E-07", params: {name: <raw name as first written>}}`. |
| R1-12 | F-022 | How the test makes the 20th workout insert fail. | A SQLite trigger created in the test database that raises on the 20th `workout` insert; no production hook. |
| R1-14 | F-022 | The second commit of the same file. | It uses a fresh preview's `plan_sha256`; `alias_map` entries for names that now resolve through stored aliases are ignored (R-04 order). |
| R1-15 | F-022 | `import_row.message_code` holds one code, but a row can carry both W-03 and W-06. | Store the first in the warning table's order. |
| R1-17 | F-022 | The file for `TestImportLatency`. | `internal/service/importsvc/commit_test.go`. |

Round 1's other findings were fixed in the spec: the migration order (09-implementation-plan.md, "The walking skeleton"), the field error codes (04-api.md), `last_value` and the insight shapes (04, 03, 05), the in-memory outbox in F-015 (ADR-0007), 12 weekly bars and `raw_cells` in `reference.json`, `set_count` on `PUT`, E-02 versus 413, and the `UTC` default for `user.time_zone`.

### Round 2 (features F-022, F-017, F-042, F-031)

Round 2 found four blocking gaps, now fixed: the outbox's failure rule (ADR-0007 now fails only the rejected entry and pauses on 401 or `csrf_failed`); the offline reload, which moved to F-032 together with the router guard's `localStorage` fallback (05-ux-and-design.md); the missing `Dashboard` oracle (`analytics.dashboard` in `reference.json`); and F-021's duplicate criterion, which moved to F-022. Its insight placeholders now use the `InsightParams` names. The remaining items take these defaults.

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| R2-1 | F-022 | The owner's profile defaults to `UTC`, the reference to `Europe/Istanbul`. | Golden and handler tests set `options.time_zone = "Europe/Istanbul"` explicitly. |
| R2-2 | F-022 | `import.counts` key names differ from `ImportResult.created`. | The test maps them explicitly: `exercise_aliases` → `aliases`, `set_entries (result_basis=total)` → `set_entries`. |
| R2-3 | F-022 | Order of the checks at commit. | Recompute the plan and compare `plan_sha256` first (409), then validate `alias_map` (E-07, 400). |
| R2-4 | F-022 | Who generates ids of imported rows. | `importsvc` calls `uuidv7.New()`; "client-generated" in 01 applies to rows written through `PUT` (ADR-0008). |
| R2-5 | F-022 | Name of the migration file. | One next-numbered `NNNN_workouts_and_imports.go` with all five tables, every CHECK, UNIQUE and FK from 01. |
| R2-6 | F-022, F-023 | `api.field.<code>` (04) versus `import.error.<code>` (02) for E-codes. | F-022 adds no keys; F-023 renders import field errors through `import.error.<code>`. |
| R2-7 | F-022 | A helper to create the owner row in service tests. | `dbtest.CreateUser(t, db, tz)` if F-008 did not add one. |
| R2-8 | F-017 | The three assertions of `TestPutSet/set_count_above_one_only_from_import`. | A manual set is stored with 1; a replace of an imported aggregate keeps its count; a body with `set_count` is 400 `unknown_field`. |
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
| R2-22 | F-042 | Insight icons. | Inline SVG copied from `docs/mockups/dashboard.html`, `aria-hidden`. |

### Round 3 (features F-021, F-031, F-032, F-041, F-042)

Round 3 confirmed the round 2 fixes and found four blocking gaps, now fixed. The alias resolution kinds and the `suggestion` shape are now defined (04-api.md, `ImportPreview`; R-04). The endpoint tables now have a Feature column, and `TestRouteRegistryContract` requires only rows of passing features (04-api.md, ADR-0015). The latency tests are split between F-040, F-041 and F-044. The service worker now caches the active workout and the dashboard (ADR-0007, A-04).

Fixing the second gap added a `speccheck` rule: a feature that uses an endpoint must be the feature that creates it, or depend on it. That rule found four more forward references, also fixed: F-010's scope example, F-024's analytics read, F-025's workout delete, and F-011's missing dependency on F-009. A fifth, F-006's authenticated OpenAPI read before F-008, was fixed by moving the 401 case to F-008.

| Item | Feature | Gap | Default to follow |
| --- | --- | --- | --- |
| R3-1 | F-021 | Body limit for the multipart import routes. | `Route` gets an optional `BodyLimit`; the two import routes set 5 MiB, every other route keeps 1 MiB; 413 carries `fields: []`. |
| R3-2 | F-021 | Input of `plan_sha256`. | SHA-256 of canonical JSON of `{file_sha256, mapping_version, options with defaults filled and exclude_rows sorted, per-name resolution, per-row status, codes and started_at_ms}`. |
| R3-3 | F-021 | `ignored_cells[].kind` and `raw`, and W-05's params. | `kind` is `formula` or `value`, `raw` follows R-02 (no leading `=`); W-05 has `row_number: null`, `params: {count, cell}` with the first cell in sheet order. |
| R3-4 | F-021 | The E-03 and 415 envelopes. | E-03: `fields[0] = {field: "file", code: "E-03", params: {missing: [...]}}`; 415 carries `fields[0].code = E-01`. |
| R3-5 | F-021 | Keys it adds. | `api.field.E-01`, `E-02`, `E-03`, `E-09`, `E-10` with 02's copy, and `api.error.import_invalid`, `payload_too_large`, `unsupported_media_type` written in 02's tone. |
| R3-6 | F-021 | `rows[]` formats and missing `options`. | `local_time` as `YYYY-MM-DD HH:MM:SS.mmm`; `sets` and `result` null on an error row; `header_map` maps field to column letter; missing `options` means every default with the profile time zone. |
| R3-7 | F-031 | A "reactive status" in `src/lib`, which may not import Vue. | `createOutbox({dbName, fetch})` plus a default instance with `subscribe()` and `getStatus()`; a Pinia store wraps it. |
| R3-8 | F-031 | Failure styling. | Add `connection-banner--failed`, `set-list__item--failed` (negative token) and `set-list__action` to 05's block table in the same pull request. |
| R3-9 | F-031 | Copy for the re-login banner of ADR-0007. | Key `sync.reauth`: "Signed out — log in again to sync {n} sets. Nothing is lost.", linking to `login?next=`. |
| R3-10 | F-031 | When "Syncing" shows. | Only while replaying after an offline period or a network error, never after an ordinary online write. |
| R3-11 | F-031 | Tests for the lost-response criterion and the 401 pause. | `log-offline.spec.ts` uses `route.fetch()` then `route.abort()` on the first attempt and asserts one set; `outbox.test.ts` gets a case for the 401 pause. |
| R3-12 | F-031 | A correction queued while the first `PUT` of the same id is pending. | Keep both entries in order; no coalescing. |
| R3-13 | F-032 | Manifest theme colour without a raw colour outside `tokens.css`. | `vite.config.ts` reads the light `--wt-accent` from `tokens.css` at build time. |
| R3-14 | F-032 | App icons. | One SVG source (accent square, "W" in Barlow Condensed) and committed 192 and 512 px PNGs. |
| R3-15 | F-032 | Workbox packages. | Pin `workbox-precaching`, `workbox-routing`, `workbox-strategies`, `workbox-core` and `workbox-window` at one exact version and list them in 06, "Pinned versions". |
| R3-16 | F-032 | Where `routes.test.ts` runs. | Route matching is a pure function in `src/sw/routes.ts`; add `src/sw` to the Vitest `unit` project. |
| R3-17 | F-032 | Cache keys. | The service worker matches by path pattern; the client omits `as_of` on cached reads; the navigation fallback excludes `api/` and `healthz`. |
| R3-18 | F-032 | Copy for the login screen's offline message. | `login.offline`: "You're offline. Connect to the internet to log in." |
| R3-19 | F-032 | Registration and updates. | `injectRegister: null`; register from `main.ts` through `workbox-window` with `scope: basePath`; send skip-waiting only with no active workout and off the `log` route. |
| R3-20 | F-041 | `is_pr` on an exercise's first session. | False: the baseline is never celebrated (M-02), so 7 points are PRs, as the mockup draws. |
| R3-21 | F-041 | Inner shapes of `ExerciseAnalytics`. | Mirror `reference.json` keys: `prs {events, current}`, `gaps {events, event_count, aggregate}`, `weekly` of 12 `{week, monday, reps, sets, load_volume_g}`, `days_since` integer or null, `plateau.since_local_date` the last PR date on a plateau, `next_target` null without sessions. |
| R3-22 | F-041 | Malformed `as_of`. | 400 `bad_request` with `fields: []`, as the criterion says. |
| R3-23 | F-041 | Building the test data and comparing. | Import the snapshot through `importsvc` with `Europe/Istanbul` and the A-13 names; map names to keys from `analytics.exercises[*].name`; replace ids in `link.params.id` too; compare decoded JSON. |
| R3-24 | F-041 | Is the new-PR window "≤ 14" or "< 14" days? | ≤ 14, as `reference.py` computes. |
| R3-25 | F-042 | Zero-workout weeks in the bar chart. | 12 bar elements, zero height for empty weeks, each with a `<title>`; 05 wins over the mockup. |
| R3-26 | F-042 | The `AllComplete` story. | A fixture whose 12 weeks are all complete, to show the no-outline branch. |
| R3-27 | F-042 | The checklist links to the `import` route of F-023, which is not a dependency. | F-023 precedes F-042 in the list; stop BLOCKED if it is not merged. |
| R3-28 | F-042 | Keys that arrive only as API values (`insight.*`, `ns.reason.*`) and the dead-key test. | Reference them in typed literal maps keyed by the generated enums. |
| R3-29 | F-042 | Copy of `insight.new_pr.detail`. | `"{items}"`, with `items` built from `insight.new_pr.item` joined with ", ". |
| R3-30 | F-042 | Calendar dates (`YYYY-MM-DD`) formatted "in the profile time zone" would shift west of UTC. | Add `formatLocalDate(ymd)` to `format.ts`, which formats a calendar date without a zone conversion. |
| R3-31 | F-042 | The reference fixture's ids (`"bar-dip"`) and generated Zod schemas. | Response ids are plain strings in the generated schemas; the UUID format is checked on request shapes only. |
| R3-32 | F-042 | Small markup and copy points. | "Show as table" is a `<button class="panel__link">`; `today.target_unit` uses `{sets}`; `today.days_since_meta` is pluralised; F-042 updates F-009's `first-run.spec.ts` checklist assertions. |

### Round 4 (features F-001, F-008, F-023, F-021, F-032)

Round 4 confirmed the round 3 fixes and found four blocking gaps. Three are fixed in the spec: F-008's token test moved to F-010; F-023 and F-019 no longer assert on History, which F-046 builds and now tests against `import.counts.workouts`; and `alias_map.create` entries sharing a `name_key` make one exercise (R-04, F-022), replacing the "Same as…" control. The fourth is operational: `main` holds only the initial commit, so the specification branch must be merged into `main` before session one (docs/agent/SESSION_PROMPT.md, "Notes for whoever starts the sessions").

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
| R4-17 | F-008 | Frontend plumbing. | F-008 creates `src/api/client.ts` (CSRF header from `Me`), the TanStack Query setup and the router guard. |
| R4-18 | F-021 | `measure` and `load_mode` of the built-in suggestions. | `reps` and `bodyweight`; laterality as in A-13. |
| R4-19 | F-021 | Suggestions when a canonical exercise already exists, and Levenshtein ties. | Propose the existing exercise's id; ties go to the smaller distance, then `name_key`; "create as written" uses the trimmed raw name, bilateral, reps, bodyweight. |
| R4-20 | F-021 | An `alias_map.exercise_id` that is unknown or another user's. | Treated as unchosen: `suggested` in the preview, E-07 at commit. |
| R4-21 | F-021 | Order of `ignored_cells`. | Sheet order (G1, G2); tests compare with `reference.json` as a set. |
| R4-22 | F-023 | Who creates the Data screen. | F-023 creates `DataView` with the import entry and the batch list; F-026 and F-050 add to it. |
| R4-23 | F-023 | The worked effects ("5 × 18 = 90 reps"). | A pure `src/lib/importEffect.ts` from `rows[0]`, asserted with `import.rows[0]` of `reference.json`; the best-set answer reads "Result is the best set (the best of 5 sets had 18 reps)". |
| R4-24 | F-023 | Row error values and batch types. | `value` from `raw_cells[header_map[field]].v`; `ImportRow.raw_cells` is the stored string; the rows cursor is base64url of `{"n": row_number}`; batch copy keys `import_batch.*`. |
| R4-25 | F-023 | Blocks it introduces. | `DataTable.vue` and the blocks `file-drop`, `option-question`, `alias-resolver`, added to 05's table in the same pull request; E- and W-codes through typed maps (R3-28). |
| R4-26 | F-032 | The exercise definition on an offline Log screen. | If `LogView` reads `GET /api/v1/exercises/{id}`, add it to ADR-0007's cached list in F-032's pull request. |
| R4-27 | F-032 | TanStack Query pauses offline queries by default. | `networkMode: 'offlineFirst'`; a network error renders `common.offline_uncached`. |
| R4-28 | F-032 | MIME type of the manifest. | The SPA handler serves `.webmanifest` as `application/manifest+json`. |
| R4-29 | tooling | `speccheck` matches endpoints only, so a criterion can still name a screen its dependencies lack. | Reviewers check screen names against 05's route table and its feature column. |

### Round 5 (features F-010, F-012, F-019, F-046, F-022)

Round 5 confirmed the round 4 fixes and found four blocking gaps, all fixed:

- The laterality lock and the exercise session counts moved from F-012 to F-022, the first feature that writes sets.
- The Exercises empty state's import link moved to F-023, which creates the `import` route.
- `Workout` gained `import_origin` for F-019's "Imported from … row {n}".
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
| R5-11 | F-012 | Duplicate-name 409 details. | `conflict` with `fields: [{field: "name", code: "not_unique"}]`, shown as `exercise_form.name_taken`; a name equal to an alias key is the same 409. |
| R5-12 | F-012 | List order, `load_mode` and navigation. | Sorted by `name_key` then `id`; `load_mode` may change with history; rows link nowhere until F-013 or F-043; after create go to `exercises`; keys under `exercises.*` and `exercise_form.*`. |
| R5-13 | F-012 | `AppDialog`. | Created with its stories in F-012, as 05's block table says. |
| R5-14 | F-019 | Edit controls. | Bodyweight is a decimal text input in profile units through `units.ts`; notes use a new `text-input--multiline`; the start time is a `datetime-local` read in the workout's zone; set edits go through the outbox. |
| R5-15 | F-019 | Keys and browser proof. | `workout.imported_from`, `workout.aggregate` (plural), `workout.delete_confirm`, `workout.edit`, `workout.delete`; `frontend/e2e/workout.spec.ts`. |
| R5-16 | F-046 | Summary values and month headings. | `set_count` is the sum over work rows; a null `session_value` shows "—"; in-progress workouts are listed; months from `local_date` through a zone-free `formatMonth(ymd)`. |
| R5-17 | F-046 | Query errors. | Bad cursor: 400 `bad_request`; `limit` outside 1–200: `out_of_range`; malformed filter values: `invalid_format`; another user's `exercise_id` or `from > to`: an empty list. |
| R5-18 | F-046 | Filtering by local date without a stored local date. | Query a `started_at_ms` window widened by 14 h on each side, filter on the derived `local_date`, and read on until `limit + 1` rows match. |
| R5-19 | F-046 | Browser proof and setup. | `frontend/e2e/history.spec.ts` imports the snapshot through the API with `Europe/Istanbul` and the A-13 `alias_map`. |
| R5-20 | F-046 | Filters, copy and blocks. | The exercise select uses `include_archived=true`; two `type="date"` inputs; keys under `history.*`; `workout-list` elements added to 05. |
| R5-21 | F-022 | Which `create` entry wins. | The exercise's name comes from the raw name first seen in the file; "the later raw name" of an E-07 is the one first seen later; a `create` whose key equals an existing exercise or alias is E-07, never a 500. |

### Sweep (all 44 features, dependency and contradiction check)

The five rounds kept finding the same kind of gap: a criterion that needs a table, screen, endpoint or command from a feature it does not depend on. So one more reviewer checked every feature for that kind only, plus unsourced values, colliding tests and contradictions. It found 14 items, all fixed:

- Missing dependencies were added to F-014 (now ordered after F-022), F-024, F-025, F-026, F-043, F-045, F-046, F-050 and F-055. F-055 now depends, directly or transitively, on every earlier feature.
- `wtrain healthcheck` moved from F-053 to F-001, because the Docker image, CI and the installer use it from M0.
- `today`, `history` and `exercises` get placeholder views from F-008 and F-011 (05-ux-and-design.md, "Information architecture"), so early navigation has real routes.
- `first-run.spec.ts` ends on Today in F-009, and F-042 extends it to the checklist.
- F-009 no longer asserts a display in lb before `units.ts` exists.
- F-027's rounding now follows 01's one decimal place for both kg and lb.

### Confirmation sweep (all 44 features)

The confirmation sweep found that every fix of the first sweep holds, and six more items, all fixed:

- F-004 creates CI jobs only for targets whose tooling exists after M0's first three features. The later targets are listed in 08-git-and-ci.md, "Targets added later".
- The token check on `PUT /api/v1/auth/password` moved from F-009 to F-010, which now depends on F-009.
- Reinterpretation replaces every set of the batch's workouts, as 02 already said; ADR-0011 and F-024 now agree.
- F-026 checks the exported CSV against `reference.json` instead of an impossible re-import.
- F-045 depends on F-018 for the rest timer in its journey.
- e2e spec files each get their own owner, and F-009 adds the setup redirect and the `completeSetup` helper. So F-008's login journey survives F-009.
