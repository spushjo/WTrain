# 05 UX and design

This document defines what the owner sees and does: the routes, the user flows, every screen with its states and copy, the design tokens, the component inventory with BEM blocks, the responsive rules, the themes, and the accessibility contract. The static mockups in `docs/mockups/` are built from these tokens and blocks and are the visual reference.

Read this when you build or change any screen, component, block stylesheet, token or user-facing string, or when you write a component, Storybook or e2e test.

## Design direction

WTrain is a tool used standing up, between sets, often with sweaty hands, in a basement gym with bad signal. Visual direction v2 (ADR-0023) takes the measured design language of a large reading-first site (the dtf-research capture that ADR-0023 cites) and applies it to that use: one dense reading column, white islands on a grey canvas, pill-shaped controls, near-monochrome colour with one accent, and almost no motion. Where the research falls short of what a training log needs, WTrain does better and the deviation is recorded in ADR-0023. The research supplies measurements and patterns only; its name, logo, icon geometry, illustrations, emoji and content stay out.

Targets are large: at least 48 by 48 CSS pixels for anything used during a workout and 44 elsewhere. The number that matters on each screen is the one hero number, set in `num-hero`, and nothing else on that screen is larger. Text reaches 4.5:1 and control borders and focus indicators 3:1 in both themes and all three accent presets. There is one accent colour per preset; it marks every interactive thing (links, the primary button, the active nav icon, selected borders, the data series and the focus ring) and nothing else. Status colours (positive, caution, negative) always come with an icon or a word, never alone. Selection is a wash, a 2 px accent ring and a check, never colour alone.

Type uses three families, all self-hosted under the SIL Open Font License from `@fontsource`. Roboto (400, 500 and 700) sets all text; hierarchy comes from weight and colour rather than size, and the largest text style is the 22 px dialog title. Atkinson Hyperlegible Next 700 with tabular figures sets every number read at arm's length (`--font-numeric`), because Roboto's zero is unslashed and "10" must read at a glance. Barlow Condensed 600 is kept for the WTrain wordmark and the app icon only.

Islands carry content: `wt-surface` panels with a 24 px radius (a superellipse where `corner-shape` is supported) separated by 8 px of `wt-bg` canvas, never by shadows or borders. Under 640 px they run edge to edge without a radius. Every control is a pill whose radius equals its height. Only floating things have a shadow: the tab bar, the action pill, the rest timer, popovers, toasts and dialogs. The bars are frosted glass (`wt-glass` with `blur-glass`).

The following patterns are excluded and REVIEW.md treats them as blocking: purple or multi-stop gradient accents; a cream, beige or off-white page background (`wt-bg` is a neutral grey); Inter, or a system font standing in for Roboto; shadows on cards or panels; numbered section labels such as "01 / 02"; monospace or italic text used as an accent; a card inside a card; a coloured stripe down one side of a card; and dense dashboard grids (every screen is one reading column, with an optional rail from 1240 px). The pill shape, excluded by ADR-0018, is now the control shape; `rounded-full` is no longer rejected, while arbitrary radii still are.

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

Every screen below lists its purpose, its layout at the two widths the mockups use (390 px phone, 1280 px desktop), its states and its exact en-US copy. Copy is stored in `internal/i18n/translation/en-US.json` (shared by Go and the frontend, which loads it through `frontend/src/shared/i18n/index.ts`) under the keys shown in the right-hand column of each copy table; a key not listed here is named `<view>.<element>` after the view file. All dates are formatted with `Intl.DateTimeFormat('en-US')` in the profile time zone: short dates as `Dec 10`, long dates as `Sunday, December 13`, and times as `6:40 PM`. All counts use `Intl.NumberFormat('en-US')`. Rates use one decimal place.

Measure. The copy below is written for a reps exercise. For a timed exercise every `{value} reps` is rendered as the duration `m:ss` without the word (160 s is `2:40`), "reps in {n} sets" becomes "seconds in {n} sets", and "Total reps" becomes "Total time"; each such key has a `_time` sibling in `en-US.json` (for example `today.since_last_time`, "Last: {date}, {value}"), and `formatValue` in `src/shared/lib/units.ts` picks the key and the format from the exercise's `measure`; the caller names both keys in full (I7-4). A label without a value takes a `_time` sibling too where it names reps ("Set {n} reps" becomes "Set {n} time"); a phrase without the word ("Last time {total} in total") keeps its one key and takes the formatted value. Loads show with one decimal place in the profile's kg or lb (`formatMass`; 01, "Conventions"). F-019 created `units.ts` with the mass conversion; F-027 added `formatValue`, `formatMass` and the `_time` keys (I17-10, I19-3, I27-6).

Four states apply to every data screen and are not repeated below. Loading: the layout renders with each panel's title and a `skeleton` block in place of its body; no spinner is shown for loads under 300 ms (the skeleton appears only after a 300 ms delay, and carries "Loading…", `common.loading`, for screen readers). Error: the panel body is replaced by the `error-state` block with the API envelope's message and a "Try again" button (`common.retry`) that refetches. Offline with cached data: TanStack Query serves the cached data and the `connection-banner` shows (see Log session). Offline without cached data: the error state with "You're offline and this hasn't been loaded before." (`common.offline_uncached`). `ErrorState` takes the failed query's error and words both: a request that got no answer is the offline state. Queries use `networkMode: 'offlineFirst'`, so offline each read is tried once and the service worker may answer it from its cache (ADR-0007); a read that gets no answer is not retried and shows this state at once, and TanStack Query refetches it when the network returns (F-032).

### Login

A single centred card (at most 390 px, `layout-field-max`) with the WTrain wordmark, username and password fields, and a "Log in" primary button. No navigation. The password field has a "Show" toggle button. States: idle; submitting (button busy, fields disabled); invalid credentials (an inline `form-message--error` above the fields, focus moves to it); throttled (429, the message names the wait in whole seconds from `Retry-After`).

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

A two-step form in the focused layout (no navigation). Step 1 appears only when `must_change_password`; step 2 always. The step indicator is text ("Step 1 of 2"), not numbered badges. Step 1 has current password, new password (at least 12 characters, shown as a live hint, not an error, until submit) and confirm. Step 2 has the time zone (a searchable select of IANA zones, preselected from `Intl.DateTimeFormat().resolvedOptions().timeZone`) and units (`segmented`: Metric, Imperial). Submitting step 2 sends `PATCH /api/v1/profile` with `time_zone`, `unit_system` and `setup_completed: true`, then navigates to Today.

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

Mockup: `docs/mockups/dashboard.html`. Data: `GET /api/v1/analytics/dashboard` and `GET /api/v1/workouts/active`. Every analytics and prefill call from the frontend sends `as_of` as the browser's current time (`new Date().toISOString()`), so the numbers follow the device's clock and e2e specs can pin it (07-testing-strategy.md).

Phone layout, top to bottom: page header (eyebrow with the long date, title "Today"); the hero panel; "Since last trained"; "What changed"; "Workouts per week". Desktop: the hero and "Since last trained" in the wide column (7 of 12), "What changed" and "Workouts per week" in the narrow column (5 of 12).

The hero panel shows `next_session`: title "Next: {name}", a meta line "{days} days since last time", the target total as the hero number with "reps in {n} sets", a reason line, the per-set targets as `target-sets`, and two buttons: "Start {name, lowercased}" (primary) and "Choose another" (secondary, opens the exercise picker dialog sorted by days since). When an active workout exists, the hero is replaced by "Workout in progress" with the exercise names, the start time and "Resume" (primary, to `log`); it needs only the active workout, so offline it shows from the cache even when the exercise list was never loaded (F-032). When `next_session` is null but exercises exist, the hero shows "Pick an exercise to start" with "Choose another", which opens the picker. For a timed exercise the hero number, the reason's `{last}` and each `target-sets` cell read `m:ss`, and the unit is "seconds in {n} sets" (`today.target_unit_time`).

The reason line comes from `next_session.reason_key`:

| `reason_key` | Copy | Key |
| --- | --- | --- |
| `ns.reason.last_plus_one` | Last time {last}. One more rep than that. | `ns.reason.last_plus_one` |
| `ns.reason.last_plus_one` (timed exercise) | Last time {last}. Five seconds more than that. | `ns.reason.last_plus_one_time` |
| `ns.reason.best_of_last3` | Last time {last}. Matches your best of the last 3 sessions. | `ns.reason.best_of_last3` |
| `ns.reason.reentry` | Last time {last}. It has been a while, so repeat it. | `ns.reason.reentry` |

"Since last trained" lists `days_since` in the order the API returns (days descending): the name, a `badge--neutral` "next" on the suggested exercise, "Last: {short date}, {value} reps" (from `last_local_date` and `last_value`) and the days as a large number with the unit "days" ("day" for 1; for 0 only the word "today", without a number; `today.since_days`). "All exercises" links to `exercises`. Exercises listed in `next_session.not_trained_yet` appear at the end with "Not trained yet" instead of a number.

"What changed" renders `insights` (cards 2 to 5; card 1 is the hero) in the order returned, as `insight-list` items with an icon, a headline and a detail line. The headline is a link built from `link.route` and `link.params`, and the detail line is its accessible description (`aria-describedby`), so the link's name stays the headline. `{value}` and `{last_value}` read `m:ss` for a timed exercise, whose measure Today takes from the exercise list. Keys, parameters and copy per `kind` are in 03-analytics.md, "Insight cards". When no card qualifies, the panel is not rendered.

"Workouts per week" is a bar chart of `weekly` (12 ISO weeks, oldest first): one bar per week, the current incomplete week drawn as an outlined bar, a hairline grid, the y axis in whole workouts, x labels on every other week. Every week has a bar, a week without workouts a bar of zero height, and each bar's `<title>` reads "Week of {date}: {n} workouts" ("… so far" for the current week). The SVG's own title reads "Workouts per week from the week of {from} to the week of {to}: {first} in the first week, {last} so far in this one." The note below the chart reads "This week so far: {n}. The outlined bar is a week that isn't over yet." "Show as table", a button in the panel header, toggles a `data-table` with Week (`Week of Dec 7`) and Workouts in place of the chart and its note, and then reads "Show as chart".

First run. When `first_run.has_workouts` is false the hero and the analytics panels are replaced by a checklist panel titled "Get started" with two rows: "Add an exercise" (to `exercise-new`; ticked when `has_exercises`), "Log your first workout" (a button that opens the exercise picker; disabled until an exercise exists). Each row is a link or button with a status word ("Done" or "To do"), not a coloured dot; the word is the control's accessible description. Until the first workout, the checklist is the only way to start one from Today.

| Element | Copy | Key |
| --- | --- | --- |
| Hero title | Next: {name} | `today.next_title` |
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
| Weekly note | This week so far: {n}. The outlined bar is a week that isn't over yet. | `today.weekly_note` |
| Weekly chart | the titles above · Show as table · Show as chart | `today.weekly_chart`, `today.weekly_bar`, `today.weekly_bar_so_far`, `today.show_table`, `today.show_chart` |
| Weekly table | Week · Workouts · Week of {date} | `today.weekly_week`, `today.weekly_workouts`, `today.week_of` |
| Checklist | Get started · Add an exercise · Log your first workout · Done · To do | `today.checklist_title`, `today.checklist_add`, `today.checklist_log`, `today.checklist_done`, `today.checklist_todo` |

### Log session

Mockups: `docs/mockups/log-session.html` and `docs/mockups/log-session-offline.html`. This is the focused layout: the main column is the 640 px reading column on every screen size, and the primary action floats at the bottom of the viewport in a glass pill under 925 px (`action-bar`) and sits in the flow from 925 px.

The page header has the eyebrow "Workout · target {total} reps", the exercise name as title and a "Finish" ghost button. When the workout has more than one exercise, a `segmented` "Exercise" row under the header lists them in position order and switches between them; the latest added is selected, and the choice is the query string's `exercise` (the workout exercise's id), so a reload keeps it. Switching shows that exercise's logged sets and continues at its next set; a correction left open stays behind (F-020, I20-2).

"Add exercise" opens the exercise picker without the exercises already in the workout, and is left out when none remains (I20-1, I20-3). Picking one makes a UUIDv7 id and queues `PUT /api/v1/workout-exercises/{id}` at the next position through the outbox; the exercise shows and is selected at once, from the outbox until the server has it, like a set (ADR-0007). While online, the screen reads the prefill and `GET /api/v1/exercises/{id}` of every active exercise, so one switched to or added without signal opens from the cache (I20-4).

The set list shows every planned set (`Prefill.sets`, `default_sets` rows): logged sets with their value and a check icon (accessible text "Saved"), a set still in the outbox with the word "Waiting to sync" in caution colour, the current set highlighted with the accent wash and "Now", and upcoming sets with their target in muted weight. Tapping a logged set opens it in the stepper for correction (a second `PUT` with the same id).

The stepper shows the value for the current set, prefilled from `Prefill.sets[position]`; minus and plus change it by 1 (by 5 seconds for timed exercises, by 2.5 kg or 5 lb for load). It also accepts typing: focusing the value selects it and a numeric keypad opens (`inputmode="numeric"`). The label reads "Set {n} reps" with the hint "Last time {total} in total"; a timed exercise shows the value as `m:ss` without a unit under "Set {n} time". For unilateral exercises a `segmented` "Side" with "Each side · Left · Right" follows, starting at the planned side (Each side for a target); a load stepper follows that: "Load" for `load_mode = external`, and "Added load" for bodyweight, where 0 stores `load_g` null. Both are `stepper--compact` in the profile's units and start at the planned load, else the load of the set before (I27-1, I27-2, I27-4, I27-5). Logged rows show a load ("60.0 kg", or "+10.0 lb" when added) and the side when it is Left or Right. "Reps left in the tank (optional)" is a `segmented` with Skip, 0, 1, 2, 3, 4+ (stored as `rir` null, 0–4; "4+" stores 4); Skip is selected by default and the choice resets after each set.

The rest timer appears after the first logged set and counts down from `Prefill.rest_target_s`, with "+30 s" and "Skip". At zero it switches to `rest-timer--done`, reads "Rest over", and calls `navigator.vibrate(200)` where available. The timer is advisory: logging is never blocked by it. Its time is not announced every second (`aria-live="off"`); "Rest over" is announced once through the app's polite live region.

The primary button reads "Log set {n} · {value} reps". After the current exercise's last planned set it reads "Finish {name}", or "Finish workout" once the workout has more than one exercise, and the secondary buttons "Add another set" and "Add exercise" follow it. Finishing sends one `PATCH /api/v1/workouts/{id}` with `ended_at` and navigates to `workout`.

Offline. When `navigator.onLine` is false or the last request failed with a network error, the `connection-banner--offline` shows at the top of the main column, above the page header, on every signed-in screen: "Offline — {n} sets waiting to sync. Keep logging; nothing is lost." When connectivity returns, it switches to `connection-banner--syncing` "Syncing {n} sets…" while the outbox replays, and disappears when the outbox is empty; an ordinary online write never shows it (R3-10). If a replayed request fails with a 4xx other than those ADR-0007 handles itself (401, 403 `csrf_failed`, 404 on a `DELETE`), the banner becomes `connection-banner--failed`: "{n} sets couldn't be saved." with "Review", which opens the screen the write was made on, and the affected rows show "Not saved" with a "Retry" action (F-031, I31-4). When the session has ended and a fresh one cannot be had, `connection-banner--signed-out` links to the login screen: "Signed out — log in again to sync {n} sets. Nothing is lost." (R3-9). `{n}` counts every queued write (I31-6). The banner has no live role; a change of state is announced once through the polite live region (I31-8).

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
| Timer | Rest after set {n} · +30 s · Skip · Rest over | `log.rest_label`, `log.rest_add`, `log.rest_skip`, `log.rest_done` |
| Primary | Log set {n} · {value} reps · Finish {name} · Finish workout (F-020) | `log.log_set`, `log.log_set_time`, `log.finish_exercise`, `log.finish_workout` |
| Secondary | Add another set · Add exercise (F-020) | `log.add_set`, `log.add_exercise` |
| Exercise switch (F-020) | Exercise | `log.exercise_legend` |
| Offline | Offline — {n} sets waiting to sync. Keep logging; nothing is lost. | `sync.offline` |
| Syncing | Syncing {n} sets… | `sync.syncing` |
| Failed | {n} sets couldn't be saved. · Review | `sync.failed`, `sync.review` |
| Signed out (R3-9) | Signed out — log in again to sync {n} sets. Nothing is lost. | `sync.reauth` |

Plural forms ("1 set", "{n} sets") use vue-i18n pluralization in every key that takes `{n}`.

### Workout

Shows one workout: the date and time in the workout's own time zone (with the zone name when it differs from the profile's), each exercise with its sets, the notes and the bodyweight. After finishing, it opens with the summary panel on top: for each exercise "{value} reps, {delta} vs last time" and a "New best" badge when `is_pr` (`WorkoutSummaryReport`). A first session reads "{value} reps" with a neutral "First session" badge instead. A timed exercise reads its value and change as `m:ss` ("2:40, +0:10 vs last time"), a fall takes a true minus, and an exercise without a value is left out. The panel shows on every visit to the screen, not only after Finish, has its own loading and error states so the sets show whatever the summary does, and is left out when no exercise has a value (I45-1, I45-3). "Edit" switches the sets to steppers and exposes notes, bodyweight and the start time (the time zone of a workout is fixed when it is created); "Delete workout" asks for confirmation in a dialog ("Delete this workout? Its sets are deleted too. This can't be undone.").

Layout, top to bottom: the page header (eyebrow "Workout", the long date as title, the time as meta, followed by " · {zone}" when the zone differs from the profile's, and "Edit" as its action); the summary panel (`session-summary`, F-045); one panel per exercise listing its sets (`workout-sets`); the "Notes and bodyweight" panel; "Delete workout" as a ghost button, kept out of the header so the date fits at 390 px (I19-6). Edit puts the sets on compact steppers (reps, or `m:ss` in 5 s steps for a timed exercise) with "Add set", and turns the details panel into a form: "Start time" (a `datetime-local` read and written in the workout's zone), "Notes" (`text-input--multiline`) and "Bodyweight (kg)" or "(lb)" (a decimal text input in the profile's units), with "Save" and "Cancel". Save sends only what changed through the outbox: each changed or added set as a `PUT` (an added set has `completed_at` null and the next position), then one `PATCH`. Load and side are kept as logged and are not shown on this screen yet (I19-4, I27-3).

| Element | Copy | Key |
| --- | --- | --- |
| Eyebrow, meta with the zone | Workout · {time} · {zone} | `workout.eyebrow`, `workout.time_in_zone` |
| Sets (accessible name), row | {name} sets · Set {n} · 0 reps, 1 rep, {n} reps | `workout.sets`, `workout.set_index`, `workout.reps` |
| Details panel | Notes and bodyweight · Notes · No notes · Bodyweight · Not recorded · {value} kg · {value} lb | `workout.details`, `workout.notes`, `workout.no_notes`, `workout.bodyweight`, `workout.no_bodyweight`, `workout.mass_metric`, `workout.mass_imperial` |
| Edit | Edit · Save · Cancel · Start time · Bodyweight (kg) · Bodyweight (lb) | `workout.edit`, `workout.save`, `workout.cancel`, `workout.start_time`, `workout.bodyweight_metric`, `workout.bodyweight_imperial` |
| Edit steppers | {name} set {n} reps · reps · One rep fewer · One rep more · Add set | `workout.stepper_label`, `workout.reps_unit`, `workout.decrement`, `workout.increment`, `workout.add_set` |
| Edit steppers, timed (F-027) | {name} set {n} time · Five seconds less · Five seconds more | `workout.stepper_label_time`, `workout.decrement_time`, `workout.increment_time` |
| Delete | Delete workout · Delete this workout? Its sets are deleted too. This can't be undone. | `workout.delete`, `workout.delete_confirm` |
| Summary (F-045) | Compared with last time · {value}, {delta} vs last time · New best · First session | `workout.summary`, `workout.summary_change`, `workout.new_best`, `workout.first_session` |

### History

A reverse-chronological list of workouts (`GET /api/v1/workouts`, 30 per page, "Load more" button, no infinite scroll), grouped by month with the month as a sticky subheading. Each row: the date, the exercise names, and each exercise's total. A filter row above the list has an exercise select and a date range; filters are reflected in the query string. Empty: "No workouts yet. Workouts you log appear here." with a link to Today.

Layout, top to bottom: the page header; the filter row, a `search` landmark named "Filter workouts" with "Exercise" (a native select: "All exercises", then every exercise by name, archived ones included because they have history), "From" and "To" (native date inputs; the exercise select takes a row of its own and the two dates share the next, at every width); then the `workout-list`, one section per month named by its `h2`, "December 2026", which sticks to the top of the viewport while its rows scroll. Each row's date is its local date written long ("Friday, December 11") as a link to the Workout screen, above one line per exercise in position order, "{name} · {value} reps" (`m:ss` for a timed exercise), or the name alone when the exercise has no work set. The query string uses the API's names, `exercise_id`, `from` and `to`, and leaves out an empty filter. "Load more" shows while `next_cursor` is set; the next page joins its month under the same heading, and focus moves to the first workout it brought, since the button is gone or busy. A failed next page shows the error state in its place, whose "Try again" asks for the same page. With a filter set and nothing found, "No workouts match these filters." shows instead of the empty state, without the link (I46-2). Totals read their measure from the exercise list (I46-4).

| Element | Copy | Key |
| --- | --- | --- |
| Header | History | `history.title` |
| Filters | Filter workouts · Exercise · All exercises · From · To | `history.filters`, `history.exercise`, `history.all_exercises`, `history.from`, `history.to` |
| Row | {name} · {value} reps | `history.total`, `history.total_time` |
| Paging | Load more | `history.load_more` |
| Empty, no match | No workouts yet. Workouts you log appear here. · Go to Today · No workouts match these filters. | `history.empty`, `history.go_today`, `history.no_match` |

### Exercises

The catalogue: a list sorted by name with, for each exercise, its name as a link to Exercise progress (F-043), the days since last trained, the session count, and the laterality and measure in words ("One side at a time · reps"), and "Edit" to its form (I12-7). "New exercise" is the primary header action. "Show archived", a checkbox, toggles `include_archived`, and an archived row carries the "Archived" badge. Empty: "No exercises yet." with "New exercise". `session_count` and `last_trained_local_date` are 0 and null until F-015 writes the first workouts.

| Element | Copy | Key |
| --- | --- | --- |
| Header, empty | Exercises · New exercise · No exercises yet. | `exercises.title`, `exercises.new`, `exercises.empty` |
| Filter, badge | Show archived · Archived | `exercises.show_archived`, `exercises.archived` |
| Row | {laterality} · {measure}, with Both sides together · One side at a time and reps · time | `exercises.method`, `exercises.bilateral`, `exercises.unilateral`, `exercises.reps`, `exercises.time` |
| Row history | No sessions · 1 session · {n} sessions; Not trained yet · Trained today · 1 day since last trained · {n} days since last trained | `exercises.sessions`, `exercises.never_trained`, `exercises.days_since` |
| Row action | Edit (named "Edit {name}") | `exercises.edit`, `exercises.edit_label` |

### Exercise progress

Mockup: `docs/mockups/exercise-progress.html`. Data: `GET /api/v1/analytics/exercises/{id}`, as of the device's clock like the dashboard (I32-2). Opened from an exercise's name in the Exercises list and from the insight cards.

The header shows the breadcrumb eyebrow "Exercises", the name, a meta line ("Both sides · counted in reps · {n} sessions since {first date}"; unilateral reads "Per side", timed "counted in time"; without sessions the count is left out, I43-3), then an action pill with "Show as table" ("Show as chart" in the table view) and "Edit" (named "Edit {name}"), which floats above the tab bar under 925 px (`action-bar--above-tabbar`) and sits under the header from 925 px. With no sessions there is no pill and "Edit" stays in the header. Under it, `stat-grid` with four stats: Best session (`prs.current`: value and date), Last session (value and "+{d} vs previous" in positive colour, "−{d} vs previous" in negative colour when below, "Same as previous" when equal; nothing with one session), Days since (number and last date), Typical change (`trend.slope_per_week` with sign and one decimal, unit "a week", and the reliability word; when `trend.shown` is false the stat reads "Not enough data" with the detail "Needs 6 sessions over 3 weeks", 03-analytics.md's `MinSessionsTrend` and `MinSpanDaysTrend`). Signs are `+` or the minus sign U+2212, as 03-analytics.md writes them (`formatSigned` in `format.ts`); a timed value is `m:ss` and has no unit word.

The "Session totals" panel holds the chart and the trend note. The chart is a single-series line of `series` values by local date: a 2 px accent line, 8 px dots ringed in the surface colour, hollow larger dots for PRs (`is_pr`), a shaded band with its own `<title>` ("Break of 17 days, Nov 13 to Nov 30") for each long gap (≥ 14 days) of `gaps.events`, a hairline horizontal grid, month ticks on the x axis, and only the last point labelled with its value. The grid steps by 5; a range needing more than six steps takes the first of 10, 15, 30, 60, 120, 300 or 600 that fits, so timed exercises read in quarter minutes (I43-5). A one-line legend above explains the three marks; there is no legend box. Each dot has a `<title>` ("{date}: {value} reps (new best)"), which the browser shows on hover; while fewer than 60 points, each dot is focusable and focus draws the same text as a tooltip (`chart__tooltip`), since focus has no native one (I43-6). The SVG has a `<title>` summarising the range ("{name} session totals from {first date} to {last date}: {first} to {last} reps over {n} sessions"). Phone and desktop use two SVG viewBoxes (340 by 220 and 520 by 260) in `chart__plot--narrow` and `chart__plot--wide`, switched by the shell's container query at `bp-sm` (640 px), so that axis text renders at its token size. Sessions without a value (03-analytics.md, M-01) are left out and the chart says how many under it. "Show as table", in the action pill, hides the chart, moves focus to the Sessions table and becomes "Show as chart". The trend note below reads the generated copy of 03-analytics.md, "Trend", as one sentence in which the reliability word is drawn as its badge, then the badge's explanation; a constant series reads "No change over {n} sessions." and a trend not shown yet "Trend appears after 6 sessions over 3 weeks (you have {n})." (I43-4).

"Sessions" is a `data-table` of every session with a value, newest last: Date, Sets (`work_sets`), Total reps, Change (signed, empty on the first row), Note ("First session", "New best", "After {n}-day break", joined with " · "); a row after a long gap has the sunken background. The table is labelled "Sessions" and takes focus from "Show as table". The narrow column holds "Next time" (the target labelled "Target", the reason line and the per-set targets, `NextTarget` from `entities/analytics`) and "Breaks" (the gap-effect lines of 03-analytics.md, "Gap effect": this exercise's long gaps, then the pooled aggregate or the count of long breaks so far).

Empty: an exercise with no sessions shows the header, then "No sessions yet" and a "Log it now" button in place of the stats, chart and panels. "Log it now" starts a workout with this exercise and opens the Log screen, as Today's Start does (`useStartWorkout`).

| Element | Copy | Key |
| --- | --- | --- |
| Header | Exercise progress (while loading) · Both sides · Per side · counted in reps · counted in time · {side} · {measure} · {n} sessions since {date} · Edit | `exercise_progress.title`, `exercise_progress.both_sides`, `exercise_progress.per_side`, `exercise_progress.counted_reps`, `exercise_progress.counted_time`, `exercise_progress.meta`, `exercise_progress.meta_sessions`, `exercises.edit`, `exercises.edit_label` |
| Stats | Best session · Last session · {delta} vs previous · Same as previous · Days since · Typical change · a week · reps · Established · Tentative · Not enough data · Needs 6 sessions over 3 weeks | `exercise_progress.best_session`, `exercise_progress.last_session`, `exercise_progress.vs_previous`, `exercise_progress.same_as_previous`, `exercise_progress.days_since`, `exercise_progress.typical_change`, `exercise_progress.a_week`, `exercise_progress.reps`, `exercise_progress.established`, `exercise_progress.tentative`, `exercise_progress.not_enough_data`, `exercise_progress.needs_sessions` |
| Chart panel | Session totals · Show as table · Show as chart · Session total · New best · Break of 14+ days | `exercise_progress.chart_title`, `exercise_progress.show_table`, `exercise_progress.show_chart`, `exercise_progress.legend_total`, `exercise_progress.legend_pr`, `exercise_progress.legend_gap` |
| Chart titles | the range summary above · {date}: {value} reps · {date}: {value} reps (new best) · Break of {days} days, {from} to {to} · {n} sessions without a total are left out. | `exercise_progress.chart_summary`, `exercise_progress.chart_point`, `exercise_progress.chart_point_pr`, `exercise_progress.chart_gap`, `exercise_progress.skipped` (the first three with `_time` siblings) |
| Trend note | About {trend} {unit} a week (typically {p25} to {p75}). {reliability}: based on {n} sessions. · seconds · No change over {n} sessions. · Trend appears after 6 sessions over 3 weeks (you have {n}). · Trends stay tentative until 10 sessions. · From 10 sessions on, a trend is established. | `exercise_progress.trend`, `exercise_progress.seconds`, `exercise_progress.trend_flat`, `exercise_progress.trend_insufficient`, `exercise_progress.trend_tentative_note`, `exercise_progress.trend_established_note` |
| Sessions | Sessions · Date · Sets · Total reps · Total time · Change · Note · First session · New best · After {days}-day break | `exercise_progress.sessions_title`, `exercise_progress.col_date`, `exercise_progress.col_sets`, `exercise_progress.col_total`, `exercise_progress.col_total_time`, `exercise_progress.col_change`, `exercise_progress.col_note`, `exercise_progress.note_first`, `exercise_progress.note_pr`, `exercise_progress.note_gap` |
| Narrow column | Next time · Target · Breaks | `exercise_progress.next_title`, `exercise_progress.target_label`, `exercise_progress.breaks_title` |
| Breaks | After {days} days off {exercise}s, you matched · beat · dropped below your previous total: {before} → {after}. · After long breaks your next session is typically {long}% compared with {normal}% otherwise. · No long breaks so far. · {count} long breaks so far; too few to see a pattern. | `exercise_progress.gap_matched`, `exercise_progress.gap_beat`, `exercise_progress.gap_dropped`, `exercise_progress.gap_aggregate`, `exercise_progress.gap_too_few` |
| Empty | No sessions yet · Log it now | `exercise_progress.no_sessions`, `exercise_progress.log_now` |

### Exercise form

Fields: Name (required, unique, 1–80 characters after trimming, 01-domain-model.md); "How is it done?" `segmented` Both sides together · One side at a time; "What do you count?" `segmented` Reps · Time; "Weight" `segmented` Bodyweight (added weight optional) · External weight; Default sets (stepper, 1–20, default 5); Rest between sets (stepper in 15-second steps, 0–15:00, default 2:00). The edit form adds "Archive" ("Unarchive" for an archived exercise); while the exercise has sets, "How is it done?" and "What do you count?" are disabled with the hint "Can't change once you have logged sets." (04-api.md, Exercises). A 409 on the name shows "You already have an exercise called {name}." under the field. Saving, Archive and Unarchive return to `exercises`.

| Element | Copy | Key |
| --- | --- | --- |
| Titles | New exercise · Edit exercise | `exercise_form.new_title`, `exercise_form.edit_title` |
| Name | Name · You already have an exercise called {name}. | `exercise_form.name`, `exercise_form.name_taken` |
| Choices | How is it done? · Both sides together · One side at a time; What do you count? · Reps · Time; Weight · Bodyweight (added weight optional) · External weight | `exercise_form.laterality`, `exercise_form.bilateral`, `exercise_form.unilateral`, `exercise_form.measure`, `exercise_form.reps`, `exercise_form.time`, `exercise_form.load_mode`, `exercise_form.bodyweight`, `exercise_form.external` |
| Steppers | Default sets · sets · One set fewer · One set more; Rest between sets · min · {time} minutes · 15 seconds less · 15 seconds more | `exercise_form.default_sets`, `exercise_form.sets_unit`, `exercise_form.fewer_sets`, `exercise_form.more_sets`, `exercise_form.rest`, `exercise_form.rest_unit`, `exercise_form.rest_value`, `exercise_form.less_rest`, `exercise_form.more_rest` |
| Actions | Create exercise · Save · Cancel · Archive · Unarchive | `exercise_form.create`, `exercise_form.save`, `exercise_form.cancel`, `exercise_form.archive`, `exercise_form.unarchive` |

### Settings, Security, Data

Settings has the profile (time zone, units, language select with the one shipped locale), the `appearance` block (Theme as radios System · Light · Dark, and Accent as three preview tiles Classic · Contrast · Ember, ADR-0023) and "Change password". Time zone and units, like the theme, are saved as soon as they are chosen, and "Saved." (`settings.saved`) confirms it; a refused save shows the envelope's message and puts the stored value back. A changed password shows "Password changed. Your other devices have been logged out." (`settings.password_changed`). Titles: "Settings", "Profile", "Change password" (`settings.title`, `settings.profile_title`, `settings.change_password`, also the button). Theme and accent changes apply immediately by setting `data-theme` and `data-accent` on `<html>` and are saved with `PATCH /api/v1/profile` (`theme`, `accent`); `system` follows `prefers-color-scheme`. Security lists sessions ("This device" first, then user agent, last seen; "Log out" each) and API tokens (name, scopes, prefix `wtr_xxxx…`, last used; "Revoke"); creating a token shows the plaintext once in a read-only field with "Copy" and the warning "Copy it now. You won't see it again." Revoking needs no confirmation; a revoked or expired token stays listed with its status and no "Revoke". "Log out" on this device ends it through `POST /api/v1/auth/logout` and opens `login` (R5-8). The form has a name and scopes (`checkbox-group`) and no expiry; `wtrain token create --expires` sets one. Settings links to Security and to Data from its header, one link above the other; the navigation marks Settings on all three (I11-9). Data has "Download all sets (CSV)", "Download everything (JSON)" and, in its own "Backup" panel, "Download a backup (SQLite)", with one-line explanations of each, each a link styled as a button (`AppButton` with `href`) to its endpoint with `download`, the explanation as its description (F-026 the two exports, F-050 the backup).

| Element | Copy | Key |
| --- | --- | --- |
| Settings profile | Theme · System · Light · Dark · Accent · Classic · Contrast · Ember · Language · English (US) | `theme.legend`, `theme.system`, `theme.light`, `theme.dark`, `theme.accent_legend` (new), `theme.accent_classic` (new), `theme.accent_contrast` (new), `theme.accent_ember` (new), `settings.language`, `settings.language_en_us` |
| Title, panels | Security · Sessions · API tokens | `security.title`, `security.sessions_title`, `security.tokens_title` |
| Settings links | Sessions and API tokens · Download your data | `settings.security_link`, `settings.data_link` |
| Data | Data · Exports · Download all sets (CSV) · One line per set with its date, exercise, reps, time and load, for any spreadsheet. · Download everything (JSON) · Your profile, exercises, workouts and sets as stored, for scripts and other apps. | `data.title`, `data.exports_title`, `data.sets_csv`, `data.sets_csv_hint`, `data.full_json`, `data.full_json_hint` |
| Data backup | Backup · Download a backup (SQLite) · The whole database, to put back with wtrain restore. It holds your password hash, so keep it safe. | `data.backup_title`, `data.backup`, `data.backup_hint` |
| Session row | This device · Unknown browser (empty user agent) · Last seen {date}, {time} · Log out | `security.this_device`, `security.unknown_browser`, `security.last_seen`, `security.log_out` |
| Token row | wtr_{prefix}… · Scopes: {scopes} · Last used {date}, {time} · Never used · Revoke · Revoked · Expired | `security.token_prefix`, `security.scopes_list`, `security.last_used`, `security.never_used`, `security.revoke`, `security.revoked`, `security.expired` |
| Empty lists | No sessions. · No API tokens yet. | `security.no_sessions`, `security.no_tokens` |
| Form | Name · Scopes · Create token | `security.token_name`, `security.token_scopes`, `security.create_token` |
| Scope options | Read: view your training data · Write: log and change training data · Admin: profile, tokens and backups | `security.scope_read`, `security.scope_write`, `security.scope_admin` |
| Created token | New token · Copy · Copied · Copy it now. You won't see it again. | `security.new_token`, `security.copy`, `security.copied`, `security.copy_warning` |

### Not found

Title "Page not found", text "There's nothing at this address.", link "Go to Today" (`not_found.title`, `not_found.text`, `not_found.go_today`). It is a signed-in route with the navigation, so the guard sends a signed-out visitor to `login` first.

## Design tokens

`frontend/src/shared/ui/tokens.css` is the only file that may contain raw colour values (ADR-0020). It is generated from the WTrain v2 design system's `tokens.json`; the tables below mirror it, and `make spec-check` fails if a value here differs from the file. The design system also exports every token in W3C Design Tokens format (`docs/design/wtrain-v2.tokens.json`), with all six theme and preset combinations as modes.

### Colour

Each colour token is a raw variable `--wt-<name>`, defined for the light theme on `:root` and `[data-theme="light"]` and for the dark theme on `[data-theme="dark"]`, and exposed to Tailwind as `--color-<name>` in `@theme inline` (so `bg-surface`, `text-muted` and `ring-accent` work with `@apply`). The values below are the Classic preset, which is the default. Every text token reaches 4.5:1 against every surface it is drawn on, and `wt-control`, `wt-focus` and icons reach 3:1, in both themes and all three presets: 288 drawn pairs, checked by the contrast test (F-005). The tightest pair is `wt-negative` on `wt-bg` in light, at 4.50:1. `wt-line` is decorative only and is never the sole boundary of a control.

| Token | Light | Dark | Use |
| --- | --- | --- | --- |
| `--wt-bg` | `#f2f2f2` | `#161617` | Page canvas behind every island; cards are separated by it, never by shadows |
| `--wt-surface` | `#ffffff` | `#232324` | Islands: cards, panels, rail widgets, nav item hover and active pill, secondary buttons |
| `--wt-sunken` | `#f2f2f2` | `#333333` | Chip, minimal button and segmented-track fill on `wt-surface`; gap rows |
| `--wt-sunken-hover` | `#e5e5e5` | `#2c2c2d` | Hover on chips, minimal buttons and list rows |
| `--wt-sunken-pressed` | `#dbdbdb` | `#2c2c2d` | Pressed chips, minimal buttons and rows |
| `--wt-field` | `#f5f5f5` | `#2c2c2d` | Text input and select fill, always with a `wt-control` border |
| `--wt-field-focus` | `#ffffff` | `#1c1c1c` | Text input and select fill while focused |
| `--wt-popover` | `#ffffff` | `#1f1f1f` | Popovers, dropdowns, toasts and the chart tooltip |
| `--wt-raised` | `#ffffff` | `#2c2c2d` | Secondary button fill (raised by `shadow-raised`) |
| `--wt-header` | `#d9f0ff` | `#26282b` | The tinted app header behind the wordmark; set per accent preset |
| `--wt-tabbar-icon` | `#000000` | `#ffffff` | Inactive icons on the glass tab bar |
| `--wt-ink` | `#000000` | `#c9cccf` | Primary text and numbers on `wt-bg`, `wt-surface`, `wt-sunken`, `wt-header` and every wash (≥7:1 everywhere) |
| `--wt-muted` | `#595959` | `#969c9d` | Secondary text: meta lines, labels, inactive tabs, axis text. ≥4.5:1 on `wt-bg`, `wt-surface`, `wt-sunken`, `wt-header` |
| `--wt-line` | `#e5e5e5` | `#353436` | Hairlines between rows, chart grid, skeleton bars. Decorative only |
| `--wt-control` | `#808080` | `#808080` | 1 px border of inputs, selects, checkboxes and the stepper: ≥3:1 on `wt-surface` and `wt-field` in both modes. dtf draws no field border (1.09:1); this is a recorded deviation |
| `--wt-accent` | `#0b5dd7` | `#418af4` | Links, primary buttons, active nav icon, selected borders, data series. Text on `wt-surface` and `wt-bg` only |
| `--wt-accent-strong` | `#2664bf` | `#598fde` | Primary button and link hover |
| `--wt-accent-pressed` | `#2a6dd1` | `#4d8ce9` | Primary button pressed. Classic dark deviates from dtf's #3367B5, which fails with the dark label |
| `--wt-accent-ink` | `#ffffff` | `#161617` | Label on `wt-accent`, `wt-accent-strong` and `wt-accent-pressed` fills (≥5:1). Near-black in dark presets because white on dtf's dark blue is 3.41:1 |
| `--wt-accent-wash` | `#e5f0ff` | `#39393a` | Selected chip and segment, current set, "next" chip ground |
| `--wt-accent-wash-ink` | `#0b5dd7` | `#c9cccf` | Text on `wt-accent-wash` (≥4.5:1) |
| `--wt-focus` | `var(--wt-accent)` | `var(--wt-accent)` | Focus ring: 2 px solid, 2 px offset, on every control. Equals `wt-accent` in every preset; ≥3:1 on page, surface and header |
| `--wt-focus-halo` | `#e6effd` | `rgba(255, 255, 255, .06)` | The soft 3 px halo around a focused field and a hovered radio. Ember light uses its own wash, derived |
| `--wt-positive` | `#237f2c` | `#38b044` | Saved, positive change, established. Always with an icon or word. Darkened from dtf's #30B03D (2.84:1) |
| `--wt-positive-wash` | `#e5f7e7` | `#263629` | Ground of positive chips and messages; text on it is `wt-ink` |
| `--wt-caution` | `#986400` | `#ffa800` | Waiting to sync, tentative, offline. Darkened from dtf's #FFA800 in light (1.93:1) |
| `--wt-caution-wash` | `#fff8e0` | `#303031` | Ground of the offline, syncing and signed-out banners; text and links on it are `wt-ink`. Dark is rgba(255, 255, 255, .06) over `wt-surface` |
| `--wt-negative` | `#dd101e` | `#e26f77` | Errors, invalid fields, negative change, failed sets. Darkened (light) and lightened (dark) from dtf to reach 4.5:1 |
| `--wt-negative-strong` | `#b20d18` | `#eb8d93` | Danger button hover and pressed fill, as the accent steps to `wt-accent-strong` (7.1:1 light, 7.6:1 dark with `wt-negative-ink`) |
| `--wt-negative-wash` | `#ffe7e9` | `#463536` | Ground of error messages and the failed banner; text on it is `wt-ink` |
| `--wt-negative-ink` | `#ffffff` | `#161617` | Label on a `wt-negative` fill (the danger button) |
| `--wt-overlay` | `rgba(0, 0, 0, .5)` | `rgba(0, 0, 0, .5)` | Dialog underlay, with `blur-overlay` |
| `--wt-glass` | `rgba(255, 255, 255, .5)` | `rgba(59, 59, 59, .26)` | Floating tab bar and action pill, with `blur-glass` |
| `--wt-glass-border` | `rgba(218, 218, 218, .31)` | `rgba(255, 255, 255, .01)` | Hairline around glass bars |

### Accent presets

`<html>` also carries `data-accent="classic|contrast|ember"`, stored in the profile beside the theme (`accent`, default `classic`) and kept in `localStorage['wtrain.accent']` so the inline script in `index.html` sets it before first paint. A preset changes only the accent-dependent tokens. Contrast keeps Classic's blue with a neutral header; Ember brings back WTrain's orange, with a header tint and focus halo derived at the same lightness as Classic's. In the dark theme the label on an accent fill is near-black (`wt-accent-ink`), because white on the dark blue is 3.4:1.

| Token | Preset | Light | Dark |
| --- | --- | --- | --- |
| `--wt-header` | Contrast | `#f5f5f5` | `#121212` |
| `--wt-header` | Ember | `#ffe4d9` | `#2b2726` |
| `--wt-accent` | Ember | `#c2410c` | `#f06a2e` |
| `--wt-accent-strong` | Ember | `#9a3412` | `#ff9a68` |
| `--wt-accent-pressed` | Ember | `#ae3a0f` | `#f8824b` |
| `--wt-accent-ink` | Ember | `#ffffff` | `#1a0b03` |
| `--wt-accent-wash` | Ember | `#fbe9e1` | `#3a1d10` |
| `--wt-accent-wash-ink` | Ember | `#9a3412` | `#c9cccf` |
| `--wt-focus-halo` | Ember | `#fbe9e1` | `rgba(255, 255, 255, .06)` |

### Elevation

| Token | Light | Dark | Use |
| --- | --- | --- | --- |
| `--wt-shadow-raised` | `0 0 2px rgba(0, 0, 0, .04), 0 1px 2px rgba(0, 0, 0, .1), inset 0 -1px 0 rgba(0, 0, 0, .06)` | `inset 0 0 0 1px rgba(255, 255, 255, .02), 0 1px 3px rgba(0, 0, 0, .14)` | Secondary buttons and the selected segment |
| `--wt-shadow-raised-hover` | `0 2px 4px rgba(0, 0, 0, .09), inset 0 -1px 0 rgba(0, 0, 0, .06)` | `inset 0 0 0 1px rgba(255, 255, 255, .05), 0 1px 4px rgba(0, 0, 0, .22)` | Secondary button hover |
| `--wt-shadow-raised-pressed` | `0 0 2px rgba(0, 0, 0, .05), inset 0 -1px 0 rgba(0, 0, 0, .06)` | `inset 0 0 0 1px rgba(255, 255, 255, .1), 0 1px 4px rgba(0, 0, 0, .29)` | Secondary button pressed |
| `--wt-shadow-floating` | `0 4px 20px rgba(0, 0, 0, .08), 0 0 1px rgba(0, 0, 0, .16)` | `0 4px 20px rgba(103, 103, 103, .32), 0 0 0 1px #363636` | Popovers, toasts, glass bars. Never on cards |

Islands have no shadow. `shadow-raised` lifts secondary buttons and the selected segment by a pixel or two; `shadow-floating` is for the floating bars, popovers, toasts and dialogs only.

### Type

`--font-body` is Roboto, `--font-numeric` is Atkinson Hyperlegible Next, `--font-wordmark` is Barlow Condensed. Each style is one Tailwind `--text-*` token carrying size, line height and weight (`@apply text-label`), and no style uses letter-spacing. Numeric styles add `tabular-nums` wherever numbers line up. Text sizes do not change between breakpoints.

| Style | Family | Size / line | Weight | Use |
| --- | --- | --- | --- | --- |
| `dialog-title` | body | 22px / 30px | 500 | Dialog and login card titles. typography.dialog-title |
| `title` | body | 20px / 26px | 500 | Page titles (h1), card and article titles. typography.title; dtf's article title is no larger than its card title |
| `heading` | body | 18px / 24px | 500 | Section headings inside a page (h2) and island headings. typography.heading |
| `body` | body | 17px / 26px | 400 | Body copy, nav labels, headline items. typography.body |
| `body-strong` | body | 17px / 26px | 500 | Emphasis in body copy, show-more links. typography.body-strong |
| `label` | body | 15px / 22px | 500 | Names, field labels, legends, widget titles. typography.label |
| `body-small` | body | 15px / 22px | 400 | Secondary body, tabs, table cells, hints. typography.body-small |
| `caption` | body | 16px / 24px | 400 | Radio captions in Settings. typography from components/settings-radio.md |
| `meta` | body | 13px / 18px | 400 | Time, dates, counts, axis labels. typography.meta |
| `meta-strong` | body | 13px / 18px | 500 | Chips, compact names. typography.meta-strong |
| `button-l` | body | 17px / 17px | 500 | Labels of l and xl buttons. typography.button-l |
| `button-m` | body | 15px / 15px | 500 | Labels of m buttons and chips. typography.button-m |
| `button-s` | body | 13px / 13px | 500 | Labels of s buttons. typography.button-s |
| `num-hero` | numeric | 56px / 60px | 700 | The one hero number per screen: Today's target, the stepper value. Off dtf's scale (its largest text is 22 px) by design: deviation recorded |
| `num-stat` | numeric | 28px / 32px | 700 | Stat values and the rest timer. Off-scale, on the 4 px grid |
| `num-body` | numeric | 17px / 26px | 700 | Numbers inside body text and set values |
| `num-small` | numeric | 15px / 22px | 400 | Table cells and target-set pills |
| `num-meta` | numeric | 13px / 18px | 400 | Axis values and counts |
| `wordmark` | wordmark | 28px / 28px | 600 | The WTrain wordmark in the header and on the login card only |

### Space, shape, size and motion

Spacing is a set of named steps on a 4 px grid with 2, 6 and 10 px half-steps; there is no `--spacing` multiplier, so `p-8` is 8 px and `p-3` does not exist. Radii, sizes, layout widths, breakpoints, durations, easings, opacities, blurs, line widths and layers are tokens too. Tokens without a Tailwind namespace (size, layout, duration, opacity, blur, line width, layer) are used as `var(--…)` in the few declarations Tailwind has no utility for (ADR-0020, as amended by ADR-0023).

| Group | Tokens | Use |
| --- | --- | --- |
| Space | `--space-2` 2px | Hairline offsets |
| Space | `--space-4` 4px | Gap between list items and nav items |
| Space | `--space-6` 6px | Half-step: chip icon gap |
| Space | `--space-8` 8px | Gap between islands and between chips |
| Space | `--space-10` 10px | Half-step: nav item inner padding, dot gaps |
| Space | `--space-12` 12px | Under titles; icon to label |
| Space | `--space-16` 16px | Phone side padding, rail widget padding and gap |
| Space | `--space-20` 20px | Island padding |
| Space | `--space-24` 24px | Large gaps; 1024 px column gutter |
| Space | `--space-35` 35px | Extra right padding of article text blocks |
| Radius | `--radius-xs` 2px | Chart bars |
| Radius | `--radius-sm` 4px | Checkbox control |
| Radius | `--radius-media` 10px | Media and the chart frame |
| Radius | `--radius-md` 12px | Theme tile previews, rail skeleton bars |
| Radius | `--radius-island` 24px | Islands: cards, panels, widgets, popovers, dialogs. Renders 28.656px with corner-shape superellipse |
| Radius | `--radius-pill` 9999px | Every button, chip, field and bar: radius equals the control height |
| Size | `--size-control-s` 28px | Small buttons and chips (visual); hit area extended to 44px |
| Size | `--size-control-m` 34px | Medium buttons and chips |
| Size | `--size-control-l` 42px | Default buttons; hit area extended to 44px |
| Size | `--size-control-xl` 48px | Workout controls: Log-screen pills, RIR track segments, stepper buttons, set rows. Decision 3 |
| Size | `--size-target-min` 44px | Minimum hit area outside a workout (WTrain requirement) |
| Size | `--size-target-workout` 48px | Minimum hit area during a workout (WTrain requirement) |
| Size | `--size-nav-item` 48px | Left nav items |
| Size | `--size-tabbar` 50px | Phone glass tab bar, icon only (decision 4) |
| Size | `--size-navbar` 56px | Tab strip and the sticky month header |
| Size | `--size-header` 60px | App header |
| Size | `--size-icon-sm` 16px | Icons in s buttons and compact counters |
| Size | `--size-icon-md` 20px | Icons in rows, chips and counters |
| Size | `--size-icon-lg` 24px | Nav and header icons |
| Size | `--size-icon-tabbar` 28px | Tab bar icons; also the width of the active tab underline |
| Size | `--size-chip-reaction` 30px | Target-set and workout-set pills |
| Size | `--size-banner` 42px | Minimum height of the connection banner |
| Size | `--size-row` 52px | Headline-list, checklist, summary and picker rows |
| Size | `--size-dialog-header` 72px | Dialog header row |
| Size | `--size-close` 32px | Dialog close button (hit area 48) |
| Size | `--size-avatar` 40px | Author slot of a workout card |
| Size | `--size-avatar-sm` 36px | Days-since slot in picker rows |
| Size | `--size-radio` 18px | Radio control |
| Size | `--size-checkbox` 20px | Checkbox control. Derived: dtf has no checkbox; the settings radio is 18 |
| Size | `--size-tile-preview` 116px | Theme tile preview height |
| Size | `--size-nav-list` 202px | Desktop nav item width |
| Size | `--size-skeleton-block` 96px | Skeleton block placeholder. WTrain |
| Size | `--size-textarea-min` 120px | Minimum height of a multiline input. WTrain |
| Size | `--size-popover-max` 320px | Maximum height of a dropdown list before it scrolls. WTrain |
| Layout | `--layout-frame` 1280px | Page frame: 220 + 50 + 640 + 50 + 320 |
| Layout | `--layout-nav` 220px | Left nav column |
| Layout | `--layout-main` 640px | The reading column; never grows |
| Layout | `--layout-rail` 320px | Right rail column; widgets are 300px |
| Layout | `--layout-gutter` 50px | Column gutters from 1240px |
| Layout | `--layout-gutter-compact` 24px | Nav-to-main gutter at 925–1239px |
| Layout | `--layout-modal` 520px | Dialog and login card width |
| Layout | `--layout-field-max` 390px | Settings field max width |
| Layout | `--layout-widget` 300px | Rail widget width |
| Layout | `--layout-form` 300px | Login and setup form column |
| Layout | `--layout-overlay-top` 60px | Top inset of the dialog layer and the login page |
| Breakpoint | `--bp-sm` 640px | Islands get radius and side margins; dialogs scale in instead of sliding up. Replaces nothing (new) |
| Breakpoint | `--bp-md` 925px | Left nav appears, tab bar hides, action bar joins the flow. Replaces breakpoint-md 48rem |
| Breakpoint | `--bp-lg` 1240px | Right rail appears. Replaces breakpoint-lg 64rem |
| Duration | `--duration-instant` 0ms | Hover and pressed colour, opacity and shadow changes |
| Duration | `--duration-fast` 100ms | Field focus, radio, image fade |
| Duration | `--duration-base` 150ms | Dialog window, popover close, reveal, tab colour |
| Duration | `--duration-popover` 180ms | Popover and dropdown open, nav group collapse, scroll-to-top fade |
| Duration | `--duration-overlay` 200ms | Underlay fade |
| Duration | `--duration-playful` 300ms | Tab bar bounce on press |
| Duration | `--duration-pulse` 1000ms | Skeleton pulse, one direction; one turn of the syncing icon |
| Duration | `--duration-spin` 500ms | One turn of a button spinner, linear |
| Easing | `--easing-standard` cubic-bezier(0.25, 0.1, 0.25, 1) | Dialogs, underlay, reveals (CSS ease) |
| Easing | `--easing-emphasized-out` cubic-bezier(0.22, 1, 0.36, 1) | Popovers, dropdowns, nav collapse |
| Easing | `--easing-overshoot` cubic-bezier(0.34, 1.56, 0.64, 1) | Tab bar icon pop |
| Easing | `--easing-linear` linear | Colour and opacity fades, skeleton pulse |
| Opacity | `--opacity-hover` 0.72 | Hover on links, text buttons and icon buttons |
| Opacity | `--opacity-disabled` 0.5 | Disabled controls |
| Opacity | `--opacity-pulse-low` 0.5 | Low end of the skeleton pulse |
| Blur | `--blur-overlay` blur(15px) | Dialog underlay |
| Blur | `--blur-glass` blur(17px) | Tab bar and action pill |
| Blur | `--blur-control` blur(20px) | Translucent close button |
| Line width | `--border-1` 1px | Hairlines, field and control borders |
| Line width | `--border-2` 2px | Focus outline, selected rings, chart strokes. WTrain focus rule |
| Line width | `--border-3` 3px | Active tab underline and the field focus halo |
| Layer | `--z-feed` 1 | Feed |
| Layer | `--z-tabbar` 2 | Tab bar and floating action pill |
| Layer | `--z-scroll-top` 8 | Scroll-to-top strip |
| Layer | `--z-header` 10 | Header |
| Layer | `--z-overlay` 11 | Dialog overlay |
| Layer | `--z-alerts` 12 | Toasts |

Every namespace is reset with `initial` before the tokens are declared, so a utility that is not a token (`bg-red-500`, `shadow-xl`, `font-mono`, `p-3`, `rounded-3xl`) fails the build with "Cannot apply unknown utility class".

## Components and BEM blocks

A Vue component holds its own markup, logic and styles (ADR-0020). Its root element's class is its BEM block. Its template uses only that block's classes, elements and modifiers. Its rules live in its own `<style scoped>` block, which begins with `@reference "@/shared/ui/tailwind.css";` and composes token utilities with `@apply`. It uses other blocks only through their components, and places a child component only by putting one of its own element classes, limited to placement, on the child's tag. Modifiers are toggled with object syntax in `:class`, never by concatenating strings, so `check-styles.mjs` can see every class.

Two kinds of rule are new in v2 (ADR-0023). Responsive rules are container queries on the shell, `@container shell (width < 640px)`, `(width < 925px)` and `(width < 1240px)`, so a component adapts to the width it is given, not the window; the shell declares `container: shell / inline-size`. And every animation or transition has a `@media (prefers-reduced-motion: reduce)` rule in the same style block that removes it.

The design system "WTrain v2" draws every block below in every state (default, hover, pressed, focus-visible, selected, disabled, busy, loading, empty and error where they apply) in all six theme and preset combinations; it is the visual reference for each component's style block. "Changes" names what v2 adds, renames or removes against the old table.

| Block | Elements and modifiers | Component | Slice | Feature | Used on | Changes |
| --- | --- | --- | --- | --- | --- | --- |
| `app-shell` | `__skip`, `__header`, `__header-inner`, `__wordmark`, `__columns`, `__nav`, `__main`, `__main--focused`, `__column--narrow` | `AppShell.vue` | `widgets/app-shell` | F-011 | Every signed-in route | New `__header`, `__header-inner`, `__nav`; `__wordmark` moved from `nav-bar__brand`; `__column--wide` removed (the reading column is `__main`). Declares the `shell` container. |
| `nav-bar` | `__list`, `__item`, `__item--active`, `__icon`, `__label` | `NavBar.vue` | `widgets/app-shell` | F-011 | Bottom bar under `lg`, side bar from `lg` | New `__list`, `__label`; `__brand` moved to `app-shell__wordmark`. Under 925 px a floating glass tab bar, icon only, active item an accent icon with a 3 × 28 px underline. |
| `page-header` | `__eyebrow`, `__title`, `__meta`, `__actions`, `--compact` | `PageHeader.vue` | `shared/ui` | F-005 | Every screen | Restyled only. |
| `panel` | `__header`, `__title`, `__meta`, `__link`, `__body`, `__footer`, `--hero`, `--flush`, `--rail` | `AppPanel.vue` | `shared/ui` | F-005 | Every grouped section | New `--rail` (a 300 px rail widget). Panels are islands: 24 px radius, no border, no shadow. |
| `button` | `--primary`, `--secondary`, `--ghost`, `--minimal`, `--danger`, `--large`, `--small`, `--icon`, `--block`, `--busy` | `AppButton.vue` | `shared/ui` | F-005 | Everywhere | New `--minimal`, `--danger`, `--small`, `--icon`. Every button is a pill; `--large` is 48 px. |
| `badge` | `--neutral`, `--pr`, `--tentative`, `--established`, `--next` | `AppBadge.vue` | `shared/ui` | F-005 | "next", "New best", trend reliability | New `--next`. |
| `stat` | `__label`, `__value`, `__unit`, `__delta`, `__delta--positive`, `__delta--negative`, `--hero` | `StatValue.vue` | `shared/ui` | F-005 | Hero target, exercise stats | Values in `--font-numeric`; `--hero` is `num-hero`. Deltas carry a trend arrow. |
| `stat-grid` | none | `StatGrid.vue` | `shared/ui` | F-005 | Exercise progress header | Two-up in the reading column at every width (no four-up). |
| `target-sets` | `__label`, `__list`, `__set`, `__index`, `__reps` | `TargetSets.vue` | `entities/analytics` | F-042 | Hero, Next time | New `__label`, `__list`. |
| `since-list` | `__item`, `__name`, `__last`, `__days`, `__days-unit` | `SinceList.vue` | `pages/today` | F-042 | Today | Restyled only. |
| `insight-list` | `__item`, `__item--pr`, `__item--trend-down`, `__icon`, `__text`, `__headline`, `__detail` | `InsightList.vue` | `entities/analytics` | F-042 | Today, Breaks | The headline's hit area covers the whole row. |
| `week-bars` | `__svg`, `__grid`, `__axis`, `__bar`, `__bar--incomplete`, `__value`, `__note` | `WeekBars.vue` | `pages/today` | F-042 | Today | Restyled only. |
| `chart` | `__legend`, `__key`, `__swatch`, `__swatch--pr`, `__swatch--gap`, `__plot`, `__plot--narrow`, `__plot--wide`, `__svg`, `__grid`, `__axis`, `__gap`, `__line`, `__dot`, `__dot--pr`, `__label`, `__tooltip`, `__tooltip--start`, `__tooltip--end`, `__note` | `ProgressChart.vue` | `pages/exercise-progress` | F-043 | Exercise progress | Both plots stay in the markup; the shell's container query shows `__plot--narrow` under 640 px. |
| `trend-note` | `__text`, `__meta` | `TrendNote.vue` | `pages/exercise-progress` | F-043 | Exercise progress | Restyled only. |
| `data-table` | `__head`, `__head--numeric`, `__row`, `__row--gap`, `__cell`, `__cell--numeric`, `__cell--date` | `DataTable.vue` | `shared/ui` | F-005 | Sessions, chart table views | Each body row's first cell is a `<th scope="row">`; borders on cells, one side each, `border-collapse: separate`. |
| `set-list` | `__item`, `__item--current`, `__item--pending`, `__item--upcoming`, `__item--failed` (F-031, status in `negative`), `__row` (a button for a logged set), `__index`, `__value`, `__unit`, `__detail`, `__status`, `__icon`, `__action` (F-031, the Retry `AppButton`) | `SetList.vue` | `pages/log` | F-017 | Log session | Rows are 52 px pills; the current row is the accent wash with a 2 px ring. |
| `stepper` | `__label`, `__target`, `__control`, `__button`, `__value`, `__unit`, `--compact` | `NumberStepper.vue` | `shared/ui` | F-005 | Log session, workout edit, exercise form | Buttons are 48 px tall and fill the width beside the value; value in `num-hero`. |
| `segmented` | `__legend`, `__options`, `__option`, `__option--selected`, `__check`, `__hint`, `--track` | `SegmentedControl.vue` | `shared/ui` | F-005 | RIR, side, the Log screen's exercise, units, theme, exercise form | New `__check`, `__hint`, `--track` (the joined RIR track of six 48 px segments). |
| `rest-timer` | `__text`, `__label`, `__time`, `__actions`, `__button`, `--done` | `RestTimer.vue` | `pages/log` | F-018 | Log session | New `__text`. A floating popover pill; the inverse light surface is removed. |
| `action-bar` | `__secondary`, `--above-tabbar` | `ActionBar.vue` | `shared/ui` | F-005 | Log session | New `--above-tabbar` (Exercise progress). Under 925 px a floating glass pill. |
| `connection-banner` | `__icon`, `__text`, `__link`, `--offline`, `--syncing`, `--signed-out`, `--failed` | `ConnectionBanner.vue` | `widgets/app-shell` | F-031 | Every signed-in route | New `__text`. Links are ink, underlined, with a 48 px hit area. |
| `visually-hidden` | none | `VisuallyHidden.vue` | `shared/ui` | F-005 | Text for screen readers only | Unchanged. |
| `form-field` | `__label`, `__hint`, `__error`, `--invalid` | `FormField.vue` | `shared/ui` | F-008 |  | Restyled only. |
| `text-input` | `--invalid`, `--multiline` | `TextInput.vue` | `shared/ui` | F-008 |  | Pill fields with the dtf focus ring. |
| `select-input` | `__input`, `__chevron`, `__content`, `__empty`, `__option` | `SelectInput.vue`, `TimeZoneSelect.vue` | `shared/ui`; `TimeZoneSelect` in `features/edit-profile` | F-009 `TimeZoneSelect`, F-011 `SelectInput` (language) |  | New `__chevron`. |
| `form-message` | `--error`, `--success` | `FormMessage.vue` | `shared/ui` | F-008 |  | Status wash with ink text and an icon. |
| `login` | `__panel`, `__brand`, `__title`, `__meta`, `__form`, `__password` | `LoginPage.vue` | `pages/login` | F-008 |  | New `__meta` ("Step 1 of 2"); Setup reuses the card; the card is 390 px. |
| `skeleton` | `--line`, `--block`, `--circle` | `AppSkeleton.vue` | `shared/ui` | F-011 |  | New `--circle`. Pulse removed under reduced motion. |
| `error-state` | `__message` | `ErrorState.vue` | `shared/ui` | F-011 |  | The message carries an icon. |
| `empty-state` | `__message`, `__actions` | `EmptyState.vue` | `shared/ui` | F-012 |  | Restyled only. |
| `dialog` | `__layer`, `__overlay`, `__content`, `__header`, `__title`, `__close`, `__body`, `__actions` | `AppDialog.vue` | `shared/ui` | F-015, its first user (I12-1) |  | New `__layer`, `__header`, `__close` (48 px hit area). A bottom sheet under 640 px. |
| `workout-sets` | `__name`, `__list`, `__item`, `__index`, `__value`, `__add`, `--editing` | `WorkoutSets.vue` | `pages/workout` | F-019 |  | New `__name`, `--editing`. |
| `session-summary` | `__item`, `__text`, `__name`, `__change`, `__badge` | `SessionSummary.vue` | `pages/workout` | F-045 |  | New `__text`. |
| `toast` | `--error` | `AppToast.vue` | `shared/ui` | the first feature that shows one (I11-1) |  | A floating popover pill. |
| `checklist` | `__item`, `__item--done`, `__task`, `__status` | `FirstRunChecklist.vue` | `pages/today` | F-042 |  | `__status--done` renamed `__item--done`, since it now styles the task as well as the status chip. |
| `exercise-picker` | `__item`, `__days`, `__text`, `__name`, `__meta` | `ExercisePicker.vue` | `features/pick-exercise` | F-015 |  | New `__days`, `__text`, `__name`, `__meta`. |
| `workout-list` | `__month`, `__heading`, `__items`, `__item`, `__author`, `__day`, `__when`, `__link`, `__time`, `__exercises`, `__exercise`, `__footer` | `WorkoutList.vue` | `pages/history` | F-046 |  | New `__author`, `__day`, `__when`, `__time`, `__footer`. Each workout is an island; the date link's hit area covers it. |
| `checkbox-group` | `__legend`, `__options`, `__option`, `__input`, `__error`, `--invalid` | `CheckboxGroup.vue` | `shared/ui` | F-010 |  | Restyled only. |
| `token-list` | `__item`, `__text`, `__title`, `__name`, `__detail`, `__secret`, `__action`, `__empty` | `TokenList.vue` | `pages/security` | F-010 |  | New `__secret` (the new token, with Copy). Also lists exercises on Exercises. |
| `appearance` | `__section`, `__legend`, `__radios`, `__radio`, `__input`, `__control`, `__tiles`, `__tile`, `__tile--selected`, `__frame`, `__preview`, `__header`, `__island`, `__line`, `__bar`, `__label` | `AppearancePicker.vue` | `features/edit-profile` | F-011 (restyle) | Settings | New block. Theme radios and the accent preset tiles in Settings; replaces the theme `segmented`. |

Every component has a Storybook story per state (default, loading, empty, error, and each modifier), run as browser tests with the a11y addon, in light and dark and with each accent preset (07-testing-strategy.md).

## Responsive rules

The page is a centred 1280 px frame of three columns: a 220 px navigation (`layout-nav`), a 640 px reading column (`layout-main`, never wider) and a 320 px rail (`layout-rail`, 300 px widgets), with 50 px gutters. There are three breakpoints, applied as container queries on the shell. From `bp-lg` (1240 px) the rail stands beside the reading column; below it the rail's islands join the feed after the main content. From `bp-md` (925 px) the navigation is a list in the left column; below it the navigation is a floating glass tab bar, 16 px from the sides and 8 px from the bottom, icons only with an accent underline under the active one, and the Log screen's action bar floats in its place. Exercise progress keeps the tab bar and floats its action pill above it (`action-bar--above-tabbar`). From `bp-sm` (640 px) islands have a 24 px radius and side margins and dialogs scale in; below it islands run edge to edge and dialogs slide up from the bottom as sheets. The 60 px header is sticky at every width.

The focused layout (Log session, Setup, Login) has no navigation; Log session uses the 640 px reading column at every width, Login and Setup a 390 px card. A route opts in with `meta: { focused: true }`. Under 925 px the shell reserves room at the bottom for whatever floats there, so the last row is never covered. Content never scrolls horizontally at 320 px; tables wider than their island scroll inside it with the first column sticky. Text sizes do not change between breakpoints.

## Themes

Light is the default. `data-theme="light"` or `"dark"` on `<html>` selects the raw variables, and `data-accent` the preset; `theme = system` sets the attribute from `matchMedia('(prefers-color-scheme: dark)')` and follows its changes. An inline script in `index.html` sets both attributes from `localStorage['wtrain.theme']` and `localStorage['wtrain.accent']` before first paint, so there is no flash; the composables `useTheme` and `useAccent` keep `localStorage`, the attributes and the profile in step. Settings shows both in the `appearance` block: Theme as three radios (System, Light, Dark) and Accent as three preview tiles (Classic, Contrast, Ember), each tile drawn in its own preset. The dark theme is its own palette, not an inversion: surfaces step lighter as they rise (`wt-bg` #161617, `wt-surface` #232324, `wt-popover` #1f1f1f), and text is a soft `wt-ink` #c9cccf rather than white. The rest timer is a floating popover surface in both themes; the old inverse light timer is gone. Charts read their colours from CSS variables, so a change of theme or preset needs no re-render. Theme and preset changes swap instantly, with no transition.

## Accessibility

The target is WCAG 2.2 level AA, checked by axe in Storybook tests and in every e2e journey (`@axe-core/playwright`, zero violations allowed), in both themes and every preset, and by the manual checks below before a release.

Structure. Each view has one `h1` (the page title); panel titles are `h2`. Landmarks: `header` (the app header with the wordmark), `nav` (labelled "Main"), `main` (with `id="main"` and a "Skip to content" link as the first focusable element) and, on History, a `search` landmark. Route changes move focus to the `h1` and announce the new title through a polite live region in `AppShell.vue` (`useAnnouncer` from `shared/lib`), and name the document "{page} · WTrain" (`app.document_title`). The tab bar is icon only, so each item keeps its label as its accessible name (`nav.today`, `nav.history`, `nav.exercises`, `nav.settings`) and the current one has `aria-current="page"`.

Keyboard. Everything is reachable and operable with the keyboard in a logical order. The stepper value is a `role="spinbutton"` with `aria-valuenow`, `aria-valuemin`, `aria-valuemax` and `aria-valuetext` ("9 reps"); Arrow Up and Down change it by one step, Page Up and Down by five, Home and End jump to the bounds, and typing digits replaces the value. `segmented` controls, the RIR track and the accent tiles are radio groups (Reka UI `RadioGroup`): Tab enters the group, arrows move the selection. Dialogs trap focus, close on Escape and return focus to the control that opened them. The focus ring is a 2 px `wt-focus` outline with a 2 px offset on every control, radios and tiles included; text inputs and selects use the field ring instead (a 1 px accent border, a 1 px inset accent line and the `wt-focus-halo`), which is 2 px of accent. It is visible in both themes and every preset, and never removed.

Target size. At least 44 by 44 CSS pixels everywhere: a control drawn smaller (28 px chips and small buttons, 32 px dialog close, 42 px default buttons) extends its hit area to 44 with a pseudo-element. At least 48 by 48 for everything used during a workout: the stepper buttons (48 px tall, filling the width beside the value), set rows, every RIR segment, the segmented options, Finish, the primary action, the rest timer's buttons, and the connection banner's links.

Colour and text. Status is never conveyed by colour alone: saved sets have a check and the visually hidden word "Saved", "Waiting to sync" and "Not saved" are words with an icon, selection adds a check and a ring, the active tab adds an underline, chart PR points are hollow and larger as well as named in their titles and the table, and the trend arrows carry signed numbers. Text resizes to 200 % without loss; the layout reflows at 320 px (WCAG 1.4.10).

Motion. Almost nothing moves: hover and press change colour, opacity or shadow instantly. Popovers and the chart tooltip scale from 0.96 and fade over `duration-popover`; dialogs fade their underlay over `duration-overlay` and scale from 0.9 (slide up under 640 px); the tab bar bounces and its icon pops over `duration-playful` on press; skeletons pulse over `duration-pulse`; the busy spinner turns once per `duration-spin`; the syncing icon turns once per `duration-pulse`. Under `prefers-reduced-motion: reduce` every one of these is removed and the element shows its end state; the skeleton is a still block and the spinner a still ring.

Charts. Each SVG has `role="img"` and a `<title>` that states the range and the change in words. Every chart has a "Show as table" toggle with the same data. Dots are focusable only when the chart has fewer than 60 points; beyond that the table is the accessible path.

Screen reader copy. Icons are `aria-hidden` unless they are the only content of a button, in which case the button has an accessible name (the stepper's "One rep fewer" and "One rep more", the tab bar's labels, the dialog's close). Live updates (set saved, sync state, rest over) go through one polite live region; errors that block a form go through an assertive one and also move focus to the form message.

Manual release checks, recorded in the release PR: VoiceOver on iOS Safari logs a full session; NVDA with Firefox creates an exercise and reads the Exercise progress table; keyboard only completes first-run, creating an exercise and logging; 200 % zoom and 320 px width on Today and Exercise progress; the Ember preset in dark on the Log screen.

## The mockups

`docs/mockups/` holds the v2 screens: one static page per route and coverage state, generated from the same BEM markup and tokens as the app, and `screenshots/` with every route at 390 and 1280 px in light and dark and every remaining state at 390 px light (`wtrain/coverage.json` lists them). `index.html` links them all. The clickable first-workout flow (first run, add an exercise, log three sets offline, sync, finish, summary) and the design directions considered live on the design canvas "WTrain redesign screens" that ADR-0023 links. They are references for layout, hierarchy and copy; where this document and a mockup disagree, this document wins and the mockup is fixed.
