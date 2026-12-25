# 05 UX and design

This document defines what the owner sees and does: the routes, the user flows, every screen with its states and copy, the design tokens, the component inventory with BEM blocks, the responsive rules, the themes, and the accessibility contract. The static mockups in `docs/mockups/` are built from these tokens and blocks and are the visual reference.

Read this when you build or change any screen, component, block stylesheet, token or user-facing string, or when you write a component, Storybook or e2e test.

## Design direction

WTrain is a tool used standing up, between sets, often with sweaty hands, in a basement gym with bad signal. The design follows from that. Targets are large: at least 48 by 48 CSS pixels for anything used during a workout. The number that matters on each screen is the biggest thing on it.

How things look and move follows the DTF design system (ADR-0023): white islands 8 px apart on a grey page under a tinted header, square and edge to edge on phones, large-radius from `sm` up; pill-shaped buttons and rows; pale fields with an almost invisible border; one blue accent. Every value is DTF's, measured from its rendered components, except the few deviations ADR-0023 lists. Where DTF has no such component (the stepper, the set list, the rest timer), it is composed from DTF's parts, and `docs/design/dtf-map.json` says which.

Type is one family, Roboto, self-hosted from `@fontsource`, for text, numbers and the wordmark. Hierarchy comes from size and from weight 400 or 500, not from colour or lines. Numbers use tabular figures wherever they line up in columns. The accent marks the primary action, the selected option, links and the data series; everything else is ink or grey. Status is an icon in its colour with the word beside it in ink, never colour alone.

WTrain keeps its own name, wordmark and icons. Nothing of DTF's identity or code is in the repository.

The following patterns are excluded, and REVIEW.md treats them as blocking: a second typeface or decorative monospace; a border, ring, underline or shadow the reference component does not have; a colour, size or radius that is not a token; cards nested inside cards; a coloured stripe down one side of a card; gradients, except the fades under the chart's line and behind the tab bar; numbered section labels such as "01 / 02".

F-057 rebuilt the app from this document. Every screen follows its mockup, and `fidelity.spec.ts` measures both.

## Information architecture

The app has four top-level destinations, always visible: Today, History, Exercises and Settings. Logging a session is reached from Today (the hero "Start" button or "Resume") and is the only full-focus screen.

Every path is relative to the installation base path (06-architecture.md, "Serving the SPA under the base path"). Route names are the `name` values in `frontend/src/app/router/index.ts`. Each route's component is `ui/<Name>Page.vue` in its page slice under `frontend/src/pages/` (06-architecture.md, "Frontend slices"). Every route except `login` requires a session; the router guard calls `GET /api/v1/auth/me` once per load and redirects to `login` with `?next=` on 401. Each successful answer is kept in `localStorage` under `wtrain.me`; when the call fails without a response (offline), the guard uses that copy and the app opens in its offline state, or shows the login screen's offline message when there is none (the login screen shows `login.offline` from the start while `navigator.onLine` is false). Logout and a 401 clear it. When `Me.must_change_password` or `!Me.setup_completed`, every route except `login` and `setup` redirects to `setup`; F-009 adds this redirect together with the `setup` route.

| Path | Name | Page component | Main endpoints | Feature |
| --- | --- | --- | --- | --- |
| `/login` | `login` | `pages/login/ui/LoginPage.vue` | `POST /api/v1/auth/login` | F-008 |
| `/setup` | `setup` | `pages/setup/ui/SetupPage.vue` | `PUT /api/v1/auth/password`, `PATCH /api/v1/profile` | F-009 |
| `/` | `today` | `pages/today/ui/TodayPage.vue` | `GET /api/v1/analytics/dashboard`, `GET /api/v1/workouts/active` | F-008 (placeholder), F-015, F-042 |
| `/workouts/:id/log` | `log` | `pages/log/ui/LogPage.vue` | `GET /api/v1/workouts/{id}`, `GET /api/v1/exercises/{id}/prefill`, `PUT /api/v1/sets/{id}`, `PUT /api/v1/workout-exercises/{id}` | F-015, F-016, F-017, F-018, F-020 |
| `/workouts/:id` | `workout` | `pages/workout/ui/WorkoutPage.vue` | `GET /api/v1/workouts/{id}`, `GET /api/v1/workouts/{id}/summary`, `PATCH /api/v1/workouts/{id}` | F-019, F-045 |
| `/history` | `history` | `pages/history/ui/HistoryPage.vue` | `GET /api/v1/workouts` | F-011 (placeholder), F-046 |
| `/exercises` | `exercises` | `pages/exercises/ui/ExercisesPage.vue` | `GET /api/v1/exercises` | F-011 (placeholder), F-012 |
| `/exercises/new` | `exercise-new` | `pages/exercise-form/ui/ExerciseFormPage.vue` | `POST /api/v1/exercises` | F-012 |
| `/exercises/:id` | `exercise` | `pages/exercise-progress/ui/ExerciseProgressPage.vue` | `GET /api/v1/analytics/exercises/{id}` | F-042 (placeholder, the target of insight links), F-043 |
| `/exercises/:id/edit` | `exercise-edit` | `pages/exercise-form/ui/ExerciseFormPage.vue` | `PATCH /api/v1/exercises/{id}` | F-012 |
| `/settings` | `settings` | `pages/settings/ui/SettingsPage.vue` | `GET`/`PATCH /api/v1/profile`, `PUT /api/v1/auth/password` | F-009, F-011 |
| `/settings/security` | `security` | `pages/security/ui/SecurityPage.vue` | sessions and tokens endpoints | F-010 |
| `/settings/data` | `data` | `pages/data/ui/DataPage.vue` | export endpoints, `GET /api/v1/backup` | F-026, F-050 |
| `/:pathMatch(.*)*` | `not-found` | `pages/not-found/ui/NotFoundPage.vue` | none | F-011 |

A "placeholder" in the Feature column is a view with only the `h1` and the empty state "Coming soon.", registered so that navigation and redirects work before the owning feature replaces it. F-046 replaced the last one and removed its key, `common.coming_soon`. The navigation highlights Today for `today` and `log`, History for `history` and `workout`, Exercises for the three `exercise*` routes, and Settings for `settings`, `security` and `data`.

## User flows

### First run

```mermaid
flowchart TD
  A[Owner opens the URL printed by the installer] --> B[Login with owner and the generated password]
  B --> C{must_change_password?}
  C -- yes --> D[Setup step 1: choose a new password]
  D --> E[Setup step 2: time zone and units]
  C -- no --> F{setup_completed?}
  F -- no --> E
  F -- yes --> T[Today]
  E --> G[PATCH profile with setup_completed true]
  G --> T
  T --> H{first_run flags}
  H -- no workouts --> I[First-run checklist: add an exercise, then log a workout]
  I -- add exercise --> K[New exercise form]
  K --> T
```

### Log a session, including offline

```mermaid
flowchart TD
  A[Today: hero shows Next exercise and per-set targets] --> B[Tap Start]
  B --> C[Client makes UUIDv7 ids; PUT workout and workout exercise into the outbox]
  C --> D[Log screen: stepper prefilled with the target for set 1]
  D --> E[Adjust reps with the stepper; optional reps left in the tank]
  E --> F[Tap Log set]
  F --> G[PUT set into the outbox; row shows Saved or Waiting to sync]
  G --> H[Rest timer starts from the exercise rest target]
  H --> I{More planned sets?}
  I -- yes --> D
  I -- no --> J[Primary button becomes Finish; secondary Add another set and Add exercise]
  J -- Add exercise --> X[Pick an exercise not in the workout; PUT workout exercise into the outbox]
  X --> D
  J --> K[Finish: PATCH ended_at]
  K --> L[Workout summary: change vs last time and new bests]
  G -. offline .-> O[Banner: Offline, N sets waiting to sync]
  O -. online again .-> P[Outbox replays PUTs in order; banner: Syncing, then gone]
```

## Screens

Every screen below lists its purpose, its layout at the two widths of the mockups (390 px phone, 1280 px desktop), its states and its exact en-US copy. Copy is stored in `internal/i18n/translation/en-US.json` (shared by Go and the frontend, which loads it through `frontend/src/shared/i18n/index.ts`) under the keys shown in the right-hand column of each copy table; a key not listed here is named `<view>.<element>` after the view file. All dates are formatted with `Intl.DateTimeFormat('en-US')` in the profile time zone: short dates as `Dec 10`, or `Dec 10, 2025` when that is not in the current year ; in "Since last trained", the new bests and the weekly chart always as `Dec 10`, because each is recent or stands beside its days; long dates as `Sunday, December 13`, and times as `6:40 PM`. All counts use `Intl.NumberFormat('en-US')`. Rates use one decimal place.

Measure. The copy below is written for a reps exercise. For a timed exercise every `{value} reps` is rendered as the duration `m:ss` without the word (160 s is `2:40`), "reps in {n} sets" becomes "seconds in {n} sets", and "Total reps" becomes "Total time"; each such key has a `_time` sibling in `en-US.json` (for example `today.since_last_time`, "Last: {date}, {value}"), and `formatValue` in `src/shared/lib/units.ts` picks the key and the format from the exercise's `measure`; the caller names both keys in full (I7-4). A label without a value takes a `_time` sibling too where it names reps ("Set {n} reps" becomes "Set {n} time"); a phrase without the word ("Last time {total} in total") keeps its one key and takes the formatted value. Loads show with one decimal place in the profile's kg or lb (`formatMass`; 01, "Conventions"). F-019 created `units.ts` with the mass conversion; F-027 added `formatValue`, `formatMass` and the `_time` keys (I17-10, I19-3, I27-6).

Pages with a right column have it only from `lg` ("Responsive rules"); a page with nothing to put there leaves it empty, as DTF does, and its content keeps the 640 px of the reading column. The panel right under the page header has square top corners, so the two read as one piece.

Four states apply to every data screen and are not repeated below. Loading: the layout renders with each panel's title and a `skeleton` block in place of its body; no spinner is shown for loads under 300 ms (the skeleton appears only after a 300 ms delay, and carries "Loading…", `common.loading`, for screen readers). Error: the panel body is replaced by the `error-state` block with the API envelope's message and a "Try again" button (`common.retry`) that refetches (mockups: `dashboard-loading.html`, `dashboard-error.html`). Only a read that never loaded is an error: when a later refresh gets no answer, a server error or a 401, the panel keeps what it shows, and for no answer or a 401 the `connection-banner` says so. A 404 is an error even then: what is gone does not stay on screen. Offline with cached data: TanStack Query serves the cached data and the `connection-banner` shows (see Log session). Offline without cached data: the error state with "You're offline and this hasn't been loaded before." (`common.offline_uncached`). An action that needs an answer says "You're offline. Try again once you're connected." (`common.offline_write`) beside its button; starting a workout asks the server first and queues nothing without an answer, because the Log screen could not open yet (I32-9). `ErrorState` takes the failed query's error and words both: a request that got no answer is the offline state. Queries use `networkMode: 'offlineFirst'`, so offline each read is tried once and the service worker may answer it from its cache (ADR-0007), which shows the `connection-banner` as well, even while the browser believes it is online; a read that gets no answer is not retried and shows this state at once, and everything on screen is refetched when the server answers again (F-032).

### Login

Mockups: `login.html`, `login-error.html`. The focused layout without navigation: the header with the WTrain wordmark, then one panel with the title, the username and password fields and a "Log in" primary button. The panel is 24 rem wide and centred from `sm`; on phones it fills the width under the header. The password field has a "Show" toggle inside it. States: idle; submitting (button busy, fields disabled); invalid credentials (an inline `form-message--error` above the fields, focus moves to it); throttled (429, the message names the wait in whole seconds from `Retry-After`).

| Element | Copy | Key |
| --- | --- | --- |
| Title | Log in to WTrain | `login.title` |
| Fields | Username · Password | `login.username`, `login.password` |
| Button | Log in | `login.submit` |
| 401 | That username and password don't match. | `errors.invalid_credentials` |
| 429 | Too many attempts. Try again in {seconds} seconds. | `errors.rate_limited` |
| Password toggle | Show · Hide | `login.show_password`, `login.hide_password` |
| Login call without a connection | You're offline. Connect to the internet to log in. | `login.offline` |

### Setup

Mockups: `setup.html`, `setup-profile.html`. A two-step form in the focused layout (no navigation). Step 1 appears only when `must_change_password`; step 2 always. The step indicator is text ("Step 1 of 2"), not numbered badges. Step 1 has current password, new password (at least 12 characters, shown as a live hint, not an error, until submit) and confirm. Step 2 has the time zone (a searchable select of IANA zones, preselected from `Intl.DateTimeFormat().resolvedOptions().timeZone`) and units (`segmented`: Metric, Imperial). Submitting step 2 sends `PATCH /api/v1/profile` with `time_zone`, `unit_system` and `setup_completed: true`, then navigates to Today.

| Element | Copy | Key |
| --- | --- | --- |
| Step indicator | Step {step} of 2 | `setup.step` |
| Step 1 title | Choose your own password | `setup.password_title` |
| Step 1 fields | Current password · New password · Confirm new password | `change_password.current`, `change_password.new`, `change_password.confirm` |
| Confirm differs | The new passwords don't match. | `change_password.mismatch` |
| Wrong current password (401) | That isn't your current password. | `change_password.wrong_current` |
| Step 1 hint | At least 12 characters. A short sentence works well. | `setup.password_hint` |
| Step 2 title | Where and how you train | `setup.profile_title` |
| Step 2 fields | Time zone · Units | `profile.time_zone`, `profile.units` |
| Time zone help | Workouts are dated in this time zone. You can change it per workout later. | `setup.time_zone_help` |
| No zone matches the search | No time zone matches. | `profile.no_time_zone` |
| Units | Metric (kg) · Imperial (lb) | `setup.units_metric`, `setup.units_imperial` |
| Button | Continue · Start using WTrain | `setup.continue`, `setup.finish` |

### Today

Mockups: `dashboard.html`, and for its states `dashboard-active.html`, `dashboard-first-run.html`, `dashboard-picker.html`, `dashboard-loading.html` and `dashboard-error.html`. Data: `GET /api/v1/analytics/dashboard` and `GET /api/v1/workouts/active`. Every analytics and prefill call from the frontend sends `as_of` as the browser's current time (`new Date().toISOString()`), so the numbers follow the device's clock and e2e specs can pin it (07-testing-strategy.md).

Phone layout, top to bottom: page header (eyebrow with the long date, title "Today"; the date is the device's own day in the profile's zone, there while the panels load and when they fail, so the header never changes its height; when the numbers are of another day, as offline, a meta line says "Numbers from {date}"); the hero panel; "Since last trained"; "What changed"; "Workouts per week". From `lg`, the hero and "Since last trained" stay in the reading column, and "What changed" and "Workouts per week" move to the right column.

The hero panel shows `next_session`: title "Next: {name}", a meta line "{days} days since last time", the target total as the hero number with "reps in {n} sets", a reason line, the per-set targets as `target-sets`, and two buttons: "Start {name, lowercased}" (primary) and "Choose another" (secondary, opens the exercise picker dialog sorted by days since). When an active workout exists, the hero is replaced by "Workout in progress" with the exercise names, the start time and "Resume" (primary, to `log`); it needs only the active workout, so offline it shows from the cache even when the exercise list was never loaded (F-032). When `next_session` is null but exercises exist, the hero shows "Pick an exercise to start" with "Choose another", which opens the picker. For a timed exercise the hero number, the reason's `{last}` and each `target-sets` cell read `m:ss`, and the unit is "seconds in {n} sets" (`today.target_unit_time`).

The reason line comes from `next_session.reason_key`:

| `reason_key` | Copy | Key |
| --- | --- | --- |
| `ns.reason.last_plus_one` | Last time {last}. One more rep than that. | `ns.reason.last_plus_one` |
| `ns.reason.last_plus_one` (timed exercise) | Last time {last}. Five seconds more than that. | `ns.reason.last_plus_one_time` |
| `ns.reason.best_of_last3` | Last time {last}. Matches your best of the last 3 sessions. | `ns.reason.best_of_last3` |
| `ns.reason.reentry` | Last time {last}. It has been a while, so repeat it. | `ns.reason.reentry` |

"Since last trained" lists `days_since` in the order the API returns (days descending): the name, a `badge` "next" on the suggested exercise, "Last: {short date}, {value} reps" (from `last_local_date` and `last_value`) and the days as a large number with the unit "days" ("day" for 1; for 0 only the word "today", without a number; `today.since_days`). "All exercises" links to `exercises`. Exercises listed in `next_session.not_trained_yet` appear at the end with "Not trained yet" instead of a number.

"What changed" renders `insights` (cards 2 to 5; card 1 is the hero) in the order returned, as `insight-list` items with an icon, a headline and a detail line. The headline is a link built from `link.route` and `link.params`, and the detail line is its accessible description (`aria-describedby`), so the link's name stays the headline. `{value}` and `{last_value}` read `m:ss` for a timed exercise, whose measure Today takes from the exercise list. Keys, parameters and copy per `kind` are in 03-analytics.md, "Insight cards". When no card qualifies, the panel is not rendered.

"Workouts per week" is a `chart` ("Charts") of `weekly` (12 ISO weeks, oldest first), drawn like the session totals of an exercise: one point per week, the stretch to the current, unfinished week dashed, hairlines for whole workouts from 0 (at most four steps) and a date label on every fourth week. The readout shows the week (`Week of Dec 7`) over the count ("3 workouts", "3 workouts so far" for the current week). It has no legend: at rest the readout says "so far" next to the dashes. The chart's name reads "Workouts per week from the week of {from} to the week of {to}: {first} in the first week, {last} so far in this one."

First run. When `first_run.has_workouts` is false the hero and the analytics panels are replaced by a checklist panel titled "Get started" with two rows: "Add an exercise" (to `exercise-new`; ticked when `has_exercises`), "Log your first workout" (a button that opens the exercise picker; disabled until an exercise exists). Each row is a link or button with a status word ("Done" or "To do"), not a coloured dot; the word is the control's accessible description. Until the first workout, the checklist is the only way to start one from Today.

| Element | Copy | Key |
| --- | --- | --- |
| Hero title | Next: {name} | `today.next_title` |
| Numbers of another day | Numbers from {date} | `today.as_of` |
| Hero meta | {days} days since last time | `today.days_since_meta` |
| Hero label | Target for today | `today.target_label` |
| Hero unit | reps in {sets} sets · seconds in {sets} sets | `today.target_unit`, `today.target_unit_time` |
| Buttons | Start {name} · Choose another | `today.start`, `today.choose_another` |
| Resume title | Workout in progress | `today.active_title` |
| Resume meta | Started {time} · {exercises} | `today.active_meta` |
| Resume button | Resume | `today.resume` |
| Hero without a suggestion | Pick an exercise to start | `today.pick_title` |
| Hero without exercises | Add an exercise to start logging. · New exercise | `today.no_exercises`, `exercises.new` |
| Exercise picker | Choose an exercise · Cancel | `pick_exercise.title`, `pick_exercise.cancel` |
| Since title | Since last trained | `today.since_title` |
| Since row | Last: {date}, {value} reps · Last: {date}, {value} | `today.since_last`, `today.since_last_time` |
| Since days unit | today · day · days | `today.since_days` |
| Since badge and link | next · All exercises | `today.next_badge`, `today.all_exercises` |
| Target cells | Target per set (list label) · Set {n} | `target_sets.label`, `target_sets.set` |
| Not trained | Not trained yet | `today.not_trained` |
| Changed title | What changed | `today.changed_title` |
| Weekly title | Workouts per week | `today.weekly_title` |
| Weekly chart | the name above · Week of {date} · {n} workouts · {n} workouts so far | `today.weekly_chart`, `today.week_of`, `today.weekly_value`, `today.weekly_value_so_far` |
| Checklist | Get started · Add an exercise · Log your first workout · Done · To do | `today.checklist_title`, `today.checklist_add`, `today.checklist_log`, `today.checklist_done`, `today.checklist_todo` |

### Log session

Mockups: `log-session.html`, `log-session-load.html` (one side at a time, with added weight), `log-session-offline.html` and `log-session-finish.html` (after the last planned set). This is the focused layout: one 640 px column without navigation. Under `md` the primary action sticks to the bottom of the viewport (`action-bar`); from `md` it sits in the flow. On phones the page header is the tinted bar itself and stays at the top, so the exercise and "Finish" are always in reach. Where a phone's screen is at most 24 rem high, as with zoom or large text, both bars scroll with the page instead, or they would hide the sets.

The page header has the eyebrow "Workout · target {total} reps", the exercise name as title and a small "Finish" button. When the workout has more than one exercise, a `segmented` "Exercise" row under the header lists them in position order and switches between them; the latest added is selected, and the choice is the query string's `exercise` (the workout exercise's id), so a reload keeps it. Switching shows that exercise's logged sets and continues at its next set; a correction left open stays behind (F-020, I20-2).

"Add exercise" opens the exercise picker without the exercises already in the workout, and is left out when none remains (I20-1, I20-3). Picking one makes a UUIDv7 id and queues `PUT /api/v1/workout-exercises/{id}` at the next position through the outbox; the exercise shows and is selected at once, from the outbox until the server has it, like a set (ADR-0007). While online, the screen reads the prefill and `GET /api/v1/exercises/{id}` of every active exercise, so one switched to or added without signal opens from the cache (I20-4).

The set list shows every planned set (`Prefill.sets`, `default_sets` rows): logged sets with their value and a check icon (accessible text "Saved"), a set still in the outbox with a clock icon and the words "Waiting to sync", the current set on the `selected` fill with an accent icon and "Now", and upcoming sets with their target in muted weight. Tapping a logged set opens it in the stepper for correction (a second `PUT` with the same id).

The stepper shows the value for the current set, prefilled from `Prefill.sets[position]`; minus and plus change it by 1 (by 5 seconds for timed exercises, by 2.5 kg or 5 lb for load). It also accepts typing: focusing the value selects it and a numeric keypad opens (`inputmode="numeric"`). The label reads "Set {n} reps" with the hint "Last time {total} in total"; a timed exercise shows the value as `m:ss` without a unit under "Set {n} time". For unilateral exercises a `segmented` "Side" with "Each side · Left · Right" follows, starting at the planned side (Each side for a target); a load stepper follows that: "Load" for `load_mode = external`, and "Added load" for bodyweight, where 0 stores `load_g` null. Both are `stepper--compact` in the profile's units and start at the planned load, else the load of the set before (I27-1, I27-2, I27-4, I27-5). Logged rows show a load ("60.0 kg", or "+10.0 lb" when added) and the side when it is Left or Right. "Reps left in the tank (optional)" is a `segmented` with Skip, 0, 1, 2, 3, 4+ (stored as `rir` null, 0–4; "4+" stores 4); Skip is selected by default and the choice resets after each set.

The rest timer appears after the first logged set as the top row of the action bar, so on a phone it is in view for as long as the owner rests, and the primary button under it keeps its place; on a phone held sideways it sits beside the button (I57-2). Where the bar would cover the stepper of the open set, the page scrolls just far enough to show it. An exercise with a rest of 0 shows no timer. It counts down from `Prefill.rest_target_s`, with "+30 s" and "Skip". At zero the time reads "Rest over" in the accent colour, "Skip" becomes "Close", and the app calls `navigator.vibrate(200)` where available. The timer is advisory: logging is never blocked by it. Its time is not announced every second (`aria-live="off"`); "Rest over" is announced once through the app's polite live region.

The primary button reads "Log set {n} · {value} reps". After the current exercise's last planned set it reads "Finish {name}", or "Finish workout" once the workout has more than one exercise, and the secondary buttons "Add another set" and "Add exercise" follow it. Finishing sends one `PATCH /api/v1/workouts/{id}` with `ended_at` and navigates to `workout`.

Offline. When `navigator.onLine` is false or the last request failed with a network error, the `connection-banner--offline` shows at the top of the main column, above the page header, on every signed-in screen (on phones, Log session's page header is the tinted bar, so the banner comes under it): "Offline — {n} sets waiting to sync. Keep logging; nothing is lost.", or, with nothing queued, "Offline — this may not be up to date. You can keep logging; nothing is lost." After a failed read the app asks `GET /api/v1/auth/me` with the outbox's waits until the server answers, so the banner goes by itself, and the reads that failed are fetched again. When connectivity returns, it switches to `connection-banner--syncing` "Syncing {n} sets…" while the outbox replays, and disappears when the outbox is empty; an ordinary online write never shows it (R3-10). If a replayed request fails with a 4xx other than those ADR-0007 handles itself (401, 403 `csrf_failed`, 404 on a `DELETE`), the banner becomes `connection-banner--failed`: "{n} sets couldn't be saved." with "Review", which opens the screen the write was made on, and the affected rows show an error icon and "Not saved" with a "Retry" action (F-031, I31-4). When the session has ended and a fresh one cannot be had, `connection-banner--signed-out` links to the login screen: "Signed out — log in again to sync {n} sets. Nothing is lost.", or "Signed out — log in again. Nothing is lost." with nothing queued (R3-9). `{n}` counts every queued write (I31-6). The banner has no live role; a change of state is announced once through the polite live region (I31-8).

| Element | Copy | Key |
| --- | --- | --- |
| Eyebrow before the prefill (F-015) | Workout | `log.title` |
| Eyebrow | Workout · target {total} reps | `log.eyebrow`, `log.eyebrow_time` |
| Finish | Finish | `log.finish` |
| Set status | Saved · Waiting to sync · Now · Not saved | `log.status_saved`, `log.status_pending`, `log.status_now`, `log.status_failed` |
| Retry a set not saved (F-031) | Retry · Retry set {n} (accessible name) | `log.retry`, `log.retry_set` |
| Stepper label | Set {n} reps | `log.stepper_label` |
| Stepper hint | Last time {total} in total | `log.stepper_hint` |
| Stepper buttons (accessible names) | One rep fewer · One rep more | `log.decrement`, `log.increment` |
| Timed stepper (F-027) | Set {n} time · Five seconds less · Five seconds more | `log.stepper_label_time`, `log.decrement_time`, `log.increment_time` |
| Side (F-027) | Side · Each side · Left · Right | `log.side_legend`, `log.side_each`, `log.side_left`, `log.side_right` |
| Load stepper (F-027) | Load · Added load · Less load · More load · kg · lb | `log.load_label`, `log.added_load_label`, `log.load_decrement`, `log.load_increment`, `log.unit_metric`, `log.unit_imperial` |
| Load in a row and as the stepper's value text (F-027) | {value} kg · {value} lb · +{value} kg · +{value} lb | `log.load_metric`, `log.load_imperial`, `log.added_load_metric`, `log.added_load_imperial` |
| Set list (accessible name), row, unit (F-017) | Sets · Set {n} · reps | `log.sets`, `log.set_index`, `log.reps_unit` |
| Stepper value text (`aria-valuetext`) | 0 reps · 1 rep · {n} reps | `log.reps_value` |
| Announced when a set is saved | Set {n} saved | `log.saved` |
| RIR legend, first and last options | Reps left in the tank (optional) · Skip · 4+ | `log.rir_legend`, `log.rir_skip`, `log.rir_most` |
| Timer | Rest after set {n} · +30 s · Skip · Rest over · Close | `log.rest_label`, `log.rest_add`, `log.rest_skip`, `log.rest_done`, `log.rest_close` |
| Primary | Log set {n} · {value} reps · Finish {name} · Finish workout (F-020) | `log.log_set`, `log.log_set_time`, `log.finish_exercise`, `log.finish_workout` |
| Secondary | Add another set · Add exercise (F-020) | `log.add_set`, `log.add_exercise` |
| Exercise switch (F-020) | Exercise | `log.exercise_legend` |
| Offline | Offline — {n} sets waiting to sync. Keep logging; nothing is lost. · Offline — this may not be up to date. You can keep logging; nothing is lost. (nothing queued) | `sync.offline` |
| Syncing | Syncing {n} sets… | `sync.syncing` |
| Failed | {n} sets couldn't be saved. · Review | `sync.failed`, `sync.review` |
| Signed out (R3-9) | Signed out — log in again to sync {n} sets. Nothing is lost. · Signed out — log in again. Nothing is lost. (nothing queued) | `sync.reauth` |

Plural forms ("1 set", "{n} sets") use vue-i18n pluralization in every key that takes `{n}`.

### Workout

Mockups: `workout.html`, `workout-edit.html`, `workout-delete.html`. Shows one workout: the date and time in the workout's own time zone (with the zone name when it differs from the profile's), each exercise with its sets, the notes and the bodyweight. After finishing, it opens with the summary panel on top: for each exercise its value ("40 reps"), "{delta} vs last time" and a "New best" badge when `is_pr` (`WorkoutSummaryReport`). A first session reads "{value} reps" with a neutral "First session" badge instead. A timed exercise reads its value and change as `m:ss` ("2:40", "+0:10 vs last time"), a fall takes a true minus, and an exercise without a value is left out. The panel shows on every visit to the screen, not only after Finish, has its own loading and error states so the sets show whatever the summary does, and is left out when no exercise has a value (I45-1, I45-3). "Edit" switches the sets to steppers and exposes notes, bodyweight and the start time (the time zone of a workout is fixed when it is created); "Delete workout" asks for confirmation in a dialog ("Delete this workout? Its sets are deleted too. This can't be undone.").

The summary panel shows each exercise as a `stat`: its name, the value, the change under it and the badge. Sets are read on the tiles of `target-sets`, one per set.

Layout, top to bottom: the page header (eyebrow "Workout", the long date as title, the time as meta, followed by " · {zone}" when the zone differs from the profile's, and "Edit" as its action); the summary panel (`session-summary`, F-045); one panel per exercise listing its sets (`workout-sets`); the "Notes and bodyweight" panel; "Delete workout" as a secondary button in a panel of its own, kept out of the header so the date fits at 390 px (I19-6). Edit puts the sets on compact steppers (reps, or `m:ss` in 5 s steps for a timed exercise) with "Add set", and turns the details panel into a form: "Start time" (a `datetime-local` read and written in the workout's zone), "Notes" (`text-input--multiline`) and "Bodyweight (kg)" or "(lb)" (a decimal text input in the profile's units), with "Save" and "Cancel". Save sends only what changed through the outbox: each changed or added set as a `PUT` (an added set has `completed_at` null and the next position), then one `PATCH`. Load and side are kept as logged and are not shown on this screen yet (I19-4, I27-3).

| Element | Copy | Key |
| --- | --- | --- |
| Eyebrow, meta with the zone | Workout · {time} · {zone} | `workout.eyebrow`, `workout.time_in_zone` |
| Sets (accessible name), Edit's row and its spoken value | {name} sets · Set {n} · 0 reps, 1 rep, {n} reps | `workout.sets`, `workout.set_index`, `workout.reps` |
| Details panel | Notes and bodyweight · Notes · No notes · Bodyweight · Not recorded · {value} kg · {value} lb | `workout.details`, `workout.notes`, `workout.no_notes`, `workout.bodyweight`, `workout.no_bodyweight`, `workout.mass_metric`, `workout.mass_imperial` |
| Edit | Edit · Save · Cancel · Start time · Bodyweight (kg) · Bodyweight (lb) | `workout.edit`, `workout.save`, `workout.cancel`, `workout.start_time`, `workout.bodyweight_metric`, `workout.bodyweight_imperial` |
| Edit steppers | {name} set {n} reps · reps · One rep fewer · One rep more · Add set | `workout.stepper_label`, `workout.reps_unit`, `workout.decrement`, `workout.increment`, `workout.add_set` |
| Edit steppers, timed (F-027) | {name} set {n} time · Five seconds less · Five seconds more | `workout.stepper_label_time`, `workout.decrement_time`, `workout.increment_time` |
| Delete | Delete workout · Delete this workout? Its sets are deleted too. This can't be undone. | `workout.delete`, `workout.delete_confirm` |
| Summary (F-045) | Compared with last time · {delta} vs last time · New best · First session | `workout.summary`, `workout.summary_change`, `workout.new_best`, `workout.first_session` |

### History

Mockups: `history.html`, `history-empty.html`. A reverse-chronological list of workouts (`GET /api/v1/workouts`, 30 per page, "Load more" button, no infinite scroll), grouped by month with the month as a sticky subheading. Each row: the date, the exercise names, and each exercise's total. A filter row above the list has an exercise select and a date range; filters are reflected in the query string. Empty: "No workouts yet. Workouts you log appear here." with a link to Today.

Layout, top to bottom: the page header, joined to the filter row, a `search` landmark named "Filter workouts" with "Exercise" (a native select: "All exercises", then every exercise by name, archived ones included because they have history), "From" and "To" (native date inputs; the two share a row under `md`, or stack below 352 px, where half a row would cut the year off; the three share one from `md`); then the `workout-list`, one section per month named by its `h2`, "December 2026", which sticks under the app's header while its rows scroll. Each row's date is its local date written long ("Friday, December 11") as a link to the Workout screen, above one line per exercise in position order, "{name} · {value} reps" (`m:ss` for a timed exercise), or the name alone when the exercise has no work set. The query string uses the API's names, `exercise_id`, `from` and `to`, and leaves out an empty filter. "Load more" shows in a panel of its own while `next_cursor` is set; the next page joins its month under the same heading, and focus moves to the first workout it brought, since the button is gone or busy. A failed next page shows the error state in its place, whose "Try again" asks for the same page. With a filter set and nothing found, "No workouts match these filters." shows instead of the empty state, without the link (I46-2). Totals read their measure from the exercise list (I46-4).

| Element | Copy | Key |
| --- | --- | --- |
| Header | History | `history.title` |
| Filters | Filter workouts · Exercise · All exercises · From · To | `history.filters`, `history.exercise`, `history.all_exercises`, `history.from`, `history.to` |
| Row | {name} · {value} reps | `history.total`, `history.total_time` |
| Paging | Load more | `history.load_more` |
| Empty, no match | No workouts yet. Workouts you log appear here. · Go to Today · No workouts match these filters. | `history.empty`, `history.go_today`, `history.no_match` |

### Exercises

Mockup: `exercises.html`. The catalogue: a `row-list` sorted by name with, for each exercise, its name as a link to Exercise progress (F-043), the days since last trained, the session count, and the laterality and measure in words ("One side at a time · reps"), and "Edit" to its form (I12-7). "New exercise" is the primary header action. "Show archived", a checkbox, toggles `include_archived`, and an archived row carries the "Archived" badge. Empty: "No exercises yet." with "New exercise". `session_count` and `last_trained_local_date` are 0 and null until F-015 writes the first workouts.

| Element | Copy | Key |
| --- | --- | --- |
| Header, empty | Exercises · New exercise · No exercises yet. | `exercises.title`, `exercises.new`, `exercises.empty` |
| Filter, badge | Show archived · Archived | `exercises.show_archived`, `exercises.archived` |
| Row | {laterality} · {measure}, with Both sides together · One side at a time and reps · time | `exercises.method`, `exercises.bilateral`, `exercises.unilateral`, `exercises.reps`, `exercises.time` |
| Row history | No sessions · 1 session · {n} sessions; Not trained yet · Trained today · 1 day since last trained · {n} days since last trained | `exercises.sessions`, `exercises.never_trained`, `exercises.days_since` |
| Row action | Edit (named "Edit {name}") | `exercises.edit`, `exercises.edit_label` |

### Exercise progress

Mockups: `exercise-progress.html`, `exercise-progress-empty.html`. Data: `GET /api/v1/analytics/exercises/{id}`, as of the device's clock like the dashboard (I32-2). Opened from an exercise's name in the Exercises list and from the insight cards.

The header shows the breadcrumb eyebrow "Exercises", the name, a meta line ("Both sides · counted in reps · {n} sessions since {first date}"; unilateral reads "Per side", timed "counted in time"; without sessions the count is left out, I43-3) and "Edit" (named "Edit {name}"). Under it, joined to it, `stat-grid` with four stats: Best session (`prs.current`: value and date), Last session (value and "+{d} vs previous", "−{d} vs previous" when below, "Same as previous" when equal; nothing with one session; the sign tells the direction, not a colour), Days since (number and last date), Typical change (`trend.slope_per_week` with sign and one decimal, unit "a week", and the reliability word; when `trend.shown` is false the stat reads "Not enough data", as text on the number's line (`stat--text`), with the detail "Needs 6 sessions over 3 weeks", 03-analytics.md's `MinSessionsTrend` and `MinSpanDaysTrend`). Signs are `+` or the minus sign U+2212, as 03-analytics.md writes them (`formatSigned` in `format.ts`); a timed value is `m:ss` and has no unit word.

The "Session totals" panel holds the chart and the trend note. The chart is a tall `chart` ("Charts") of `series` values by local date, with a hollow dot on each PR (`is_pr`), a dashed stretch for each long gap (≥ 14 days) of `gaps.events`, a label on the first of each month (every second, third or later month over a longer history, so at most six labels; past twelve months at most three, written "Feb 2025"; without a first of a month, the first and the last session instead), and no mark on the other sessions. The grid steps by 5; a range needing more than six steps takes the first of 10, 15, 30, 60, 120, 300 or 600 that fits, so timed exercises read in quarter minutes (I43-5). A one-line `chart-legend` under the chart explains the dot and the dashes. The readout shows the date with the session's notes ("Nov 30 · After 17-day break", the same notes as in "Sessions") over the value ("37 reps", or `m:ss`). The chart's name summarises the range ("{name} session totals from {first date} to {last date}: {first} to {last} reps over {n} sessions"). Sessions without a value (03-analytics.md, M-01) are left out and the chart says how many under it. The trend note below reads the generated copy of 03-analytics.md, "Trend", in two lines: the rate, then under it, small and muted, the reliability word as its badge with "based on {n} sessions." and the badge's explanation. The colon after the word is there for screen readers only; a constant series reads "No change over {n} sessions." and a trend not shown yet "Trend appears after 6 sessions over 3 weeks (you have {n})." (I43-4).

"Sessions" is a `data-table` of every session with a value, newest last: Date, Sets (`work_sets`), Total reps, Change (signed, empty on the first row), Note ("First session", "New best", "After {n}-day break", joined with " · "); a row after a long gap has the sunken background. The table is labelled "Sessions". The header, the stats, "Session totals" and "Sessions" are in the reading column. The right column holds "Next time" (the target labelled "Target", the reason line and the per-set targets, `NextTarget` from `entities/analytics`) and "Breaks" (the gap-effect lines of 03-analytics.md, "Gap effect": this exercise's long gaps, then the pooled aggregate or the count of long breaks so far).

Empty: an exercise with no sessions shows the header, then "No sessions yet" and a "Log it now" button in place of the stats, chart and panels. "Log it now" starts a workout with this exercise and opens the Log screen, as Today's Start does (`useStartWorkout`).

| Element | Copy | Key |
| --- | --- | --- |
| Header | Exercise progress (while loading) · Both sides · Per side · counted in reps · counted in time · {side} · {measure} · {n} sessions since {date} · Edit | `exercise_progress.title`, `exercise_progress.both_sides`, `exercise_progress.per_side`, `exercise_progress.counted_reps`, `exercise_progress.counted_time`, `exercise_progress.meta`, `exercise_progress.meta_sessions`, `exercises.edit`, `exercises.edit_label` |
| Stats | Best session · Last session · {delta} vs previous · Same as previous · Days since · Typical change · a week · reps · Established · Tentative · Not enough data · Needs 6 sessions over 3 weeks | `exercise_progress.best_session`, `exercise_progress.last_session`, `exercise_progress.vs_previous`, `exercise_progress.same_as_previous`, `exercise_progress.days_since`, `exercise_progress.typical_change`, `exercise_progress.a_week`, `exercise_progress.reps`, `exercise_progress.established`, `exercise_progress.tentative`, `exercise_progress.not_enough_data`, `exercise_progress.needs_sessions` |
| Chart panel | Session totals · New best · Break of 14+ days | `exercise_progress.chart_title`, `exercise_progress.legend_pr`, `exercise_progress.legend_gap` |
| Chart | the name above · {value} reps · {n} sessions without a total are left out. | `exercise_progress.chart_summary` (with a `_time` sibling), `exercise_progress.chart_value`, `exercise_progress.skipped`; the notes are those of "Sessions" |
| Trend note | About {trend} {unit} a week (typically {p25} to {p75}). · {reliability} based on {n} sessions. · seconds · No change over {n} sessions. · Trend appears after 6 sessions over 3 weeks (you have {n}). · Trends stay tentative until 10 sessions. · From 10 sessions on, a trend is established. | `exercise_progress.trend`, `exercise_progress.trend_basis`, `exercise_progress.seconds`, `exercise_progress.trend_flat`, `exercise_progress.trend_insufficient`, `exercise_progress.trend_tentative_note`, `exercise_progress.trend_established_note` |
| Sessions | Sessions · Date · Sets · Total reps · Total time · Change · Note · First session · New best · After {days}-day break | `exercise_progress.sessions_title`, `exercise_progress.col_date`, `exercise_progress.col_sets`, `exercise_progress.col_total`, `exercise_progress.col_total_time`, `exercise_progress.col_change`, `exercise_progress.col_note`, `exercise_progress.note_first`, `exercise_progress.note_pr`, `exercise_progress.note_gap` |
| Right column | Next time · Target · Breaks | `exercise_progress.next_title`, `exercise_progress.target_label`, `exercise_progress.breaks_title` |
| Breaks | After {days} days off {exercise}s, you matched · beat · dropped below your previous total: {before} → {after}. · After long breaks your next session is typically {long}% compared with {normal}% otherwise. · No long breaks so far. · {count} long breaks so far; too few to see a pattern. | `exercise_progress.gap_matched`, `exercise_progress.gap_beat`, `exercise_progress.gap_dropped`, `exercise_progress.gap_aggregate`, `exercise_progress.gap_too_few` |
| Empty | No sessions yet · Log it now | `exercise_progress.no_sessions`, `exercise_progress.log_now` |

### Exercise form

Mockups: `exercise-form.html` (a new exercise), `exercise-form-edit.html` (one with logged sets). Fields: Name (required, unique, 1–80 characters after trimming, 01-domain-model.md); "How is it done?" `segmented` Both sides together · One side at a time; "What do you count?" `segmented` Reps · Time; "Weight" `segmented` Bodyweight (added weight optional) · External weight; Default sets (stepper, 1–20, default 5); Rest between sets (stepper in 15-second steps, 0–15:00, default 2:00). The edit form adds "Archive" ("Unarchive" for an archived exercise); while the exercise has sets, "How is it done?" and "What do you count?" are disabled with the hint "Can't change once you have logged sets." (04-api.md, Exercises). A 409 on the name shows "You already have an exercise called {name}." under the field. Saving, Archive and Unarchive return to `exercises`.

| Element | Copy | Key |
| --- | --- | --- |
| Titles | New exercise · Edit exercise | `exercise_form.new_title`, `exercise_form.edit_title` |
| Name | Name · You already have an exercise called {name}. | `exercise_form.name`, `exercise_form.name_taken` |
| Locked choice | Can't change once you have logged sets. | `exercise_form.locked` |
| Choices | How is it done? · Both sides together · One side at a time; What do you count? · Reps · Time; Weight · Bodyweight (added weight optional) · External weight | `exercise_form.laterality`, `exercise_form.bilateral`, `exercise_form.unilateral`, `exercise_form.measure`, `exercise_form.reps`, `exercise_form.time`, `exercise_form.load_mode`, `exercise_form.bodyweight`, `exercise_form.external` |
| Steppers | Default sets · sets · One set fewer · One set more; Rest between sets · min · {time} minutes · 15 seconds less · 15 seconds more | `exercise_form.default_sets`, `exercise_form.sets_unit`, `exercise_form.fewer_sets`, `exercise_form.more_sets`, `exercise_form.rest`, `exercise_form.rest_unit`, `exercise_form.rest_value`, `exercise_form.less_rest`, `exercise_form.more_rest` |
| Actions | Create exercise · Save · Cancel · Archive · Unarchive | `exercise_form.create`, `exercise_form.save`, `exercise_form.cancel`, `exercise_form.archive`, `exercise_form.unarchive` |

### Settings, Security, Data

Mockups: `settings.html`, `security.html`, `data.html`. Settings has the profile (time zone, units, theme `segmented` System · Light · Dark, language select with the one shipped locale) and "Change password". Time zone and units, like the theme, are saved as soon as they are chosen, and "Saved." (`settings.saved`) confirms it; a refused save shows the envelope's message and puts the stored value back. A changed password shows "Password changed. Your other devices have been logged out." (`settings.password_changed`). Titles: "Settings", "Profile", "Change password" (`settings.title`, `settings.profile_title`, `settings.change_password`, also the button). Theme changes apply immediately by setting `data-theme` on `<html>` and are saved with `PATCH /api/v1/profile`; `system` follows `prefers-color-scheme`. Security lists sessions ("This device" first, then the browser and system its user agent names, "Safari on iPhone" ("App on iPhone" for WTrain opened from the home screen), or the user agent itself when it names no known client, and last seen; "Log out" each) and API tokens (name, scopes, prefix `wtr_xxxx…`, last used; "Revoke"); creating a token shows the plaintext once in a read-only field with "Copy" and the warning "Copy it now. You won't see it again." Revoking needs no confirmation; a revoked or expired token stays listed with its status and no "Revoke". "Log out" on this device ends it through `POST /api/v1/auth/logout` and opens `login` (R5-8). The form has a name and scopes (`checkbox-group`) and no expiry; `wtrain token create --expires` sets one. Settings links to Security and to Data in a `link-list` right under its header, one row each with a chevron; the navigation marks Settings on all three (I11-9). Data has "Download all sets (CSV)", "Download everything (JSON)" and, in its own "Backup" panel, "Download a backup (SQLite)", with one-line explanations of each, each a link styled as a button (`AppButton` with `href`) to its endpoint with `download`, the explanation as its description (F-026 the two exports, F-050 the backup).

| Element | Copy | Key |
| --- | --- | --- |
| Settings profile | Theme · System · Light · Dark · Language · English (US) | `theme.legend`, `theme.system`, `theme.light`, `theme.dark`, `settings.language`, `settings.language_en_us` |
| Title, panels | Security · Sessions · API tokens | `security.title`, `security.sessions_title`, `security.tokens_title` |
| Settings links | Sessions and API tokens · Download your data | `settings.security_link`, `settings.data_link` |
| Data | Data · Exports · Download all sets (CSV) · One line per set with its date, exercise, reps, time and load, for any spreadsheet. · Download everything (JSON) · Your profile, exercises, workouts and sets as stored, for scripts and other apps. | `data.title`, `data.exports_title`, `data.sets_csv`, `data.sets_csv_hint`, `data.full_json`, `data.full_json_hint` |
| Data backup | Backup · Download a backup (SQLite) · The whole database, to put back with wtrain restore. It holds your password hash, so keep it safe. | `data.backup_title`, `data.backup`, `data.backup_hint` |
| Session row | {browser} on {system} · App on {system} · This device · Unknown browser (empty user agent) · Last seen {date}, {time} · Log out | `security.browser`, `security.app`, `security.this_device`, `security.unknown_browser`, `security.last_seen`, `security.log_out` |
| Token row | wtr_{prefix}… · Scopes: {scopes} · Last used {date}, {time} · Never used · Revoke · Revoked · Expired | `security.token_prefix`, `security.scopes_list`, `security.last_used`, `security.never_used`, `security.revoke`, `security.revoked`, `security.expired` |
| Empty lists | No sessions. · No API tokens yet. | `security.no_sessions`, `security.no_tokens` |
| Form | Name · Scopes · Create token | `security.token_name`, `security.token_scopes`, `security.create_token` |
| Scope options | Read: view your training data · Write: log and change training data · Admin: profile, tokens and backups | `security.scope_read`, `security.scope_write`, `security.scope_admin` |
| Created token | New token · Copy · Copied · Copy it now. You won't see it again. | `security.new_token`, `security.copy`, `security.copied`, `security.copy_warning` |

### Not found

Mockup: `not-found.html`. Title "Page not found", text "There's nothing at this address.", link "Go to Today" (`not_found.title`, `not_found.text`, `not_found.go_today`). It is a signed-in route with the navigation, so the guard sends a signed-out visitor to `login` first.

## Design tokens

Every value here is a value of the DTF design system. `docs/design/dtf-tokens.json` holds DTF's own tokens and `docs/design/dtf-measurements.json` the computed styles of its rendered components; both are written by `tools/dtfmeasure/measure.mjs`. `docs/design/dtf-map.json`, kept by hand, names the DTF source of every `--wt-*` token and of every block, and lists the accepted deviations with their reasons. `make spec-check` fails when `docs/mockups/src/styles/tokens.css` differs from the tables below, from the DTF value it is mapped to or from the app's copy, and `frontend/e2e/fidelity.spec.ts` compares the rendered mockups, and the screens F-057 has restyled, with the measurements.

The mockups' `tokens.css` is the reference. `frontend/src/shared/ui/tokens.css`, the only file in the app that may contain raw colour values (ADR-0020), is a verbatim copy of it: change the mockups' file first, then copy it.

### Colour

Each colour token is defined as a raw variable `--wt-<name>` per theme and exposed to Tailwind as `--color-<name>` in `@theme inline`, which makes utilities such as `bg-surface` and `text-muted` available to `@apply`. Text is `ink`, `muted` or `accent` (`accent-strong` under the pointer), or `accent-ink` on `accent-fill`; each has a contrast of at least 4.5:1 on the surfaces it is used on in both themes. `accent` is not used for text on `selected` (3.8:1 in the dark theme), and `positive` and `negative` colour icons only, with the word beside them in `ink`. The tab bar follows DTF without a change, as the owner asked: icons only, and the open one marked by `tab-active` (2.7:1 on a light panel) and its glow. Its links keep their names for screen readers and `aria-current`, and the page title names the open page in words.

| Token | Light | Dark | Use |
| --- | --- | --- | --- |
| `--wt-header` | `#d9f0ff` | `#26282b` | Header bar; the focused layout's page header on phones |
| `--wt-bg` | `#f2f2f2` | `#161617` | Page background, and the gaps between panels |
| `--wt-surface` | `#fff` | `#232324` | Panels, the open item of the side bar, the action bar |
| `--wt-sunken` | `#f5f5f5` | `#2c2c2d` | Bands inside a panel |
| `--wt-selected` | `#f2f2f2` | `#313131` | The current row of a list |
| `--wt-popover` | `#fff` | `#1f1f1f` | Menus, dialogs and alerts |
| `--wt-ink` | `#000` | `#c9cccf` | Text and numbers |
| `--wt-muted` | `#595959` | `#969c9d` | Secondary text, labels, axis text, placeholders, side bar icons |
| `--wt-line` | `#e5e5e5` | `#353436` | Hairlines, chart grid; never the only boundary of a control |
| `--wt-fill` | `#f2f2f2` | `#333` | Secondary buttons, segmented options, badges |
| `--wt-fill-hover` | `#e5e5e5` | `#2c2c2d` | Their hover |
| `--wt-fill-pressed` | `#dbdbdb` | `#2c2c2d` | Their pressed state |
| `--wt-round` | `rgb(116 116 128 / 8%)` | `rgb(255 255 255 / 15%)` | Round icon buttons on any surface |
| `--wt-round-ink` | `#000` | `#a6a6a6` | Their icon |
| `--wt-raised` | `#fff` | `#2c2c2d` | A button on the tinted header |
| `--wt-accent` | `#0b5dd7` | `#418af4` | Links, data series, icons of the open or current item, "Rest over" |
| `--wt-accent-strong` | `#2664bf` | `#598fde` | Hover of links in panel headers (deviation D8), ticked checkboxes and data points |
| `--wt-accent-fill` | `#0b5dd7` | `#3367b5` | The primary button, the selected segmented option |
| `--wt-accent-fill-hover` | `#2664bf` | `#3367b5` | Its hover |
| `--wt-accent-fill-pressed` | `#2a6dd1` | `#3367b5` | Its pressed state |
| `--wt-accent-ink` | `#fff` | `#fff` | Labels on `accent-fill`, signs cut out of status icons |
| `--wt-accent-wash` | `rgb(11 93 215 / 10%)` | `rgb(65 138 244 / 10%)` | The disc behind a new best |
| `--wt-accent-subtle` | `#b3d1ff` | `#334e64` | Border of a field or a checkbox under the pointer |
| `--wt-check` | `#f2f2f2` | `#1c1c1c` | An unticked checkbox, the icon of a set not done yet |
| `--wt-field` | `#f5f5f5` | `#2c2c2d` | Fields, target cells |
| `--wt-field-hover` | `#fff` | `#1c1c1c` | Fields under the pointer or in focus |
| `--wt-field-disabled` | `#f5f5f5` | `#333` | Disabled fields |
| `--wt-field-line` | `rgb(0 0 0 / 3%)` | `rgb(0 0 0 / 3%)` | The faint edge of a field |
| `--wt-positive` | `#30b03d` | `#33a03e` | The saved icon; never text |
| `--wt-negative` | `#f0303d` | `#d6333e` | The error icon and an invalid field's border; never text |
| `--wt-glass` | `rgb(255 255 255 / 50%)` | `rgb(59 59 59 / 26%)` | The tab bar, over a blur |
| `--wt-glass-ink` | `#000` | `#fff` | Its icons |
| `--wt-glass-line` | `rgb(218 218 218 / 31%)` | `rgb(255 255 255 / 1%)` | Its edge |
| `--wt-tab-active` | `#19a3ff` | `#19a3ff` | The open item's icon in the tab bar, with a glow |
| `--wt-focus` | `#0b5dd7` | `#418af4` | Keyboard focus ring |
| `--wt-overlay` | `rgb(0 0 0 / 50%)` | `rgb(0 0 0 / 50%)` | Dialog backdrop, over a blur |
| `--wt-shadow-floating` | `0 4px 20px rgb(0 0 0 / 8%), 0 0 1px rgb(0 0 0 / 16%)` | `0 4px 20px rgb(103 103 103 / 32%), 0 0 0 1px #363636` | Menus, banners and form messages only |
| `--wt-shadow-field` | `0 0 0 3px #e6effd` | `0 0 0 3px rgb(255 255 255 / 6%)` | The halo of a focused field |
| `--wt-shadow-raised` | `0 0 2px rgb(0 0 0 / 4%), 0 1px 2px rgb(0 0 0 / 10%), inset 0 -1px 0 rgb(0 0 0 / 6%)` | `inset 0 0 0 1px rgb(255 255 255 / 2%), 0 1px 3px rgb(0 0 0 / 14%)` | A button on the tinted header |

### Type, space, shape

| Token | Value | Use |
| --- | --- | --- |
| `--font-body` | Roboto (400, 500, 700), fallback system-ui | Everything: text, numbers and the wordmark. Numbers that line up use tabular figures |
| `--text-xs` | 0.8125rem / 1.125rem | Captions, meta lines, axis labels |
| `--text-sm` | 0.9375rem / 1.375rem | Labels, links in panel headers, side column text |
| `--text-md` | 1rem / 1.5rem | Labels of `l` buttons |
| `--text-base` | 1.0625rem / 1.625rem | Body, list names, labels of `xl` buttons |
| `--text-lg` | 1.125rem / 1.5rem | Titles inside a panel |
| `--text-xl` | 1.25rem / 1.625rem | Page and panel titles, at weight 500 |
| `--text-2xl` | 1.75rem / 2.5rem | Stat values, the rest timer |
| `--text-hero` | 3rem / 3.25rem | The one number that matters most, once per screen (deviation D4) |
| `--font-weight-regular` / `medium` / `bold` | 400 / 500 / 700 | Text / titles, buttons and values / the wordmark |
| `--radius-check` / `item` / `field` / `alert` | 5px / 18px / 21px / 22px | Checkboxes / menu rows, the stepper's value / fields, target cells / banners and form messages |
| `--radius-panel` | 24px, times 1.194 where the browser draws `corner-shape: superellipse(1.3)` | Panels and dialogs, from `sm` up; on phones panels are square and reach both edges |
| `--radius-pill` | 999px | Buttons, segmented options, rows, badges, the tab bar |
| `--spacing` | 0.25rem | The spacing unit; `p-4` is 1rem. Panels are 8 px apart |
| `--breakpoint-sm` | 40rem (640 px) | Panels get their radius and 20 px side padding |
| `--breakpoint-md` | 57.8125rem (925 px) | Side navigation replaces the tab bar |
| `--breakpoint-lg` | 77.5rem (1240 px) | The right column appears beside the 640 px reading column |
| `--blur-glass` / `--blur-overlay` | 17px / 15px | Behind the tab bar / behind a dialog |
| `--ease-out` | cubic-bezier(0.22, 1, 0.36, 1) | Things that travel ("Motion") |
| `--animate-tab` / `tab-bar` / `pop` / `fade` / `sheet` / `dialog` / `skeleton` / `spin` / `draw` | 300 / 300 / 300 / 200 / 150 / 150 / 1000 / 500 / 400 ms | The animations of "Motion", with their keyframes |

Every namespace is reset with `initial` before the tokens are declared, so a utility that is not a token (`bg-red-500`, `shadow-xl`, `font-mono`, `rounded-full`) fails the build with "Cannot apply unknown utility class".

### Icons

Icons work as on dtf.ru. One sprite file, `icons.svg`, holds a `<symbol id="icon-<name>">` per icon, and a page draws one with `<svg class="icon" width="24" height="24" aria-hidden="true"><use href="…/icons.svg#icon-<name>" /></svg>`. No template holds an icon's paths. Charts are not icons and keep their own SVG.

- Drawing: a 24 by 24 grid, a stroke of 2 with round caps and joins, and ink that ends 2 to 4 units from the edge. The tab bar has its own set, `<name>-thin`: a 28 by 28 grid, a stroke of 2, so lighter, and at most 18.6 units of ink. Status icons are filled discs with the sign cut out in `accent-ink`.
- WTrain draws its own paths. `docs/design/dtf-map.json` ("icons") names the DTF icon each one follows, or, where DTF has no such icon, the one it takes its weight and size from. `fidelity.spec.ts` measures the ink and the stroke of each against that icon.
- Sizes: 28 in the tab bar; 24 in the side bar, the set list, the stepper, banners and form messages; 22 in a select and in a dialog's close button; 20 in insight cards; 16 beside a label in a control and in a field's error.
- Which sign: a cross in a disc for an error, an exclamation mark in a disc for a warning (offline, signed out, not saved), a tick in a disc for saved and done.
- Colour is `currentColor`, taken from the text around the icon. The class a parent puts on an icon may set `color` too.
- In the app: `AppIcon` in `shared/ui` with the props `name` (typed by the sprite's names) and `size`. The sprite is a copy of `docs/mockups/icons.svg` in `frontend/src/shared/ui/icon/`, imported with `?no-inline`: Vite would turn so small a file into a `data:` URI, and browsers refuse `<use>` from one. `make spec-check` compares the two files. The build gives the sprite a hashed name under `assets/`, so it is cached like every asset, and the service worker precaches it for offline use.
- The mockups put the sprite inside each page, because browsers also refuse an external `<use>` over `file://`.

### Charts

There is one chart, `chart`, and both screens use it. It follows the one dtf.ru draws for its post statistics: one colour, hairlines with their labels at the right edge, no frame, and a readout above the plot in place of a floating tooltip. There is no table view; the owner decided that.

- The readout is a muted date (`text-xs`) over the value (`text-sm`, bold, `accent`). It has its own room above the plot, so it never covers the data. It is centred on its point and stops at the edges of the chart.
- At rest it shows the last point. Moving a mouse over the chart, or a finger along it, picks the nearest point by its x, so nobody has to hit a dot; of two sessions on one day, the height decides. A tap keeps its value until the next tap elsewhere. A mouse that leaves, and Escape, bring back the last point. Dragging up or down still scrolls the page (`touch-action: pan-y`). A 2 px vertical line and a filled dot mark the picked point.
- The line is a monotone curve: it passes through every value and never rises above or falls below its neighbours. Only the points carry values; the curve between two weeks or two sessions only joins them, and the cursor stops at points alone. The wash under it goes from 10 % accent to nothing.
- WTrain adds what DTF has no need for: a hollow dot on a new best and dashes where nothing final was measured, which are a long break and the current week. The line is 2 px, not 1, to be read at arm's length.
- Everything is placed in percent of the plot: the paths in an SVG that stretches (`preserveAspectRatio="none"`, `non-scaling-stroke`), dots and labels as HTML over it. So one drawing fits every width and text keeps its token size.
- `docs/mockups/mockup.js` makes the mockups behave this way. The app's is `LineChart`; `WeekBars` and `ProgressChart` only map their data to points.

### Motion

Motion answers a touch or shows where something came from, and it is short. The values are those of dtf.ru's stylesheet, except the chart, which DTF does not animate. A number that changes, a row that appears and a new screen do not move: the owner is mid-set and should not wait for the page.

| Where | Motion | Token or value |
| --- | --- | --- |
| Buttons, links, menu rows | None: hover and press change the colour at once, as in DTF | none |
| Segmented option, checkbox, text field | Background, border and halo change in 100 ms | `duration-100 ease-linear` |
| Tab bar | The tapped icon dips to 0.86, grows to 1.18 and settles; the bar follows slightly. 300 ms | `--animate-tab`, `--animate-tab-bar` |
| A set is logged | Its green tick pops in, once, in 300 ms (`set-list__icon--new`). The ticks the screen opens with stand still, and the row does not move | `--animate-pop` |
| Dialog, exercise picker | The backdrop fades in over 200 ms. The window slides up from the bottom on phones and grows from 0.9 from `sm` up, in 150 ms. It closes at once | `--animate-fade`, `--animate-sheet`, `--animate-dialog` |
| Banner, form message, field error | Fades in over 200 ms | `--animate-fade` |
| Skeleton | Fades between full and half strength, 1 s each way | `--animate-skeleton` |
| Busy button | The spinner turns twice a second | `--animate-spin` |
| Chart, first shown | The line, wash and dots are uncovered from left to right in 400 ms, once; new data does not replay it | `--animate-draw` |
| Chart, point picked | The vertical line and the dot glide to the next point in 100 ms; the readout changes at once | `--ease-out` |

- Only transform, opacity, colour and `clip-path` move, plus the chart's cursor. Nothing pushes other content around.
- An animation never delays input or a save, and nothing waits for one to end.
- Under `prefers-reduced-motion: reduce` every duration is 0 (`base.css`, with `!important`, or a component's own transition wins over the base layer): the end state shows at once, and the skeleton and the spinner stand still. A busy button also has `aria-busy`, so nothing depends on motion.
- `mockup.js` and the mockups' styles show the chart, the tab bar, the segmented control, the dialog and the skeleton. The rest have no moving mockup; this table is their specification.

## Components and BEM blocks

A Vue component holds its own markup, logic and styles (ADR-0020). Its root element's class is its BEM block. Its template uses only that block's classes, elements and modifiers. Its rules live in its own `<style scoped>` block, which begins with `@reference "@/shared/ui/tailwind.css";` and composes token utilities with `@apply`. It uses other blocks only through their components, and places a child component only by putting one of its own element classes, limited to placement, on the child's tag. Modifiers are toggled with object syntax in `:class` (`{ 'button--busy': busy }`), never by concatenating strings, so `check-styles.mjs` can see every class.

The table lists every block; each is on at least one mockup. A component's style block starts from `docs/mockups/src/styles/blocks/<block>.css`, without the `@layer components` wrapper. `docs/design/dtf-map.json` names the DTF component each block follows. The Feature column names the feature that built the component; F-057 restyles all of them, and builds those it is named for. The Slice column says where each component lives (06-architecture.md, "Frontend slices"); `shared/ui` components each have their own folder named after the block (`shared/ui/stepper/NumberStepper.vue`).

| Block | Elements and modifiers | Component | Slice | Feature | Used on |
| --- | --- | --- | --- | --- | --- |
| `app-shell` | `__skip`, `__header`, `__header--focused`, `__brand`, `__body`, `__main`, `__main--focused`, `__columns`, `__column--wide`, `__column--narrow` | `AppShell.vue` | `widgets/app-shell` | F-011 | Every signed-in route |
| `icon` | none; the props `name` and `size` choose the drawing and the size ("Icons") | `AppIcon.vue` | `shared/ui` | F-057 | Every icon |
| `nav-bar` | `__bar`, `__item`, `__item--active`, `__icon`, `__icon--thin` (the tab bar's own icons), `__label` (for screen readers only under `md`) | `NavBar.vue` | `widgets/app-shell` | F-011 | Tab bar under `md`, side bar from `md` |
| `page-header` | `__eyebrow`, `__title`, `__meta`, `__actions`, `--compact` | `PageHeader.vue` | `shared/ui` | F-005 | Every screen |
| `panel` | `__header`, `__title`, `__meta`, `__link`, `__body`, `__footer`, `--flush`, `--joined` (right under the page header), `--aside` (in the right column) | `AppPanel.vue` | `shared/ui` | F-005 | Every grouped section |
| `button` | `__label` (keeps a long name that wraps off the edges), `--primary`, `--secondary`, `--small` (34 px high with a 48 px hit area), `--on-header` (white and raised where a phone's page header is tinted), `--large`, `--block`, `--busy` (a spinner in place of the label, same size and colour) | `AppButton.vue` | `shared/ui` | F-005 | Everywhere |
| `badge` | muted; `--pr` in ink | `AppBadge.vue` | `shared/ui` | F-005 | "next", "New best", trend reliability |
| `stat` | `__label`, `__value`, `__unit`, `__delta`, `--text` (words where the number is missing), `--hero`, `--aside` (smaller text in the right column) | `StatValue.vue` | `shared/ui` | F-005 | Hero target, exercise stats |
| `stat-grid` | none | `StatGrid.vue` | `shared/ui` | F-005 | Exercise progress header |
| `target-sets` | `__set`, `__index`, `__reps` | `TargetSets.vue` | `entities/analytics` | F-042 | Hero, Next time, the sets of a workout |
| `since-list` | `__item`, `__name`, `__last`, `__days`, `__days-unit` | `SinceList.vue` | `pages/today` | F-042 | Today |
| `insight-list` | `__item`, `__item--pr`, `__item--trend-down`, `__icon`, `__text`, `__headline` (the card's link), `__detail` (also each line of Breaks, which has no headline) | `InsightList.vue` | `entities/analytics` | F-042 | Today, Breaks |
| `chart` | `__readout`, `__date`, `__value`, `__plot`, `__grid`, `__tick`, `__label`, `__label--wide` (with a year), `__drawing`, `__svg`, `__fade`, `__fade--end`, `__line`, `__line--dashed`, `__best`, `__cursor`, `__dot`, `--tall`, `--active` | `LineChart.vue` | `shared/ui` | F-057 | Today, Exercise progress |
| `chart-legend` | `__key`, `__best`, `__break` | `ChartLegend.vue`, with the note on sessions left out | `pages/exercise-progress` | F-057 | Exercise progress |
| `trend-note` | `__text`, `__meta` | `TrendNote.vue` | `pages/exercise-progress` | F-043 | Exercise progress |
| `data-table` | `__head`, `__head--numeric`, `__row`, `__row--gap`, `__cell`, `__cell--numeric` | `DataTable.vue` | `shared/ui` | F-005 | Sessions |
| `set-list` | `__item`, `__item--current`, `__item--upcoming`, `__item--failed` (F-031, its icon in `negative`), `__item--logged` (takes the fill under the pointer), `__row` (a button for a logged set), `__index`, `__result` (the value, load and side, which wrap in a narrow row), `__value`, `__unit`, `__detail`, `__status`, `__icon`, `__icon--saved`; a small Retry `AppButton` follows a refused set (F-031) | `SetList.vue` | `pages/log` | F-017 | Log session |
| `stepper` | `__label`, `__target`, `__control`, `__button`, `__value`, `__unit`, `--compact` (one row; the visible label is short, "Set 1", and the accessible name full) | `NumberStepper.vue` | `shared/ui` | F-005 | Log session, workout edit, exercise form |
| `segmented` | `__legend`, `__options`, `__option`, `__option--selected`, `__label`, `__tick`, `__hint` (why the choice is locked; its options then take DTF's disabled button, half opacity), `--tight` (RIR: six options on one row of a phone, from 360 px) | `SegmentedControl.vue` | `shared/ui` | F-005 | RIR, side, the Log screen's exercise, units, theme, exercise form |
| `rest-timer` | `__label`, `__time`, `__time--over`, `__actions`, `__button`; one row on top of the `action-bar` | `RestTimer.vue` | `pages/log` | F-018 | Log session |
| `action-bar` | `__primary` (its rows sit side by side on a phone held sideways), `__secondary` | `ActionBar.vue` | `shared/ui` | F-005 | Log session |
| `connection-banner` | `__icon`, `__link`, `--offline`, `--syncing`, `--signed-out`, `--failed` | `ConnectionBanner.vue` | `widgets/app-shell` | F-031 | Every signed-in route |
| `visually-hidden` | none | `VisuallyHidden.vue` | `shared/ui` | F-005 | Text for screen readers only |
| `form` | `__row` (short fields side by side), `__wide` (a field that keeps the whole row on phones), `__actions` | `AppForm.vue` | `shared/ui` | F-057 | Every form |
| `form-field` | `__label`, `__hint`, `__error` (with `__icon`); the control sits in the default slot | `FormField.vue` | `shared/ui` | F-008 | Every labelled control |
| `text-input` | `__input`, `__action` (a text button inside the field: "Show", "Copy"), `--invalid`, `--empty` (an empty date, muted like a placeholder), `--multiline` (a textarea, F-019). Text, password, search, `date` (F-046) and `datetime-local` | `TextInput.vue` | `shared/ui` | F-008 | Every form, History |
| `select-input` | `__input`, `__icon`; the time-zone search (Reka UI `Combobox`) adds `__content`, `__option`, `__option--selected`, `__tick`, `__empty` | `SelectInput.vue`, `TimeZoneSelect.vue` | `shared/ui`; `TimeZoneSelect` in `features/edit-profile` | F-009 `TimeZoneSelect`, F-011 `SelectInput` (language) | Setup, Settings, History |
| `checkbox-group` | Native checkboxes in a `fieldset`, or one without it ("Show archived"): `__legend`, `__options`, `__option`, `__input`, `__tick`, `__error` (with `__icon`, described on the group) | `CheckboxGroup.vue` | `shared/ui` | F-010 | Security, Exercises |
| `form-message` | `__icon`, `__text`, `--error`, `--success` | `FormMessage.vue` | `shared/ui` | F-008 | Login, Setup, Settings, Security |
| `login` | `__panel` (at most 24 rem), `__title` | `LoginPage.vue` | `pages/login` | F-008 | Login |
| `skeleton` | `__bar` | `AppSkeleton.vue` | `shared/ui` | F-011 | A panel that loads |
| `error-state` | `__message` (the envelope's message, or `common.offline_uncached` without an answer, F-032), `__icon`; the "Try again" `AppButton` follows | `ErrorState.vue` | `shared/ui` | F-011 | A panel that failed |
| `empty-state` | `__message`, `__actions` (the default slot) | `EmptyState.vue` | `shared/ui` | F-012 | History, Exercises, Exercise progress, Not found |
| `dialog` | Reka UI `Dialog`: `__overlay`, `__content`, `__header`, `__title`, `__close` (a round button named "Cancel"), `__body`, `__actions` | `AppDialog.vue` | `shared/ui` | F-015, its first user (I12-1) | Exercise picker, Delete workout |
| `exercise-picker` | `__option`, `__name`, in a dialog without `__actions`: exercises sorted by days since; on the Log screen, those not in the workout (F-020) | `ExercisePicker.vue` | `features/pick-exercise` | F-015 | Today, Log session |
| `checklist` | `__item`, `__icon`, `__icon--done`, `__task` (the row's link or button), `__status` | `FirstRunChecklist.vue` | `pages/today` | F-042 | Today, first run |
| `workout-sets` | One exercise's sets: `target-sets` to read; in Edit, compact steppers and `__add` | `WorkoutSets.vue` | `pages/workout` | F-019 | Workout |
| `session-summary` | The comparison with last time (M-10), one `stat` per exercise; `__badge` places its "New best" or "First session" `AppBadge` | `SessionSummary.vue` | `pages/workout` | F-045 | Workout |
| `workout-list` | `__month` (a month's section), `__heading` (its sticky `h2`), `__items`, `__item`, `__link` (the date), `__exercises`, `__exercise` | `WorkoutList.vue` | `pages/history` | F-046 | History |
| `row-list` | `__item`, `__text`, `__title`, `__name`, `__detail`, `--stacked` (the button under a long text, Data); each row's action, the `action` slot, is described by its name. Replaces `token-list` (`TokenList.vue`) and the Exercises list's own styles | `RowList.vue` | `shared/ui` | F-057 | Exercises, Security, Data |
| `link-list` | `__link`, `__icon` | `LinkList.vue` | `pages/settings` | F-057 | Settings |

Every component has a Storybook story per state (default, loading, empty, error, and each modifier), run as browser tests with the a11y addon (07-testing-strategy.md).

## Responsive rules

The page frame is DTF's, with its three breakpoints:

| Width | Layout |
| --- | --- |
| Under `sm` (640 px) | One column. Panels are square, reach both edges of the screen and have 16 px side padding |
| From `sm` | The column is 640 px wide and centred; panels get their radius and 20 px side padding |
| From `md` (925 px) | The 220 px side bar replaces the tab bar; the action bar sits in the flow |
| From `lg` (1240 px) | The right column, 300 px of panels, appears beside the reading column, which stays 640 px wide. The whole frame is at most 1280 px wide |

The header is 60 px high and stays at the top at every width, except the focused layout's on a screen too short for the action bar to stay (below). Under `lg` the panels of the right column follow those of the reading column. Both columns belong to the shell: a page renders into the reading column and puts the panels of the right one there with `<Teleport defer to="#aside">`. The tab bar floats over the page, so `app-shell__main` has 80 px of bottom padding under `md`. The focused layout has no tab bar and no such padding: on the Log screen the action bar is the last part of the column and sticks to the bottom edge, so it never covers what is above it, however many buttons it holds. On a screen up to 480 px high and at least 640 px wide, such as a phone held sideways, it sticks as well, also from `md`. Under 640 px wide and up to 24 rem high (384 px, more with enlarged text), as in a zoomed window, it sits in the flow and the tinted page header scrolls away, because bars that stay would leave no room for the sets. `stat-grid` has two columns, four from `sm`, and one under 15 rem.

The focused layout (Log session, Setup, Login) is the reading column alone: no navigation and no right column at any width. A route opts in with `meta: { focused: true }`. On phones the page header of Log session and Setup is the tinted bar itself, and the shell's own header is hidden.

A dialog is a sheet at the bottom edge of the screen under `sm` and a centred window, at most 520 px wide, from `sm`. Content never scrolls horizontally at 320 px. An exercise name can be 80 characters long, so a button or option that holds one wraps instead of growing past the screen. A table wider than the screen scrolls inside its panel with the first column sticky. Text sizes do not change between breakpoints.

## Themes

Light is the default. `data-theme="light"` or `"dark"` on `<html>` selects the raw variables; `theme = system` sets the attribute from `matchMedia('(prefers-color-scheme: dark)')` and follows its changes. An inline script in `index.html` sets the attribute from `localStorage['wtrain.theme']` before first paint so there is no flash; the composable `useTheme` keeps `localStorage`, the attribute and the profile in step. The dark theme is DTF's own dark palette, not an inversion: text is a soft grey instead of white, the accent is lighter, and the primary button's fill is darker than the accent so its white label keeps 4.5:1 (deviation D1). Charts read their colours from CSS variables, so a theme change needs no re-render.

## Accessibility

The target is WCAG 2.2 level AA, checked by axe in Storybook tests and in every e2e journey (`@axe-core/playwright`, zero violations allowed) and by the manual checks below before a release.

Structure. Each view has one `h1` (the page title); panel titles are `h2`. Landmarks: `nav` (labelled "Main"), `main` (with `id="main"` and a "Skip to content" link as the first focusable element), and `header` per page. Route changes move focus to the `h1` and announce the new title through a polite live region in `AppShell.vue` (`useAnnouncer` from `shared/lib`), and name the document "{page} · WTrain" (`app.document_title`). The first load leaves focus at the top, on "Skip to content" (`nav.skip`). The navigation's labels are `nav.label` ("Main"), `nav.today`, `nav.history`, `nav.exercises` and `nav.settings`.

Keyboard. Everything is reachable and operable with the keyboard in a logical order. The stepper value is a `role="spinbutton"` with `aria-valuenow`, `aria-valuemin`, `aria-valuemax` and `aria-valuetext` ("9 reps"); Arrow Up and Down change it by one step, Page Up and Down by five, Home and End jump to the bounds, and typing digits replaces the value. `segmented` controls are radio groups (Reka UI `RadioGroup`): Tab enters the group, arrows move the selection. Dialogs trap focus, close on Escape and return focus to the control that opened them. Keyboard focus is a 2 px `focus` outline with a 2 px offset, through `:focus-visible`, in both themes (deviation D6). Text fields and selects show DTF's own focus in its place, for pointer and keyboard alike: an `accent` border and a 3 px halo.

Target size. At least 24 by 24 CSS pixels everywhere (WCAG 2.5.8), and 48 by 48 for the stepper buttons, set rows, segmented options, the rest timer's buttons and every action on the log screen. A control that DTF draws smaller keeps its drawn size and gets a larger hit area around it (an `::after` box). A focused control is never hidden behind a sticky bar (WCAG 2.4.11): `base.css` sets the page's scroll padding to the header and the bar at the bottom: the tab bar, or the action bar at the height it has, and History's links add the height of the month above them.

Colour and text. Text has a contrast of at least 4.5:1 ("Colour"). A field's edge does not reach the 3:1 of WCAG 1.4.11: like DTF's, it is a pale fill with an almost invisible border. This is an accepted exception, because every field has a visible label above it, and hover and focus draw a clear border. Status is never conveyed by colour alone: saved sets have an icon and text, "Waiting to sync" is a word, a new best on the chart is a hollow dot and the readout names it in words. Text resizes to 200 % without loss: rem breakpoints follow the browser's text size, so a window under 19 rem wide is a phone with enlarged text. There a stepper's value gives way to its buttons and the "Sessions" table scrolls inside its panel. Under 15 rem (a 360 px phone past 150 %) the value stands above the buttons, the stats stack and headers wrap (I57-3). The layout reflows at 320 px (WCAG 1.4.10). Motion is short and is removed under `prefers-reduced-motion` ("Motion").

Charts. A chart is one stop for the keyboard with `role="slider"`: its name is the summary sentence, and its `aria-valuetext` is the readout ("Nov 30 · After 17-day break: 37 reps"). The arrow keys move point by point, Home and End go to the first and last, and Escape returns to the last. So every value a pointer can reach is reachable and announced without one, however many points there are. The drawing itself is `aria-hidden`.

Screen reader copy. Icons are `aria-hidden` unless they are the only content of a button, in which case the button has an accessible name (the stepper's "One rep fewer" and "One rep more"). Live updates (set saved, sync state, rest over) go through one polite live region; errors that block a form go through an assertive one and also move focus to the form message.

Manual release checks, recorded in the release PR: VoiceOver on iOS Safari logs a full session; NVDA with Firefox creates an exercise and reads the Exercise progress table; keyboard only completes first-run, creating an exercise and logging; 200 % zoom and 320 px width on Today and Exercise progress.

## The mockups

`docs/mockups/` holds static pages generated by `build_mockups.py`. Their training numbers come from `tools/reference/expected/reference.json` and the history fixture, and their words from `en-US.json`, so nothing on them is typed twice. Every block of "Components and BEM blocks" is on at least one page.

| Pages | Screen |
| --- | --- |
| `dashboard`, `-active`, `-first-run`, `-picker`, `-loading`, `-error` | Today and its states; `-picker` has the exercise picker open |
| `log-session`, `-load`, `-offline`, `-finish` | Log session: set 3 of 5, a one-sided exercise with added weight, set 3 without a connection, and after the last set |
| `workout`, `workout-edit`, `workout-delete` | Workout: reading, Edit, and the open dialog |
| `history`, `history-empty` | History |
| `exercises`, `exercise-form`, `exercise-form-edit`, `exercise-progress`, `exercise-progress-empty` | Exercises, a new exercise, the edit form of one with sets, Pull-up's progress, and an exercise without sessions |
| `settings`, `security`, `data` | The settings screens |
| `login`, `login-error`, `setup`, `setup-profile`, `not-found` | The rest |

Append `?theme=dark` to a page for the dark theme. `npm run build` in that folder regenerates the pages and `dist/app.css` with the real Tailwind build; `npm run lint:css` runs Stylelint and the mockups' own `check-styles.mjs`. The styles sit in one CSS file per block under `src/styles/blocks/`. That layout belongs to the mockups only: in the app each block's rules live in its component's `<style scoped>` block (ADR-0020). `screenshots/` has every page at 390 and 1280 px in both themes.

`fidelity.spec.ts` compares the rendered blocks with DTF's measurements, and the `design-reviewer` agent compares the pages with DTF by eye. The mockups are the reference for layout, hierarchy and look. Where this document and a mockup disagree, this document wins and the mockup is fixed.
