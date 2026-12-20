"""WTrain v2 screens: every route and coverage.json state as markup built only from the v2 design system's BEM classes.
Copy comes from internal/i18n/translation/en-US.json (and 05 where it gives copy that the catalogue lacks)."""
import json, os

ICONS = json.loads(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "icons.json")).read())
STROKE = {16: 2.1, 20: 2.3, 24: 2, 28: 1.63}


def ic(name, size=20, cls=""):
    paths = "".join(f'<path d="{d}"></path>' for d in ICONS[name])
    c = f' class="icon {cls}"' if cls else ' class="icon"'
    return (f'<svg{c} viewBox="0 0 24 24" width="{size}" height="{size}" fill="none" stroke="currentColor" stroke-width="{STROKE[size]}" '
            f'stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">{paths}</svg>')


# ---------------------------------------------------------------- primitives
def btn(label, v="secondary", size="", extra="", icon=None, href=None, block=False, state=""):
    cls = f"button button--{v}" + (f" button--{size}" if size else "") + (" button--block" if block else "") + (f" {state}" if state else "")
    inner = (ic(icon, 16 if size == "small" else 20) if icon else "") + label
    if href:
        return f'<a class="{cls}" href="{href}"{extra}>{inner}</a>'
    return f'<button class="{cls}" type="button"{extra}>{inner}</button>'


def busy_btn(label, v="secondary", size=""):
    cls = f"button button--{v}" + (f" button--{size}" if size else "") + " button--busy"
    return f'<button class="{cls}" type="button" aria-busy="true" disabled="true"><span class="button__spinner"></span>{label}</button>'


def badge(label, v="", icon=None):
    return f'<span class="badge{" badge--" + v if v else ""}">{ic(icon, 16) if icon else ""}{label}</span>'


def page_header(title, eyebrow="", meta="", actions="", compact=False):
    e = f'<p class="page-header__eyebrow">{eyebrow}</p>' if eyebrow else ""
    m = f'<p class="page-header__meta">{meta}</p>' if meta else ""
    a = f'<div class="page-header__actions">{actions}</div>' if actions else ""
    return f'<header class="page-header{" page-header--compact" if compact else ""}"><div>{e}<h1 class="page-header__title">{title}</h1>{m}</div>{a}</header>'


def panel(body, title="", meta="", link="", footer="", mod="", aria=""):
    head = ""
    if title or meta or link:
        head = ('<div class="panel__header">' + (f'<h2 class="panel__title">{title}</h2>' if title else "")
                + (f'<span class="panel__meta">{meta}</span>' if meta else "") + (f'<span class="panel__link">{link}</span>' if link else "") + "</div>")
    f = f'<div class="panel__footer">{footer}</div>' if footer else ""
    mods = "".join(f" panel--{m}" for m in mod.split()) if mod else ""
    return f'<section class="panel{mods}"{aria}>{head}<div class="panel__body">{body}</div>{f}</section>'


def link(label, href="#"):
    return f'<a href="{href}">{label}</a>'


def stat(label, value, unit="", delta="", trend="", hero=False):
    u = f'<span class="stat__unit">{unit}</span>' if unit else ""
    d = ""
    if delta:
        icon = ic("trend-up", 16) if trend == "positive" else ic("trend-down", 16) if trend == "negative" else ""
        d = f'<span class="stat__delta{" stat__delta--" + trend if trend else ""}">{icon}{delta}</span>'
    return f'<div class="stat{" stat--hero" if hero else ""}"><span class="stat__label">{label}</span><span class="stat__value">{value}{u}</span>{d}</div>'


def target_sets(reps):
    items = "".join(f'<li class="target-sets__set"><span class="target-sets__index">Set {i}</span><span class="target-sets__reps">{r}</span></li>' for i, r in enumerate(reps, 1))
    return f'<div class="target-sets"><span class="target-sets__label">Target per set</span><ul class="target-sets__list" aria-label="Target per set">{items}</ul></div>'


def skeleton_lines(n=3, block=False):
    s = "".join(f'<div class="skeleton skeleton--line" style="width:{w}%"></div>' for w in [100, 82, 64, 90, 70][:n])
    if block:
        s += '<div class="skeleton skeleton--block"></div>'
    return f'<div style="display:flex;flex-direction:column;gap:var(--space-12)">{s}<span class="visually-hidden">Loading…</span></div>'


def error_state(msg="Something went wrong on the server.", busy=False, offline=False):
    b = busy_btn("Try again") if busy else btn("Try again")
    return f'<div class="error-state"><p class="error-state__message">{ic("offline" if offline else "alert")}{msg}</p>{b}</div>'


OFFLINE_UNCACHED = "You're offline and this hasn't been loaded before."


def empty_state(msg, actions=""):
    a = f'<div class="empty-state__actions">{actions}</div>' if actions else ""
    return f'<div class="empty-state"><p class="empty-state__message">{msg}</p>{a}</div>'


def form_message(text, v="error"):
    return f'<div class="form-message form-message--{v}" role="{"alert" if v == "error" else "status"}" tabIndex="-1">{ic("alert" if v == "error" else "check")}<span>{text}</span></div>'


def field(label, inner, hint="", error="", fid=""):
    h = f'<p class="form-field__hint">{hint}</p>' if hint else ""
    e = f'<p class="form-field__error">{ic("alert", 16)}{error}</p>' if error else ""
    return f'<div class="form-field{" form-field--invalid" if error else ""}"><label class="form-field__label" for="{fid}">{label}</label>{inner}{h}{e}</div>'


def text_input(value="", t="text", fid="", invalid=False, state="", disabled=False, placeholder=""):
    return (f'<input class="text-input{" text-input--invalid" if invalid else ""}{" " + state if state else ""}" id="{fid}" type="{t}" value="{value}"'
            + (' aria-invalid="true"' if invalid else "") + (' disabled="true"' if disabled else "") + (f' placeholder="{placeholder}"' if placeholder else "") + ">")


def select(options, fid="", state=""):
    o = "".join(f"<option>{x}</option>" for x in options)
    return f'<div class="select-input"><select class="select-input__input{" " + state if state else ""}" id="{fid}">{o}</select><span class="select-input__chevron">{ic("chevron-down")}</span></div>'


def segmented(legend, options, selected, track=False, disabled=False, hint="", states=None):
    states = states or {}
    o = ""
    for x in options:
        sel = x == selected
        o += (f'<button class="segmented__option{" segmented__option--selected" if sel else ""}{" " + states[x] if x in states else ""}" type="button" role="radio" aria-checked="{"true" if sel else "false"}"'
              + (' disabled="true"' if disabled else "") + f'><span class="segmented__check">{ic("check", 16)}</span>{x}</button>')
    h = f'<p class="segmented__hint">{hint}</p>' if hint else ""
    return f'<fieldset class="segmented{" segmented--track" if track else ""}"><legend class="segmented__legend">{legend}</legend><div class="segmented__options" role="radiogroup">{o}</div>{h}</fieldset>'


def stepper(label, value, unit="reps", target="", compact=False, dec="One rep fewer", inc="One rep more", valuetext=""):
    t = f'<span class="stepper__target">{target}</span>' if target else ""
    u = f'<span class="stepper__unit">{unit}</span>' if unit else ""
    s = 24 if compact else 28
    return (f'<div class="stepper{" stepper--compact" if compact else ""}"><span class="stepper__label">{label}{t}</span><div class="stepper__control">'
            f'<button class="stepper__button" type="button" aria-label="{dec}">{ic("minus", s)}</button>'
            f'<output class="stepper__value" role="spinbutton" tabIndex="0" aria-valuenow="{value}" aria-valuetext="{valuetext or str(value) + " " + unit}" aria-label="{label}">{value}{u}</output>'
            f'<button class="stepper__button" type="button" aria-label="{inc}">{ic("plus", s)}</button></div></div>')


RIR = ["Skip", "0", "1", "2", "3", "4+"]


def rir(selected="Skip"):
    return segmented("Reps left in the tank (optional)", RIR, selected, track=True)


def set_row(n, value, unit="reps", status="saved", detail=""):
    det = f'<span class="set-list__detail">{detail}</span>' if detail else ""
    st, mod, action = "", "", ""
    if status == "saved":
        st = f'<span class="set-list__status"><span class="set-list__icon">{ic("check")}</span><span class="visually-hidden">Saved</span></span>'
    elif status == "pending":
        mod = "pending"; st = f'<span class="set-list__status"><span class="set-list__icon">{ic("sync")}</span>Waiting to sync</span>'
    elif status == "failed":
        mod = "failed"; st = f'<span class="set-list__status"><span class="set-list__icon">{ic("alert")}</span>Not saved</span>'
        action = f'<span class="set-list__action button button--secondary button--small" aria-label="Retry set {n}">Retry</span>'
    elif status == "now":
        mod = "current"; st = '<span class="set-list__status">Now</span>'
    elif status == "upcoming":
        mod = "upcoming"; st = "<span></span>"
    elif status == "selected":
        mod = "current"; st = f'<span class="set-list__status"><span class="set-list__icon">{ic("check")}</span><span class="visually-hidden">Saved</span></span>'
    v = f'<span class="set-list__value">{value}</span>' + (f'<span class="set-list__unit">{unit}</span>' if unit else "")
    return (f'<li class="set-list__item{" set-list__item--" + mod if mod else ""}"><button class="set-list__row" type="button">'
            f'<span class="set-list__index">Set {n}</span><span>{v}{det}</span>{st}{action}</button></li>')


def set_list(rows):
    return f'<ol class="set-list" aria-label="Sets">{"".join(rows)}</ol>'


def rest_timer(n=1, time="1:42", done=False, primary=""):
    if done:
        return (f'<div class="rest-timer rest-timer--done" aria-live="off"><span class="rest-timer__text"><span class="rest-timer__label">Rest after set {n}</span>'
                f'<span class="rest-timer__time">Rest over</span></span><span class="rest-timer__actions">{btn("Skip", "minimal", "large")}</span></div>')
    return (f'<div class="rest-timer" aria-live="off"><span class="rest-timer__text"><span class="rest-timer__label">Rest after set {n}</span>'
            f'<span class="rest-timer__time">{time}</span></span><span class="rest-timer__actions">{btn("+30 s", "minimal", "large")}{btn("Skip", "minimal", "large")}</span></div>')


def action_bar(primary, secondary=None):
    s = f'<div class="action-bar__secondary">{"".join(secondary)}</div>' if secondary else ""
    return f'<div class="action-bar">{primary}{s}</div>'


def banner(kind, n=2):
    sets = "set" if n == 1 else "sets"
    if kind == "offline":
        return f'<div class="connection-banner connection-banner--offline"><span class="connection-banner__icon">{ic("offline")}</span><span class="connection-banner__text">Offline — {n} {sets} waiting to sync. Keep logging; nothing is lost.</span></div>'
    if kind == "offline0":
        return f'<div class="connection-banner connection-banner--offline"><span class="connection-banner__icon">{ic("offline")}</span><span class="connection-banner__text">Offline — 0 sets waiting to sync. Keep logging; nothing is lost.</span></div>'
    if kind == "syncing":
        return f'<div class="connection-banner connection-banner--syncing"><span class="connection-banner__icon">{ic("sync")}</span><span class="connection-banner__text">Syncing {n} {sets}…</span></div>'
    if kind == "failed":
        return (f'<div class="connection-banner connection-banner--failed"><span class="connection-banner__icon">{ic("alert")}</span><span class="connection-banner__text">{n} {sets} couldn\'t be saved.</span>'
                f'<a class="connection-banner__link" href="#">Review</a></div>')
    if kind == "signed-out":
        return (f'<div class="connection-banner connection-banner--signed-out"><span class="connection-banner__icon">{ic("sign-in")}</span><span class="connection-banner__text">Signed out — log in again to sync {n} {sets}. Nothing is lost.</span>'
                f'<a class="connection-banner__link" href="#">Log in</a></div>')
    return ""


def dialog(title, body, actions="", close_label="Cancel"):
    a = f'<div class="dialog__actions">{actions}</div>' if actions else ""
    return (f'<div class="dialog"><div class="dialog__layer"><div class="dialog__overlay"></div><div class="dialog__content" role="dialog" aria-modal="true" aria-labelledby="dialog-title">'
            f'<div class="dialog__header"><h2 class="dialog__title" id="dialog-title">{title}</h2><button class="dialog__close" type="button" aria-label="{close_label}">{ic("close", 16)}</button></div>'
            f'<div class="dialog__body">{body}</div>{a}</div></div></div>')


PICKER_ROWS = [("17", "Bar dip", "17 days since last trained"), ("9", "Pull-up", "9 days since last trained"), ("19", "Plank", "19 days since last trained"), ("—", "Pistol squat", "Not trained yet")]


def picker(rows=PICKER_ROWS):
    items = "".join(f'<li><button class="exercise-picker__item" type="button"><span class="exercise-picker__days" aria-hidden="true">{d}</span>'
                     f'<span class="exercise-picker__text"><span class="exercise-picker__name">{n}</span><span class="exercise-picker__meta">{m}</span></span></button></li>' for d, n, m in rows)
    return dialog("Choose an exercise", f'<ul class="exercise-picker">{items}</ul>', btn("Cancel", "ghost"))


# ---------------------------------------------------------------- shell
NAV = [("today", "Today"), ("history", "History"), ("exercises", "Exercises"), ("settings", "Settings")]


def nav(active):
    lis = ""
    for icon, label in NAV:
        cur = icon == active
        lis += (f'<li><a class="nav-bar__item{" nav-bar__item--active" if cur else ""}" href="#"{" aria-current=" + chr(34) + "page" + chr(34) if cur else ""}>'
                f'<span class="nav-bar__icon">{ic(icon, 24)}</span><span class="nav-bar__label">{label}</span></a></li>')
    return f'<nav class="nav-bar" aria-label="Main"><ul class="nav-bar__list">{lis}</ul></nav>'


def header():
    return '<header class="app-shell__header"><div class="app-shell__header-inner"><a class="app-shell__wordmark" href="#">WTrain</a></div></header>'


def shell(main, rail="", active="today", banner_html="", overlay="", focused=False, bottom=""):
    if focused:
        return (f'<div class="app-shell"><a class="app-shell__skip" href="#main">Skip to content</a>{header()}{banner_html}<div class="app-shell__columns">'
                f'<main class="app-shell__main app-shell__main--focused" id="main">{main}{bottom}</main></div>{overlay}</div>')
    r = f'<aside class="app-shell__column--narrow">{rail}</aside>' if rail else ""
    return (f'<div class="app-shell"><a class="app-shell__skip" href="#main">Skip to content</a>{header()}{banner_html}<div class="app-shell__columns">'
            f'<div class="app-shell__nav">{nav(active)}</div><main class="app-shell__main" id="main">{main}</main>{r}</div>{overlay}</div>')


def plain(main, overlay=""):
    """Login and setup: no header, no nav."""
    return f'<div class="app-shell"><div class="login">{main}</div>{overlay}</div>'


# ---------------------------------------------------------------- Today
TODAY_EYEBROW = "Sunday, December 20"


def hero_next(timed=False):
    if timed:
        body = (stat("Target for today", "2:40", "seconds in 3 sets", hero=True) + '<p class="trend-note__text">Last time 2:35. Five seconds more than that.</p>' + target_sets(["0:55", "0:55", "0:50"]))
        return panel(body, "Next: Plank", "19 days since last time", footer=btn("Start plank", "primary", "large") + btn("Choose another", "minimal", "large"), mod="hero")
    body = (stat("Target for today", "40", "reps in 5 sets", hero=True) + '<p class="trend-note__text">Last time 39. One more rep than that.</p>' + target_sets([9, 8, 8, 8, 7]))
    return panel(body, "Next: Pull-up", "9 days since last time", footer=btn("Start pull-up", "primary", "large") + btn("Choose another", "minimal", "large"), mod="hero")


def hero_active():
    return panel('<p class="trend-note__text">Started 6:40 PM · Pull-up, Bar dip</p>', "Workout in progress", footer=btn("Resume", "primary", "large", href="#"), mod="hero")


def hero_pick():
    return panel('<p class="empty-state__message">Pick an exercise to start</p>', "Pick an exercise to start", footer=btn("Choose another", "primary", "large"), mod="hero")


def hero_no_exercises():
    return panel(empty_state("Add an exercise to start logging.", btn("New exercise", "primary", "large", href="#")), "Today", mod="hero")


def since_panel(rail=True, timed_row=True):
    rows = [("Pull-up", "Last: Dec 11, 39 reps", "9", "days", True), ("Bar dip", "Last: Dec 3, 42 reps", "17", "days", False)]
    if timed_row:
        rows.append(("Plank", "Last: Dec 1, 3:10", "19", "days", False))
    lis = "".join(f'<li class="since-list__item"><span><span class="since-list__name">{n}</span>{" " + badge("next", "next") if nb else ""}<br><span class="since-list__last">{l}</span></span>'
                  f'<span class="since-list__days">{d}<span class="since-list__days-unit">{u}</span></span></li>' for n, l, d, u, nb in rows)
    lis += '<li class="since-list__item"><span><span class="since-list__name">Pistol squat</span><br><span class="since-list__last">Not trained yet</span></span></li>'
    return panel(f'<ul class="since-list">{lis}</ul>', "Since last trained", link=link("All exercises"), mod="rail" if rail else "")


def insight_items():
    return [
        ("new-best", "pr", "2 new bests in the last 14 days", "Pull-up 39 (Dec 11) · Bar dip 42 (Dec 3)"),
        ("long-break", "", "17 days since Bar dip.", "Start with your last total, 42."),
        ("trend-down", "trend-down", "2 workouts a week over the last 4 weeks, down from 3.", "Longest break: 9 days (Nov 18 – Nov 27)."),
    ]


def changed_panel():
    lis = "".join(f'<li class="insight-list__item{" insight-list__item--" + m if m else ""}"><span class="insight-list__icon">{ic(i)}</span><span class="insight-list__text">'
                  f'<a class="insight-list__headline" href="#" aria-describedby="ins{k}">{h}</a><span class="insight-list__detail" id="ins{k}">{d}</span></span></li>'
                  for k, (i, m, h, d) in enumerate(insight_items()))
    return panel(f'<ul class="insight-list">{lis}</ul>', "What changed")


WEEKS = [2, 3, 2, 4, 3, 1, 3, 2, 3, 2, 3, 2]


def week_svg():
    svg = '<svg class="week-bars__svg" viewBox="0 0 300 150" role="img" aria-label="Workouts per week from the week of Sep 28 to the week of Dec 14: 2 in the first week, 2 so far in this one.">'
    for y, v in [(120, 0), (90, 1), (60, 2), (30, 3), (0, 4)]:
        svg += f'<line class="week-bars__grid" x1="18" x2="300" y1="{y + 6}" y2="{y + 6}"></line><text class="week-bars__axis" x="0" y="{y + 10}">{v}</text>'
    for i, v in enumerate(WEEKS):
        x = 24 + i * 23; h = v * 30; inc = i == len(WEEKS) - 1
        svg += f'<rect class="week-bars__bar{" week-bars__bar--incomplete" if inc else ""}" x="{x}" y="{126 - h}" width="15" height="{h}" rx="2"></rect>'
    svg += '<text class="week-bars__axis" x="24" y="146">Sep 28</text><text class="week-bars__axis" x="300" y="146" text-anchor="end">Dec 14</text></svg>'
    return svg


def weekly_panel(table=False, rail=True):
    if table:
        rows = "".join(f'<tr class="data-table__row"><th class="data-table__cell data-table__cell--date" scope="row">Week of {d}</th><td class="data-table__cell data-table__cell--numeric">{v}</td></tr>'
                       for d, v in zip(["Sep 28", "Oct 5", "Oct 12", "Oct 19", "Oct 26", "Nov 2", "Nov 9", "Nov 16", "Nov 23", "Nov 30", "Dec 7", "Dec 14"], WEEKS))
        body = (f'<table class="data-table"><thead><tr><th class="data-table__head" scope="col" style="width:60%">Week</th><th class="data-table__head data-table__head--numeric" scope="col" style="width:40%">Workouts</th></tr></thead><tbody>{rows}</tbody></table>')
        lk = f'<button class="button button--ghost button--small" type="button">Show as chart</button>'
    else:
        body = f'<div class="week-bars">{week_svg()}<p class="week-bars__note">This week so far: 2. The outlined bar is a week that isn\'t over yet.</p></div>'
        lk = f'<button class="button button--ghost button--small" type="button">Show as table</button>'
    return panel(body, "Workouts per week", link=lk, mod="rail" if rail else "")


def checklist(has_exercise=False):
    a = (f'<li class="checklist__item{" checklist__item--done" if has_exercise else ""}"><a class="checklist__task" href="#" aria-describedby="ck1">Add an exercise</a>'
         f'<span class="checklist__status" id="ck1">{badge("Done", "established", "check") if has_exercise else badge("To do")}</span></li>')
    b = (f'<li class="checklist__item"><button class="checklist__task button button--ghost" type="button" aria-describedby="ck2"' + ("" if has_exercise else ' disabled="true"')
         + f'>Log your first workout</button><span class="checklist__status" id="ck2">{badge("To do")}</span></li>')
    return panel(f'<ul class="checklist">{a}{b}</ul>', "Get started", mod="hero")


def today(state):
    ph = page_header("Today", TODAY_EYEBROW)
    rail = since_panel() + weekly_panel()
    feed = [hero_next(), changed_panel()]
    banner_html, overlay = "", ""
    if state == "weekly-table":
        rail = since_panel() + weekly_panel(table=True)
    elif state == "picker-open":
        overlay = picker()
    elif state == "active-workout":
        feed = [hero_active(), changed_panel()]
    elif state == "pick-exercise":
        feed = [hero_pick(), changed_panel()]
    elif state == "no-exercises":
        feed = [hero_no_exercises()]; rail = ""
    elif state == "hero-timed":
        feed = [hero_next(timed=True), changed_panel()]
    elif state == "first-run-empty":
        feed = [checklist(False)]; rail = ""
    elif state == "first-run-has-exercise":
        feed = [checklist(True)]; rail = ""
    elif state == "no-insights":
        feed = [hero_next()]
    elif state == "loading":
        feed = [panel(skeleton_lines(3, True), "Today", mod="hero"), panel(skeleton_lines(3), "What changed")]
        rail = panel(skeleton_lines(3), "Since last trained", mod="rail") + panel(skeleton_lines(2, True), "Workouts per week", mod="rail")
    elif state == "error":
        feed = [panel(error_state(), mod="hero")]; rail = ""
    elif state == "offline-cached":
        banner_html = banner("offline0")
    elif state == "offline-uncached":
        banner_html = banner("offline0"); feed = [panel(error_state(OFFLINE_UNCACHED, offline=True), mod="hero")]; rail = ""
    return shell(ph + "".join(feed), rail, "today", banner_html, overlay)


# ---------------------------------------------------------------- Log session
def log(state):
    total = "40 reps"
    finish = btn("Finish", "ghost", "large")
    eyebrow = "Workout · target 40 reps"
    title = "Pull-up"
    seg_ex = ""
    side = ""
    load = ""
    value, n, label = 9, 1, "Set 1 reps"
    rows = [set_row(1, 9, status="now"), set_row(2, 8, status="upcoming"), set_row(3, 8, status="upcoming"), set_row(4, 8, status="upcoming"), set_row(5, 7, status="upcoming")]
    primary = btn("Log set 1 · 9 reps", "primary", "large", block=True)
    secondary = None
    rest = ""
    banner_html = ""
    overlay = ""
    stepper_html = None
    if state in ("resting", "rest-over", "banner-offline", "banner-syncing", "banner-failed", "banner-signed-out", "offline-cached"):
        rows = [set_row(1, 9), set_row(2, 8), set_row(3, 8, status="now"), set_row(4, 8, status="upcoming"), set_row(5, 7, status="upcoming")]
        value, n = 8, 3
        primary = btn("Log set 3 · 8 reps", "primary", "large", block=True)
        if state == "resting":
            rest = rest_timer(2, "1:42")
        if state == "rest-over":
            rest = rest_timer(2, done=True)
        if state in ("banner-offline", "offline-cached"):
            banner_html = banner("offline", 2)
            rows[0] = set_row(1, 9, status="pending"); rows[1] = set_row(2, 8, status="pending")
            rest = rest_timer(2, "1:12")
        if state == "banner-syncing":
            banner_html = banner("syncing", 2)
            rows[0] = set_row(1, 9, status="pending"); rows[1] = set_row(2, 8, status="pending")
        if state == "banner-failed":
            banner_html = banner("failed", 1)
            rows[1] = set_row(2, 8, status="failed")
        if state == "banner-signed-out":
            banner_html = banner("signed-out", 2)
            rows[0] = set_row(1, 9, status="pending"); rows[1] = set_row(2, 8, status="pending")
    if state == "correcting-set":
        rows = [set_row(1, 9), set_row(2, 8, status="selected"), set_row(3, 8, status="upcoming"), set_row(4, 8, status="upcoming"), set_row(5, 7, status="upcoming")]
        value, n = 8, 2
        primary = btn("Log set 2 · 8 reps", "primary", "large", block=True)
    if state == "last-set-done":
        rows = [set_row(1, 9), set_row(2, 8), set_row(3, 8), set_row(4, 8), set_row(5, 8)]
        value, n = 8, 5
        primary = btn("Finish Pull-up", "primary", "large", block=True)
        secondary = [btn("Add another set", "secondary", "large"), btn("Add exercise", "secondary", "large")]
        rest = rest_timer(5, "1:55")
    if state == "add-exercise-picker":
        rows = [set_row(1, 9), set_row(2, 8), set_row(3, 8), set_row(4, 8), set_row(5, 8)]
        primary = btn("Finish Pull-up", "primary", "large", block=True)
        secondary = [btn("Add another set", "secondary", "large"), btn("Add exercise", "secondary", "large")]
        overlay = picker([r for r in PICKER_ROWS if r[1] != "Pull-up"])
    if state == "multi-exercise":
        seg_ex = segmented("Exercise", ["Pull-up", "Bar dip"], "Bar dip")
        title, eyebrow = "Bar dip", "Workout · target 43 reps"
        rows = [set_row(1, 10), set_row(2, 9, status="now"), set_row(3, 8, status="upcoming"), set_row(4, 8, status="upcoming"), set_row(5, 8, status="upcoming")]
        value, n = 9, 2
        primary = btn("Log set 2 · 9 reps", "primary", "large", block=True)
    if state == "timed":
        title, eyebrow = "Plank", "Workout · target 2:40"
        rows = [set_row(1, "0:55", "", status="now"), set_row(2, "0:55", "", status="upcoming"), set_row(3, "0:50", "", status="upcoming")]
        stepper_html = stepper("Set 1 time", "0:55", "", "Last time 2:35 in total", dec="Five seconds less", inc="Five seconds more", valuetext="55 seconds")
        primary = btn("Log set 1 · 0:55", "primary", "large", block=True)
    if state == "unilateral":
        title, eyebrow = "Pistol squat", "Workout · target 30 reps"
        side = segmented("Side", ["Each side", "Left", "Right"], "Left")
        rows = [set_row(1, 6, detail="Left"), set_row(2, 6, detail="Right"), set_row(3, 6, status="now"), set_row(4, 6, status="upcoming"), set_row(5, 6, status="upcoming")]
        value, n = 6, 3
        primary = btn("Log set 3 · 6 reps", "primary", "large", block=True)
    if state == "external-load":
        title, eyebrow = "Bench press", "Workout · target 40 reps"
        load = stepper("Load", "60.0", "kg", compact=True, dec="Less load", inc="More load", valuetext="60.0 kg")
        rows = [set_row(1, 8, detail="60.0 kg"), set_row(2, 8, status="now"), set_row(3, 8, status="upcoming"), set_row(4, 8, status="upcoming"), set_row(5, 8, status="upcoming")]
        value, n = 8, 2
        primary = btn("Log set 2 · 8 reps", "primary", "large", block=True)
    if state == "before-prefill":
        head = page_header("Pull-up", "Workout", actions=finish, compact=True)
        main = head + panel(skeleton_lines(2, True)) + panel(skeleton_lines(4), "Sets")
        return shell(main, focused=True, bottom="")
    if state in ("loading",):
        head = page_header("Workout", "Workout", compact=True)
        return shell(head + panel(skeleton_lines(2, True)) + panel(skeleton_lines(4), "Sets"), focused=True)
    if state == "error":
        return shell(page_header("Workout", "Workout", compact=True) + panel(error_state()), focused=True)
    if state == "offline-uncached":
        return shell(page_header("Workout", "Workout", compact=True) + panel(error_state(OFFLINE_UNCACHED, offline=True)), focused=True, banner_html=banner("offline0"))
    if stepper_html is None:
        last = {"multi-exercise": 42, "unilateral": 28, "external-load": 38}.get(state, 39)
        stepper_html = stepper(f"Set {n} reps", value, "reps", f"Last time {last} in total", valuetext=f"{value} reps")
    head = page_header(title, eyebrow, actions=finish, compact=True)
    work = panel(seg_ex + stepper_html + side + load + rir())
    sets = panel(set_list(rows), "Sets")
    bottom = (rest + action_bar(primary, secondary))
    return shell(head + work + sets, focused=True, banner_html=banner_html, overlay=overlay, bottom=bottom)


# ---------------------------------------------------------------- Workout
def workout_sets(name, reps, unit="reps"):
    items = "".join(f'<li class="workout-sets__item"><span class="workout-sets__index">Set {i}</span><span class="workout-sets__value">{r}{" " + unit if unit else ""}</span></li>' for i, r in enumerate(reps, 1))
    return panel(f'<ul class="workout-sets__list" aria-label="{name} sets">{items}</ul>', name)


def summary(items):
    lis = ""
    for name, change, b in items:
        bb = badge("New best", "pr", "new-best") if b == "pr" else badge("First session") if b == "first" else ""
        lis += f'<li class="session-summary__item"><span class="session-summary__text"><span class="session-summary__name">{name}</span><span class="session-summary__change">{change}</span></span><span class="session-summary__badge">{bb}</span></li>'
    return panel(f'<ul class="session-summary">{lis}</ul>', "Compared with last time")


def details(notes="Hotel gym. Felt strong.", bw="72.5 kg"):
    return panel(f'<dl style="display:grid;grid-template-columns:auto 1fr;gap:var(--space-8) var(--space-16);margin:0">'
                 f'<dt class="stat__label">Notes</dt><dd style="margin:0">{notes}</dd><dt class="stat__label">Bodyweight</dt><dd style="margin:0">{bw}</dd></dl>', "Notes and bodyweight")


def workout(state):
    meta = "6:40 PM"
    if state == "zone-differs":
        meta = "6:40 PM · Europe/Madrid"
    ph = page_header("Friday, December 11", "Workout", meta, actions=btn("Edit"))
    summ = summary([("Pull-up", "39 reps, +2 vs last time", "pr"), ("Bar dip", "42 reps, +0 vs last time", "")])
    sets = workout_sets("Pull-up", [9, 8, 8, 7, 7]) + workout_sets("Bar dip", [10, 9, 8, 8, 7])
    det = details()
    delete = f'<div>{btn("Delete workout", "ghost", icon="trash")}</div>'
    overlay = ""
    if state == "first-session":
        summ = summary([("Plank", "3:10", "first")]); sets = workout_sets("Plank", ["1:05", "1:05", "1:00"], "")
        ph = page_header("Tuesday, December 1", "Workout", "7:15 AM", actions=btn("Edit"))
    elif state == "timed":
        summ = summary([("Plank", "2:40, +0:10 vs last time", "")]); sets = workout_sets("Plank", ["0:55", "0:55", "0:50"], "")
    elif state == "no-notes-bodyweight":
        det = details("No notes", "Not recorded")
    elif state == "editing":
        ph = page_header("Friday, December 11", "Workout", meta)
        steppers = "".join(f'<li>{stepper(f"Pull-up set {i} reps", r, "reps", compact=True)}</li>' for i, r in enumerate([9, 8, 8, 7, 7], 1))
        sets = panel(f'<div class="workout-sets workout-sets--editing"><ul class="workout-sets__list" aria-label="Pull-up sets">{steppers}</ul>{btn("Add set", "minimal", icon="plus")}</div>', "Pull-up")
        det = panel(field("Start time", text_input("2026-12-11T18:40", "datetime-local", "st"), fid="st") + field("Notes", '<textarea class="text-input text-input--multiline" id="nt">Hotel gym. Felt strong.</textarea>', fid="nt")
                    + field("Bodyweight (kg)", text_input("72.5", "text", "bw"), fid="bw"), "Notes and bodyweight", footer=btn("Save", "primary") + btn("Cancel", "ghost"))
        summ = ""; delete = ""
    elif state == "delete-dialog":
        overlay = dialog("Delete workout", "<p>Delete this workout? Its sets are deleted too. This can't be undone.</p>", btn("Cancel", "ghost") + btn("Delete workout", "danger"))
    elif state == "summary-loading":
        summ = panel(skeleton_lines(2), "Compared with last time")
    elif state == "summary-error":
        summ = panel(error_state(), "Compared with last time")
    elif state == "loading":
        return shell(page_header("Workout", "Workout") + panel(skeleton_lines(2), "Compared with last time") + panel(skeleton_lines(2, True)), active="history")
    elif state == "error":
        return shell(page_header("Workout", "Workout") + panel(error_state()), active="history")
    elif state == "offline-cached":
        return shell(ph + summ + sets + det + delete, active="history", banner_html=banner("offline0"))
    elif state == "offline-uncached":
        return shell(page_header("Workout", "Workout") + panel(error_state(OFFLINE_UNCACHED, offline=True)), active="history", banner_html=banner("offline0"))
    return shell(ph + summ + sets + det + delete, active="history", overlay=overlay)


# ---------------------------------------------------------------- History
def wcard(day, date, time, title, lines, footer=""):
    return (f'<article class="workout-list__item"><div class="workout-list__author"><span class="workout-list__day" aria-hidden="true">{day}</span>'
            f'<span class="workout-list__when"><a class="workout-list__link" href="#">{date}</a><span class="workout-list__time">{time}</span></span></div>'
            f'<h3 class="workout-list__exercises">{title}</h3><ul>' + "".join(f'<li class="workout-list__exercise">{l}</li>' for l in lines) + "</ul>"
            + (f'<div class="workout-list__footer">{footer}</div>' if footer else "") + "</article>")


def history_filters():
    return ('<search aria-label="Filter workouts"><section class="panel"><div style="display:grid;grid-template-columns:repeat(2, minmax(0, 1fr));gap:var(--space-12)">'
            + '<div style="grid-column:1 / -1">' + field("Exercise", select(["All exercises", "Pull-up", "Bar dip", "Plank", "Pistol squat"], "hx"), fid="hx") + '</div>'
            + field("From", text_input("", "date", "hf"), fid="hf") + field("To", text_input("", "date", "ht"), fid="ht") + "</div></section></search>")


def history_list(more=True):
    dec = (wcard(11, "Friday, December 11", "6:40 PM", "Pull-up · Bar dip", ["Pull-up · 39 reps", "Bar dip · 42 reps"], badge("New best", "pr", "new-best"))
           + wcard(3, "Thursday, December 3", "7:05 PM", "Bar dip", ["Bar dip · 42 reps"], badge("New best", "pr", "new-best"))
           + wcard(1, "Tuesday, December 1", "7:15 AM", "Plank", ["Plank · 3:10"]))
    nov = (wcard(30, "Monday, November 30", "6:55 PM", "Pull-up", ["Pull-up · 37 reps"])
           + wcard(26, "Thursday, November 26", "6:30 PM", "Bar dip · Plank", ["Bar dip · 41 reps", "Plank · 3:00"]))
    return (f'<div class="workout-list"><section class="workout-list__month"><h2 class="workout-list__heading">December 2026</h2><div class="workout-list__items">{dec}</div></section>'
            f'<section class="workout-list__month"><h2 class="workout-list__heading">November 2026</h2><div class="workout-list__items">{nov}</div></section></div>')


def history(state):
    ph = page_header("History")
    body = history_filters() + history_list()
    foot = f'<div style="display:flex;justify-content:center;padding:var(--space-8) 0">{btn("Load more", "minimal")}</div>'
    bh = ""
    if state == "filtered":
        body = (history_filters().replace("<option>All exercises</option><option>Pull-up</option>", "<option>Pull-up</option><option>All exercises</option>")
                + '<div class="workout-list"><section class="workout-list__month"><h2 class="workout-list__heading">December 2026</h2><div class="workout-list__items">'
                + wcard(11, "Friday, December 11", "6:40 PM", "Pull-up", ["Pull-up · 39 reps"]) + "</div></section></div>")
        foot = ""
    elif state == "load-more":
        foot = f'<div style="display:flex;justify-content:center;padding:var(--space-8) 0">{busy_btn("Load more", "minimal")}</div>'
    elif state == "next-page-error":
        foot = panel(error_state())
    elif state == "no-match":
        body = history_filters() + panel(empty_state("No workouts match these filters.")); foot = ""
    elif state == "empty":
        body = panel(empty_state("No workouts yet. Workouts you log appear here.", btn("Go to Today", "primary", href="#"))); foot = ""
    elif state == "loading":
        body = history_filters() + panel(skeleton_lines(3)) + panel(skeleton_lines(3)); foot = ""
    elif state == "error":
        body = history_filters() + panel(error_state()); foot = ""
    elif state == "offline-cached":
        bh = banner("offline0")
    elif state == "offline-uncached":
        bh = banner("offline0"); body = history_filters() + panel(error_state(OFFLINE_UNCACHED, offline=True)); foot = ""
    return shell(ph + body + foot, active="history", banner_html=bh)


# ---------------------------------------------------------------- Exercises
EX_ROWS = [("Bar dip", "Both sides together · reps", "17 days since last trained · 21 sessions", False),
           ("Pistol squat", "One side at a time · reps", "Not trained yet · No sessions", False),
           ("Plank", "Both sides together · time", "19 days since last trained · 8 sessions", False),
           ("Pull-up", "Both sides together · reps", "9 days since last trained · 13 sessions", False)]


def exercise_rows(rows):
    lis = ""
    for name, method, hist, arch in rows:
        lis += (f'<li class="token-list__item"><span class="token-list__text"><span class="token-list__title"><a class="token-list__name" href="#">{name}</a>{badge("Archived") if arch else ""}</span>'
                f'<span class="token-list__detail">{method}</span><span class="token-list__detail">{hist}</span></span>'
                f'<a class="token-list__action button button--secondary button--small" href="#" aria-label="Edit {name}">Edit</a></li>')
    return f'<ul class="token-list">{lis}</ul>'


def archived_toggle(checked=False):
    return (f'<label class="checkbox-group__option"><input class="checkbox-group__input" type="checkbox"{" checked=" + chr(34) + "true" + chr(34) if checked else ""}>Show archived</label>')


def exercises(state):
    ph = page_header("Exercises", actions=btn("New exercise", "primary", href="#"))
    rows = EX_ROWS
    body = panel(archived_toggle() + exercise_rows(rows))
    bh = ""
    if state == "show-archived":
        body = panel(archived_toggle(True) + exercise_rows(rows[:1] + [("Muscle-up", "Both sides together · reps", "212 days since last trained · 4 sessions", True)] + rows[1:]))
    elif state == "empty":
        body = panel(empty_state("No exercises yet.", btn("New exercise", "primary", href="#")))
    elif state == "loading":
        body = panel(skeleton_lines(4))
    elif state == "error":
        body = panel(error_state())
    elif state == "offline-cached":
        bh = banner("offline0")
    elif state == "offline-uncached":
        bh = banner("offline0"); body = panel(error_state(OFFLINE_UNCACHED, offline=True))
    return shell(ph + body, active="exercises", banner_html=bh)


def exercise_form(mode="new", state="default"):
    name = "" if mode == "new" else "Pull-up"
    err = ""
    if state == "name-taken":
        name, err = "Pull-up", "You already have an exercise called Pull-up."
    if state == "archived":
        name = "Muscle-up"
    locked = state == "has-sets"
    hint = "Can't change once you have logged sets." if locked else ""
    body = (field("Name", text_input(name, "text", "nm", invalid=bool(err)), error=err, fid="nm")
            + segmented("How is it done?", ["Both sides together", "One side at a time"], "Both sides together", disabled=locked, hint=hint)
            + segmented("What do you count?", ["Reps", "Time"], "Reps", disabled=locked, hint=hint)
            + segmented("Weight", ["Bodyweight (added weight optional)", "External weight"], "Bodyweight (added weight optional)")
            + stepper("Default sets", 5, "sets", compact=True, dec="One set fewer", inc="One set more", valuetext="5 sets")
            + stepper("Rest between sets", "2:00", "min", compact=True, dec="15 seconds less", inc="15 seconds more", valuetext="2 minutes"))
    if mode == "new":
        title = "New exercise"
        footer = btn("Create exercise", "primary") + btn("Cancel", "ghost")
    else:
        title = "Edit exercise"
        footer = btn("Save", "primary") + btn("Cancel", "ghost") + (btn("Unarchive", "secondary") if state == "archived" else btn("Archive", "secondary"))
    eyebrow = "Exercises"
    meta = badge("Archived") if state == "archived" else ""
    ph = page_header(title, eyebrow, actions=meta)
    if state == "loading":
        return shell(ph + panel(skeleton_lines(4, True)), active="exercises")
    if state == "error":
        return shell(ph + panel(error_state()), active="exercises")
    if state == "offline-uncached":
        return shell(ph + panel(error_state(OFFLINE_UNCACHED, offline=True)), active="exercises", banner_html=banner("offline0"))
    bh = banner("offline0") if state == "offline-cached" else ""
    return shell(ph + panel(f'<div style="display:flex;flex-direction:column;gap:var(--space-20)">{body}</div>', footer=footer), active="exercises", banner_html=bh)


# ---------------------------------------------------------------- Exercise progress
CHART_PTS = [(20, 112), (80, 104), (140, 104), (230, 120), (290, 96), (350, 92), (410, 84), (470, 80), (530, 72)]


def chart_svg(W, H=150, focus=False):
    k = (W - 40) / 520
    X = lambda x: round(28 + (x - 20) * k + 6)
    c = f'<svg class="chart__svg" viewBox="0 0 {W} {H}" role="img" aria-label="Pull-up session totals from Sep 28 to Dec 11: 30 to 39 reps over 13 sessions">'
    for y, v in [(132, 30), (92, 35), (52, 40)]:
        c += f'<line class="chart__grid" x1="28" x2="{W}" y1="{y}" y2="{y}"></line><text class="chart__axis" x="0" y="{y + 4}">{v}</text>'
    c += f'<rect class="chart__gap" x="{X(150)}" y="20" width="{X(220) - X(150)}" height="112" rx="2"><title>Break of 17 days, Nov 13 to Nov 30</title></rect>'
    c += '<polyline class="chart__line" points="' + " ".join(f"{X(x)},{y}" for x, y in CHART_PTS[:3]) + '"></polyline><polyline class="chart__line" points="' + " ".join(f"{X(x)},{y}" for x, y in CHART_PTS[3:]) + '"></polyline>'
    for i, (x, y) in enumerate(CHART_PTS):
        if i in (4, 8):
            c += f'<circle class="chart__dot chart__dot--pr{" is-focus" if (i == 8 and focus) else ""}" cx="{X(x)}" cy="{y}" r="6"></circle>'
        else:
            c += f'<circle class="chart__dot" cx="{X(x)}" cy="{y}" r="4"></circle>'
    c += f'<text class="chart__axis" x="{X(530) - 4}" y="{72 - 12}" text-anchor="middle">39</text>'
    c += f'<text class="chart__axis" x="30" y="148">Sep 28</text><text class="chart__axis" x="{W}" y="148" text-anchor="end">Dec 11</text></svg>'
    return c


def chart_panel(tooltip=False, table=False, timed=False, unilateral=False):
    legend = ('<div class="chart__legend"><span class="chart__key"><span class="chart__swatch"></span>Session total</span>'
              '<span class="chart__key"><span class="chart__swatch chart__swatch--pr"></span>New best</span><span class="chart__key"><span class="chart__swatch chart__swatch--gap"></span>Break of 14+ days</span></div>')
    tip = '<div class="chart__tooltip chart__tooltip--end" style="right:var(--space-12);top:var(--space-4)">Dec 11: 39 reps (new best)</div>' if tooltip else ""
    plots = f'<div class="chart__plot chart__plot--wide">{chart_svg(560, focus=tooltip)}{tip}</div><div class="chart__plot chart__plot--narrow">{chart_svg(330, focus=tooltip)}{tip}</div>'
    trend = '<div class="trend-note"><p class="trend-note__text">About +1.2 reps a week (typically +0.8 to +1.6). Established: based on 13 sessions.</p><p class="trend-note__meta">From 10 sessions on, a trend is established.</p></div>'
    if table:
        return panel(sessions_table(), "Sessions")
    body = f'<div class="chart">{legend}{plots}<p class="chart__note">1 session without a total is left out.</p></div>{trend}'
    return panel(body, "Session totals")


def sessions_table(timed=False):
    rows = [("Sep 28", 5, 30, "", "First session", False), ("Nov 9", 5, 38, "+1", "New best", False), ("Nov 13", 5, 38, "+0", "", False),
            ("Nov 30", 5, 37, "−1", "After 17-day break", True), ("Dec 4", 5, 37, "+0", "", False), ("Dec 11", 5, 39, "+2", "New best", False)]
    tr = "".join(f'<tr class="data-table__row{" data-table__row--gap" if g else ""}"><th class="data-table__cell data-table__cell--date" scope="row">{d}</th><td class="data-table__cell data-table__cell--numeric">{s}</td>'
                 f'<td class="data-table__cell data-table__cell--numeric">{t}</td><td class="data-table__cell data-table__cell--numeric">{c}</td><td class="data-table__cell">{n or "<br>"}</td></tr>' for d, s, t, c, n, g in rows)
    return (f'<div style="overflow-x:auto"><table class="data-table" aria-label="Sessions"><thead><tr><th class="data-table__head" scope="col" style="width:20%">Date</th><th class="data-table__head data-table__head--numeric" scope="col" style="width:12%">Sets</th>'
            f'<th class="data-table__head data-table__head--numeric" scope="col" style="width:20%">Total reps</th><th class="data-table__head data-table__head--numeric" scope="col" style="width:16%">Change</th><th class="data-table__head" scope="col" style="width:32%">Note</th></tr></thead><tbody>{tr}</tbody></table></div>')


def exercise(state):
    meta = "Both sides · counted in reps · 13 sessions since Sep 28"
    name = "Pull-up"
    if state == "timed":
        name, meta = "Plank", "Both sides · counted in time · 8 sessions since Oct 2"
    if state == "unilateral":
        name, meta = "Pistol squat", "Per side · counted in reps · 7 sessions since Oct 20"
    ph = page_header(name, "Exercises", meta)
    grid = ('<section class="panel"><div class="stat-grid">' + stat("Best session", 39, "reps", "Dec 11") + stat("Last session", 39, "reps", "+2 vs previous", "positive")
            + stat("Days since", 9, "", "Dec 11") + stat("Typical change", "+1.2", "a week", "Established") + "</div></section>")
    if state == "timed":
        grid = ('<section class="panel"><div class="stat-grid">' + stat("Best session", "3:10", "", "Dec 1") + stat("Last session", "3:10", "", "+0:10 vs previous", "positive")
                + stat("Days since", 19, "", "Dec 1") + stat("Typical change", "+0:08", "a week", "Tentative") + "</div></section>")
    if state == "trend-not-shown":
        grid = ('<section class="panel"><div class="stat-grid">' + stat("Best session", 31, "reps", "Dec 9") + stat("Last session", 31, "reps", "−1 vs previous", "negative")
                + stat("Days since", 11, "", "Dec 9") + stat("Typical change", "Not enough data", "", "Needs 6 sessions over 3 weeks") + "</div></section>")
    chart = chart_panel(tooltip=state == "dot-tooltip", table=state == "table-view")
    if state == "trend-not-shown":
        chart = panel('<div class="trend-note"><p class="trend-note__text">Trend appears after 6 sessions over 3 weeks (you have 4).</p></div>', "Session totals")
    if state == "unilateral":
        chart = chart.replace("Session total</span>", "Session total (both sides)</span>")
    sessions = panel(sessions_table(), "Sessions") if state != "table-view" else ""
    nxt = panel(stat("Target", 40, "reps in 5 sets") + '<p class="trend-note__text">Last time 39. One more rep than that.</p>' + target_sets([9, 8, 8, 8, 7]), "Next time", mod="rail")
    brk = panel('<p class="trend-note__text">After 17 days off pull-ups, you dropped below your previous total: 38 → 37.</p><p class="trend-note__meta">1 long break so far; too few to see a pattern.</p>', "Breaks", mod="rail")
    bh = ""
    if state == "no-sessions":
        ph = page_header(name, "Exercises", "Both sides · counted in reps", actions=btn("Edit", "secondary", extra=f' aria-label="Edit {name}"'))
        return shell(ph + panel(empty_state("No sessions yet", btn("Log it now", "primary", "large"))), active="exercises")
    if state == "loading-title":
        return shell(page_header("Exercise progress", "Exercises") + panel(skeleton_lines(2, True)) + panel(skeleton_lines(3, True), "Session totals"), active="exercises")
    if state == "loading":
        return shell(page_header(name, "Exercises", meta) + panel(skeleton_lines(2)) + panel(skeleton_lines(3, True), "Session totals"), panel(skeleton_lines(3), "Next time", mod="rail"), active="exercises")
    if state == "error":
        return shell(page_header("Exercise progress", "Exercises") + panel(error_state()), active="exercises")
    if state == "offline-cached":
        bh = banner("offline0")
    if state == "offline-uncached":
        return shell(page_header("Exercise progress", "Exercises") + panel(error_state(OFFLINE_UNCACHED, offline=True)), active="exercises", banner_html=banner("offline0"))
    pill = ('<div class="action-bar action-bar--above-tabbar"><div class="action-bar__secondary">'
            + btn("Show as table" if state != "table-view" else "Show as chart", "secondary", "large", icon="table" if state != "table-view" else "chart")
            + btn(f"Edit", "secondary", "large", icon="edit", extra=f' aria-label="Edit {name}"') + "</div></div>")
    return shell(ph + pill + grid + chart + sessions, nxt + brk, active="exercises", banner_html=bh)


# ---------------------------------------------------------------- Settings, Security, Data
def appearance(selected_theme="System", selected_accent="Classic"):
    radios = "".join(f'<label class="appearance__radio"><input class="appearance__input" type="radio" name="theme"{" checked=" + chr(34) + "true" + chr(34) if t == selected_theme else ""}><span class="appearance__control"></span>{t}</label>'
                     for t in ["System", "Light", "Dark"])
    tiles = ""
    for preset, label in [("classic", "Classic"), ("contrast", "Contrast"), ("ember", "Ember")]:
        sel = label == selected_accent
        tiles += (f'<button class="appearance__tile{" appearance__tile--selected" if sel else ""}" type="button" role="radio" aria-checked="{"true" if sel else "false"}">'
                  f'<span class="appearance__frame"><span class="appearance__preview" data-theme="{{{{ preset_{preset} }}}}"><span class="appearance__header" style="display:block"></span>'
                  f'<span class="appearance__island"><span class="appearance__line"></span><span class="appearance__line" style="width:50%"></span><span class="appearance__bar"></span></span></span></span>'
                  f'<span class="appearance__label">{label}</span></button>')
    return ('<div class="appearance"><fieldset class="appearance__section"><legend class="appearance__legend">Theme</legend><div class="appearance__radios" role="radiogroup">' + radios + '</div></fieldset>'
            '<fieldset class="appearance__section"><legend class="appearance__legend">Accent</legend><div class="appearance__tiles" role="radiogroup">' + tiles + '</div></fieldset></div>')


def settings(state):
    links = f'<div style="display:flex;flex-direction:column;align-items:flex-end;gap:var(--space-2)">{link("Sessions and API tokens")}{link("Download your data")}</div>'
    ph = page_header("Settings", actions=links)
    msg = ""
    if state == "saved":
        msg = form_message("Saved.", "success")
    if state == "save-refused":
        msg = form_message("This value isn't valid.")
    prof = panel(msg + field("Time zone", text_input("Europe/Moscow", "text", "tz"), fid="tz")
                 + segmented("Units", ["Metric (kg)", "Imperial (lb)"], "Metric (kg)") + field("Language", select(["English (US)"], "lg"), fid="lg"), "Profile")
    app = panel(appearance())
    pmsg = form_message("Password changed. Your other devices have been logged out.", "success") if state == "password-changed" else ""
    mism = state == "password-mismatch"
    pw = panel(pmsg + field("Current password", text_input("", "password", "cp"), fid="cp")
               + field("New password", text_input("", "password", "np"), "At least 12 characters. A short sentence works well.", fid="np")
               + field("Confirm new password", text_input("", "password", "cf", invalid=mism), error="The new passwords don't match." if mism else "", fid="cf"),
               "Change password", footer=btn("Change password", "primary"))
    bh = ""
    if state == "loading":
        return shell(ph + panel(skeleton_lines(3), "Profile") + panel(skeleton_lines(2)), active="settings")
    if state == "error":
        return shell(ph + panel(error_state(), "Profile") + app + pw, active="settings")
    if state == "offline-cached":
        bh = banner("offline0")
    if state == "offline-uncached":
        return shell(ph + panel(error_state(OFFLINE_UNCACHED, offline=True), "Profile") + app, active="settings", banner_html=banner("offline0"))
    return shell(ph + prof + app + pw, active="settings", banner_html=bh)


def security(state):
    ph = page_header("Security", "Settings")
    ua = "Unknown browser" if state == "unknown-browser" else "Chrome on macOS"
    sess = ('<ul class="token-list">'
            f'<li class="token-list__item"><span class="token-list__text"><span class="token-list__title"><span class="token-list__name">{ua}</span>{badge("This device")}</span><span class="token-list__detail">Last seen Dec 20, 9:30 AM</span></span>{btn("Log out", "secondary", "small")}</li>'
            f'<li class="token-list__item"><span class="token-list__text"><span class="token-list__name">Safari on iPhone</span><span class="token-list__detail">Last seen Dec 19, 6:42 PM</span></span>{btn("Log out", "secondary", "small")}</li></ul>')
    tokens = []
    if state in ("token-created", "token-copied"):
        cp = btn("Copied" if state == "token-copied" else "Copy", "secondary", "small", icon="check" if state == "token-copied" else "copy")
        tokens.append(f'<li class="token-list__item"><span class="token-list__text"><span class="token-list__title"><span class="token-list__name">Home Assistant</span>{badge("New token")}</span>'
                      f'<span class="token-list__detail">Copy it now. You won\'t see it again.</span><span class="token-list__secret">wtr_8f2c1e9a0b7d4c3e5a61f02b{cp}</span></span></li>')
    if state != "no-tokens":
        tokens.append(f'<li class="token-list__item"><span class="token-list__text"><span class="token-list__name" id="tk1">Backup script</span><span class="token-list__detail">Scopes: read · wtr_4b1c…</span><span class="token-list__detail">Last used Dec 18, 3:00 AM</span></span>'
                      f'<button class="token-list__action button button--secondary button--small" type="button" aria-describedby="tk1">Revoke</button></li>')
    if state == "revoked-expired":
        tokens.append(f'<li class="token-list__item"><span class="token-list__text"><span class="token-list__title"><span class="token-list__name">Old phone</span>{badge("Revoked")}</span><span class="token-list__detail">Scopes: read, write · wtr_9e0a…</span><span class="token-list__detail">Never used</span></span></li>')
        tokens.append(f'<li class="token-list__item"><span class="token-list__text"><span class="token-list__title"><span class="token-list__name">CI import</span>{badge("Expired")}</span><span class="token-list__detail">Scopes: write · wtr_77c2…</span><span class="token-list__detail">Last used Nov 2, 4:10 PM</span></span></li>')
    tl = f'<ul class="token-list">{"".join(tokens)}</ul>' if tokens else '<p class="token-list__empty">No API tokens yet.</p>'
    form = ('<div style="display:flex;flex-direction:column;gap:var(--space-16);padding-top:var(--space-12)">' + field("Name", text_input("", "text", "tn"), fid="tn")
            + '<fieldset class="checkbox-group"><legend class="checkbox-group__legend">Scopes</legend><div class="checkbox-group__options">'
            + "".join(f'<label class="checkbox-group__option"><input class="checkbox-group__input" type="checkbox"{" checked=" + chr(34) + "true" + chr(34) if i == 0 else ""}>{l}</label>' for i, l in enumerate(["Read: view your training data", "Write: log and change training data", "Admin: profile, tokens and backups"]))
            + "</div></fieldset></div>")
    if state == "loading":
        return shell(ph + panel(skeleton_lines(3), "Sessions") + panel(skeleton_lines(3), "API tokens"), active="settings")
    if state == "error":
        return shell(ph + panel(error_state(), "Sessions") + panel(error_state(), "API tokens"), active="settings")
    if state == "offline-uncached":
        return shell(ph + panel(error_state(OFFLINE_UNCACHED, offline=True), "Sessions"), active="settings", banner_html=banner("offline0"))
    bh = banner("offline0") if state == "offline-cached" else ""
    return shell(ph + panel(sess, "Sessions") + panel(tl + form, "API tokens", footer=btn("Create token", "primary")), active="settings", banner_html=bh)


def data_page(state="default"):
    ph = page_header("Data", "Settings")
    def dl(label, hint):
        return f'<li class="token-list__item"><span class="token-list__text"><span class="token-list__name">{label}</span><span class="token-list__detail">{hint}</span></span>{btn("", "secondary", extra=" aria-label=" + chr(34) + label + chr(34), icon="download")}</li>'
    ex = panel('<ul class="token-list">' + dl("Download all sets (CSV)", "One line per set with its date, exercise, reps, time and load, for any spreadsheet.")
               + dl("Download everything (JSON)", "Your profile, exercises, workouts and sets as stored, for scripts and other apps.") + "</ul>", "Exports")
    bk = panel('<ul class="token-list">' + dl("Download a backup (SQLite)", "The whole database, to put back with wtrain restore. It holds your password hash, so keep it safe.") + "</ul>", "Backup")
    return shell(ph + ex + bk, active="settings")


def not_found():
    return shell(page_header("Page not found") + panel(empty_state("There's nothing at this address.", btn("Go to Today", "primary", href="#"))), active="")


# ---------------------------------------------------------------- Login, Setup
def login(state):
    msg = ""
    busy = state == "submitting"
    if state == "invalid-credentials":
        msg = form_message("That username and password don't match.")
    if state == "throttled":
        msg = form_message("Too many attempts. Try again in 42 seconds.")
    if state == "offline":
        msg = form_message("You're offline. Connect to the internet to log in.")
    show = state == "password-shown"
    pw = (f'<div class="login__password">{text_input("correct horse battery" if show else "correct horse", "text" if show else "password", "pw", disabled=busy)}'
          f'{btn("Hide" if show else "Show", "ghost", "small", extra=" aria-pressed=" + chr(34) + ("true" if show else "false") + chr(34))}</div>')
    submit = busy_btn("Log in", "primary", "large") if busy else btn("Log in", "primary", "large", block=True, extra=' disabled="true"' if state == "offline" else "")
    if busy:
        submit = submit.replace('class="button button--primary button--large button--busy"', 'class="button button--primary button--large button--busy button--block"')
    form = (msg + field("Username", text_input("owner", "text", "un", disabled=busy), fid="un") + field("Password", pw, fid="pw") + submit)
    return plain(f'<div class="login__panel"><span class="login__brand">WTrain</span><h1 class="login__title">Log in to WTrain</h1><form class="login__form">{form}</form></div>')


def setup(state):
    if state.startswith("step1"):
        mism = state == "step1-mismatch"; wrong = state == "step1-wrong-current"
        form = (field("Current password", text_input("", "password", "cp", invalid=wrong), error="That isn't your current password." if wrong else "", fid="cp")
                + field("New password", text_input("", "password", "np"), "At least 12 characters. A short sentence works well.", fid="np")
                + field("Confirm new password", text_input("", "password", "cf", invalid=mism), error="The new passwords don't match." if mism else "", fid="cf")
                + btn("Continue", "primary", "large", block=True))
        return plain(f'<div class="login__panel"><span class="login__brand">WTrain</span><p class="login__meta">Step 1 of 2</p><h1 class="login__title">Choose your own password</h1><form class="login__form">{form}</form></div>')
    tz_val, pop = "Europe/Moscow", ""
    if state == "step2-zone-search":
        tz_val = "Europe/M"
        pop = ('<div class="select-input__content" role="listbox">' + "".join(f'<div class="select-input__option" role="option"{" data-state=" + chr(34) + "checked" + chr(34) if i == 0 else ""}>{z}{ic("check") if i == 0 else ""}</div>'
                                                                       for i, z in enumerate(["Europe/Madrid", "Europe/Malta", "Europe/Minsk", "Europe/Monaco", "Europe/Moscow"])) + "</div>")
    if state == "step2-no-zone-match":
        tz_val = "Atlantis"; pop = '<div class="select-input__content"><p class="select-input__empty">No time zone matches.</p></div>'
    tz = f'<div class="select-input"><input class="select-input__input{" is-focus" if pop else ""}" id="tz" role="combobox" aria-expanded="{"true" if pop else "false"}" value="{tz_val}"><span class="select-input__chevron">{ic("search")}</span>{pop}</div>'
    form = (field("Time zone", tz, "Workouts are dated in this time zone. You can change it per workout later.", fid="tz")
            + segmented("Units", ["Metric (kg)", "Imperial (lb)"], "Metric (kg)") + btn("Start using WTrain", "primary", "large", block=True))
    return plain(f'<div class="login__panel"><span class="login__brand">WTrain</span><p class="login__meta">Step 2 of 2</p><h1 class="login__title">Where and how you train</h1><form class="login__form">{form}</form></div>')


# ---------------------------------------------------------------- dispatcher
def render(entry_id):
    route, state = entry_id.split("--", 1)
    if route == "today": return today(state)
    if route == "log": return log(state)
    if route == "workout": return workout(state)
    if route == "history": return history(state)
    if route == "exercises": return exercises(state)
    if route == "exercise-new": return exercise_form("new", state)
    if route == "exercise-edit": return exercise_form("edit", state)
    if route == "exercise": return exercise(state)
    if route == "settings": return settings(state)
    if route == "security": return security(state)
    if route == "data": return data_page(state)
    if route == "not-found": return not_found()
    if route == "login": return login(state)
    if route == "setup": return setup(state)
    raise KeyError(entry_id)
