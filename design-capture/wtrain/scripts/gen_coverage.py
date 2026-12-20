#!/usr/bin/env python3
"""Builds ../coverage.json: one entry per route x state defined in docs/spec/05-ux-and-design.md.

Run once before capturing. Re-running keeps the status, files and reason of entries that already
exist (matched by id), so it is safe after editing the state list.
"""
import json
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
OUT = HERE.parent / "coverage.json"
I18N = ROOT / "internal/i18n/translation/en-US.json"

VIEWPORTS = ["1280x800", "pixel7"]
THEMES = ["light", "dark"]

GENERIC = "Screens (the four states of every data screen)"
SHELL = ["nav.label", "nav.today", "nav.history", "nav.exercises", "nav.settings", "nav.skip"]

# (route, state, section, keys, how) -- `how` says what the capture does to reach the state.
E = []


def add(route, state, section, keys, how):
    E.append((route, state, section, keys, how))


# Login
add("login", "idle", "Login", ["login.title", "login.username", "login.password", "login.submit", "login.show_password"], "signed out, /login")
add("login", "password-shown", "Login", ["login.title", "login.hide_password"], "type a password, press Show")
add("login", "submitting", "Login", ["login.title", "login.submit"], "hold POST auth/login, click Log in")
add("login", "invalid-credentials", "Login", ["login.title", "errors.invalid_credentials"], "wrong password")
add("login", "throttled", "Login", ["login.title", "errors.rate_limited"], "POST auth/login answered 429 with Retry-After: 42")
add("login", "offline", "Login", ["login.title", "login.offline"], "context offline before load")

# Setup
add("setup", "step1-password", "Setup", ["setup.step", "setup.password_title", "change_password.current", "change_password.new", "change_password.confirm", "setup.password_hint", "setup.continue"], "fresh owner, must_change_password")
add("setup", "step1-mismatch", "Setup", ["setup.step", "change_password.mismatch"], "confirm differs, submit")
add("setup", "step1-wrong-current", "Setup", ["setup.step", "change_password.wrong_current"], "wrong current password, submit")
add("setup", "step2-profile", "Setup", ["setup.step", "setup.profile_title", "profile.time_zone", "profile.units", "setup.time_zone_help", "setup.units_metric", "setup.units_imperial", "setup.finish"], "after step 1")
add("setup", "step2-zone-search", "Setup", ["setup.step", "profile.time_zone"], "time-zone combobox open with a search")
add("setup", "step2-no-zone-match", "Setup", ["setup.step", "profile.no_time_zone"], "time-zone search that matches nothing")

# Today
add("today", "default", "Today", ["today.title", "today.next_title", "today.days_since_meta", "today.target_label", "today.target_unit", "ns.reason.last_plus_one", "target_sets.label", "target_sets.set", "today.start", "today.choose_another", "today.since_title", "today.since_last", "today.since_days", "today.next_badge", "today.all_exercises", "today.changed_title", "today.weekly_title", "today.weekly_note", "today.show_table"] + SHELL, "seeded history, clock at reference as_of")
add("today", "weekly-table", "Today", ["today.weekly_week", "today.weekly_workouts", "today.week_of", "today.show_chart"], "press Show as table")
add("today", "picker-open", "Today", ["pick_exercise.title", "pick_exercise.cancel"], "press Choose another")
add("today", "active-workout", "Today", ["today.active_title", "today.active_meta", "today.resume"], "a workout started and not finished")
add("today", "pick-exercise", "Today", ["today.pick_title", "today.choose_another"], "dashboard answer with next_session null (intercepted)")
add("today", "no-exercises", "Today", ["today.no_exercises", "exercises.new"], "workouts exist but every exercise archived")
add("today", "hero-timed", "Today", ["today.next_title", "today.target_unit_time", "ns.reason.last_plus_one_time"], "dashboard answer whose next_session is Plank (intercepted)")
add("today", "first-run-empty", "Today", ["today.checklist_title", "today.checklist_add", "today.checklist_log", "today.checklist_todo"], "empty database after setup")
add("today", "first-run-has-exercise", "Today", ["today.checklist_title", "today.checklist_done", "today.checklist_todo"], "one exercise, no workouts")
add("today", "no-insights", "Today", ["today.since_title", "today.weekly_title"], "dashboard answer with insights [] (intercepted): What changed is not rendered")

# Log session
LOG = "Log session"
add("log", "first-set", LOG, ["log.eyebrow", "log.finish", "log.sets", "log.set_index", "log.status_now", "log.stepper_label", "log.stepper_hint", "log.decrement", "log.increment", "log.rir_legend", "log.rir_skip", "log.rir_most", "log.log_set"], "Start from Today")
add("log", "resting", LOG, ["log.status_saved", "log.rest_label", "log.rest_add", "log.rest_skip"], "two sets logged, timer counting")
add("log", "rest-over", LOG, ["log.rest_done"], "clock run past the rest target")
add("log", "correcting-set", LOG, ["log.stepper_label", "log.status_saved"], "tap a logged set")
add("log", "last-set-done", LOG, ["log.finish_exercise", "log.add_set", "log.add_exercise"], "every planned set logged")
add("log", "add-exercise-picker", LOG, ["pick_exercise.title", "log.add_exercise"], "press Add exercise")
add("log", "multi-exercise", LOG, ["log.exercise_legend", "log.finish_workout"], "a second exercise added")
add("log", "timed", LOG, ["log.eyebrow_time", "log.stepper_label_time", "log.decrement_time", "log.increment_time", "log.log_set_time"], "start Plank")
add("log", "unilateral", LOG, ["log.side_legend", "log.side_each", "log.side_left", "log.side_right", "log.added_load_label", "log.load_decrement", "log.load_increment", "log.unit_metric"], "start Pistol squat")
add("log", "external-load", LOG, ["log.load_label", "log.load_metric"], "an exercise with load_mode external")
add("log", "before-prefill", LOG, ["log.title"], "prefill request held: eyebrow reads Workout")
add("log", "banner-offline", LOG, ["sync.offline", "log.status_pending"], "context offline, two sets logged")
add("log", "banner-syncing", LOG, ["sync.syncing"], "back online, replayed PUT held")
add("log", "banner-failed", LOG, ["sync.failed", "sync.review", "log.status_failed", "log.retry", "log.retry_set"], "replayed PUT answered 422")
add("log", "banner-signed-out", LOG, ["sync.reauth"], "replayed PUT and auth/me answered 401")

# Workout
WK = "Workout"
add("workout", "default", WK, ["workout.eyebrow", "workout.summary", "workout.summary_change", "workout.new_best", "workout.sets", "workout.set_index", "workout.reps", "workout.details", "workout.notes", "workout.bodyweight", "workout.edit", "workout.delete"], "a fixture workout with a PR")
add("workout", "first-session", WK, ["workout.first_session"], "a workout holding an exercise's first session")
add("workout", "timed", WK, ["workout.summary_change"], "a fixture workout holding Plank")
add("workout", "zone-differs", WK, ["workout.time_in_zone"], "a workout created in another time zone")
add("workout", "no-notes-bodyweight", WK, ["workout.no_notes", "workout.no_bodyweight"], "a workout without notes and bodyweight")
add("workout", "editing", WK, ["workout.stepper_label", "workout.decrement", "workout.increment", "workout.add_set", "workout.start_time", "workout.bodyweight_metric", "workout.save", "workout.cancel"], "press Edit")
add("workout", "delete-dialog", WK, ["workout.delete_confirm", "workout.delete"], "press Delete workout")
add("workout", "summary-loading", WK, ["common.loading"], "summary request held")
add("workout", "summary-error", WK, ["common.retry"], "summary request answered 500")

# History
HI = "History"
add("history", "default", HI, ["history.title", "history.filters", "history.exercise", "history.all_exercises", "history.from", "history.to", "history.total", "history.total_time"], "seeded history")
add("history", "filtered", HI, ["history.exercise", "history.total"], "exercise filter set")
add("history", "load-more", HI, ["history.load_more"], "list answer with next_cursor (intercepted)")
add("history", "next-page-error", HI, ["common.retry"], "next page answered 500")
add("history", "no-match", HI, ["history.no_match"], "date range with no workouts")
add("history", "empty", HI, ["history.empty", "history.go_today"], "empty database")

# Exercises
EX = "Exercises"
add("exercises", "default", EX, ["exercises.title", "exercises.new", "exercises.show_archived", "exercises.method", "exercises.bilateral", "exercises.unilateral", "exercises.reps", "exercises.time", "exercises.sessions", "exercises.days_since", "exercises.edit"], "seeded history")
add("exercises", "show-archived", EX, ["exercises.archived"], "one exercise archived, Show archived ticked")
add("exercises", "empty", EX, ["exercises.empty", "exercises.new"], "empty database")

# Exercise form
EF = "Exercise form"
add("exercise-new", "default", EF, ["exercise_form.new_title", "exercise_form.name", "exercise_form.laterality", "exercise_form.bilateral", "exercise_form.unilateral", "exercise_form.measure", "exercise_form.reps", "exercise_form.time", "exercise_form.load_mode", "exercise_form.bodyweight", "exercise_form.external", "exercise_form.default_sets", "exercise_form.rest", "exercise_form.create", "exercise_form.cancel"], "/exercises/new")
add("exercise-new", "name-taken", EF, ["exercise_form.name_taken"], "a name that exists, submit")
add("exercise-edit", "default", EF, ["exercise_form.edit_title", "exercise_form.save", "exercise_form.archive"], "an exercise without sets")
add("exercise-edit", "has-sets", EF, ["exercise_form.edit_title", "exercise_form.archive"], "Pull-up: laterality and measure disabled with the hint")
add("exercise-edit", "archived", EF, ["exercise_form.unarchive"], "an archived exercise")

# Exercise progress
EP = "Exercise progress"
add("exercise", "default", EP, ["exercise_progress.both_sides", "exercise_progress.counted_reps", "exercise_progress.meta_sessions", "exercise_progress.best_session", "exercise_progress.last_session", "exercise_progress.vs_previous", "exercise_progress.days_since", "exercise_progress.typical_change", "exercise_progress.a_week", "exercise_progress.chart_title", "exercise_progress.show_table", "exercise_progress.legend_total", "exercise_progress.legend_pr", "exercise_progress.legend_gap", "exercise_progress.trend", "exercise_progress.sessions_title", "exercise_progress.col_date", "exercise_progress.col_sets", "exercise_progress.col_total", "exercise_progress.col_change", "exercise_progress.col_note", "exercise_progress.next_title", "exercise_progress.target_label", "exercise_progress.breaks_title", "exercises.edit"], "Pull-up")
add("exercise", "table-view", EP, ["exercise_progress.show_chart", "exercise_progress.sessions_title"], "press Show as table")
add("exercise", "dot-tooltip", EP, ["exercise_progress.chart_point", "exercise_progress.chart_point_pr"], "focus a chart dot")
add("exercise", "timed", EP, ["exercise_progress.counted_time", "exercise_progress.col_total_time", "exercise_progress.seconds"], "Plank")
add("exercise", "unilateral", EP, ["exercise_progress.per_side"], "Pistol squat")
add("exercise", "trend-not-shown", EP, ["exercise_progress.not_enough_data", "exercise_progress.needs_sessions", "exercise_progress.trend_insufficient"], "an exercise with fewer than 6 sessions")
add("exercise", "no-sessions", EP, ["exercise_progress.no_sessions", "exercise_progress.log_now"], "an exercise never trained")
add("exercise", "loading-title", EP, ["exercise_progress.title"], "analytics request held: header reads Exercise progress")

# Settings, Security, Data
SS = "Settings, Security, Data"
add("settings", "default", SS, ["settings.title", "settings.profile_title", "settings.security_link", "settings.data_link", "profile.time_zone", "profile.units", "theme.legend", "theme.system", "theme.light", "theme.dark", "settings.language", "settings.language_en_us", "settings.change_password"], "/settings")
add("settings", "saved", SS, ["settings.saved"], "change units")
add("settings", "save-refused", SS, ["api.error.internal"], "PATCH profile answered 500")
add("settings", "password-changed", SS, ["settings.password_changed"], "change the password")
add("settings", "password-mismatch", SS, ["change_password.mismatch"], "confirm differs")
add("security", "default", SS, ["security.title", "security.sessions_title", "security.this_device", "security.last_seen", "security.log_out", "security.tokens_title", "security.token_prefix", "security.scopes_list", "security.last_used", "security.never_used", "security.revoke", "security.token_name", "security.token_scopes", "security.scope_read", "security.scope_write", "security.scope_admin", "security.create_token"], "two sessions, three tokens")
add("security", "token-created", SS, ["security.new_token", "security.copy", "security.copy_warning"], "create a token")
add("security", "token-copied", SS, ["security.copied"], "press Copy")
add("security", "revoked-expired", SS, ["security.revoked", "security.expired"], "one token revoked, one expired")
add("security", "no-tokens", SS, ["security.no_tokens"], "no tokens")
add("security", "unknown-browser", SS, ["security.unknown_browser"], "a session with an empty user agent")
add("data", "default", SS, ["data.title", "data.exports_title", "data.sets_csv", "data.sets_csv_hint", "data.full_json", "data.full_json_hint", "data.backup_title", "data.backup", "data.backup_hint"], "/settings/data")

# Not found
add("not-found", "default", "Not found", ["not_found.title", "not_found.text", "not_found.go_today"], "/no/such/page")

# The four states of every data screen
DATA_ROUTES = ["today", "log", "workout", "history", "exercises", "exercise", "exercise-edit", "settings", "security"]
for r in DATA_ROUTES:
    add(r, "loading", GENERIC, ["common.loading"], "every GET held past 300 ms")
    add(r, "error", GENERIC, ["common.retry", "api.error.internal"], "every GET answered 500")
    add(r, "offline-cached", GENERIC, ["sync.offline"], "loaded once, then context offline and reload from the service worker")
    add(r, "offline-uncached", GENERIC, ["common.offline_uncached", "common.retry"], "every GET aborted as a network failure")


def flat(obj, prefix=""):
    for k, v in obj.items():
        if isinstance(v, dict):
            yield from flat(v, prefix + k + ".")
        else:
            yield prefix + k


def main():
    known = set(flat(json.loads(I18N.read_text())))
    plural_ok = lambda k: k in known  # noqa: E731
    missing = sorted({k for e in E for k in e[3] if not plural_ok(k)})
    if missing:
        print("keys not in en-US.json:", missing, file=sys.stderr)
        sys.exit(1)
    old = {}
    if OUT.exists():
        old = {e["id"]: e for e in json.loads(OUT.read_text())["entries"]}
    entries = []
    for route, state, section, keys, how in E:
        eid = f"{route}--{state}"
        prev = old.get(eid, {})
        entries.append(
            {
                "id": eid,
                "route": route,
                "state": state,
                "section": f"05-ux-and-design.md, {section}",
                "keys": keys,
                "how": how,
                "expected_files": [f"screens/{eid}--{v}--{t}.webp" for v in VIEWPORTS for t in THEMES],
                "files": prev.get("files", []),
                "status": prev.get("status", "pending"),
                "reason": prev.get("reason", ""),
            }
        )
    ids = [e["id"] for e in entries]
    assert len(ids) == len(set(ids)), "duplicate ids"
    OUT.write_text(
        json.dumps(
            {
                "about": "One entry per route x state in docs/spec/05-ux-and-design.md. status: pending | captured | not-reproducible.",
                "viewports": {"1280x800": "Desktop Chrome at 1280x800, deviceScaleFactor 1", "pixel7": "Playwright devices['Pixel 7'] (412x839 CSS px viewport), saved at device scale 2.625 (1082 px wide)"},
                "themes": THEMES,
                "entries": entries,
            },
            indent=2,
        )
        + "\n"
    )
    print(f"{len(entries)} entries -> {OUT}")


if __name__ == "__main__":
    main()
