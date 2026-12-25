#!/usr/bin/env python3
"""Render the static mockups from tools/reference/expected/reference.json.

Every number on a mockup comes from the reference implementation, so the mockups cannot drift from
03-analytics.md. Output: dashboard.html, exercise-progress.html, log-session.html next to this file.
Query parameter ?theme=dark switches the theme. log-session-offline.html is the log screen with the connection down.
"""
from __future__ import annotations

import datetime as dt
import html
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
REF = json.loads((HERE.parents[1] / "tools/reference/expected/reference.json").read_text(encoding="utf-8"))
COPY = json.loads((HERE.parents[1] / "internal/i18n/translation/en-US.json").read_text(encoding="utf-8"))
ANA = REF["analytics"]
EX = ANA["exercises"]
AS_OF = dt.date.fromisoformat(ANA["as_of_local"][:10])


def d(iso: str) -> dt.date:
    return dt.date.fromisoformat(iso)


def short_date(day: dt.date) -> str:
    return f"{day:%b} {day.day}"  # not %-d, which Windows rejects


def short(iso: str) -> str:
    return short_date(d(iso))


def t(key: str, n: int | None = None, **params: object) -> str:
    """The app's own string for a key; `n` picks a plural form as vue-i18n does."""
    text = COPY
    for part in key.split("."):
        text = text[part]
    forms = [form.strip() for form in text.split(" | ")]
    if len(forms) > 1:
        assert n is not None, f"{key} has plural forms"
        text = forms[min(n, 2)] if len(forms) == 3 else forms[n != 1]
    return html.escape(text.format(**({"n": n} | params)), quote=False)


def value(v: int, measure: str) -> str:
    """A session value with its unit, as `formatValue` in the app renders it (05, "Measure")."""
    return f"{v // 60}:{v % 60:02d}" if measure == "time" else f"{v} reps"


def signed(x: float, nd: int = 1) -> str:
    return (f"+{x:.{nd}f}" if x >= 0 else f"−{abs(x):.{nd}f}") if nd else (f"+{x}" if x >= 0 else f"−{abs(x)}")


# Drawn for WTrain to DTF's metrics: 2 px strokes with round ends, ink from 2 or 3 to 21 or 22 on a 24 px grid.
# The tab bar has its own set, as in DTF: names in -thin, the same stroke on a 28 px grid, ink from 3.7 to 24.3.
ICONS = {
    "today": '<path d="M4 10.7a2.5 2.5 0 0 1 .9-1.9l5.5-4.4a2.5 2.5 0 0 1 3.2 0l5.5 4.4a2.5 2.5 0 0 1 .9 1.9v6.8a2.5 2.5 0 0 1-2.5 2.5h-11A2.5 2.5 0 0 1 4 17.5z"/><path d="M9.4 20v-4.6a1.8 1.8 0 0 1 1.8-1.8h1.6a1.8 1.8 0 0 1 1.8 1.8V20"/>',
    "history": '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3.5 1.5"/>',
    "exercises": '<path stroke-width="3" d="M7.5 6.5v11M16.5 6.5v11M3.5 10v4M20.5 10v4"/><path d="M8 12h8"/>',
    "settings": '<path d="M10 4.4A2.2 2.2 0 0 1 14 4.4A3.3 3.3 0 0 0 17.6 6.4A2.2 2.2 0 0 1 19.6 10A3.3 3.3 0 0 0 19.6 14A2.2 2.2 0 0 1 17.6 17.6A3.3 3.3 0 0 0 14 19.6A2.2 2.2 0 0 1 10 19.6A3.3 3.3 0 0 0 6.4 17.6A2.2 2.2 0 0 1 4.4 14A3.3 3.3 0 0 0 4.4 10A2.2 2.2 0 0 1 6.4 6.4A3.3 3.3 0 0 0 10 4.4z"/><circle cx="12" cy="12" r="3"/>',
    "clock": '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3.5 1.5"/>',
    "today-thin": '<path d="M4.7 12.3a3 3 0 0 1 1.1-2.3l6.3-5a3 3 0 0 1 3.8 0l6.3 5a3 3 0 0 1 1.1 2.3v8a3 3 0 0 1-3 3H7.7a3 3 0 0 1-3-3z"/><path d="M11 23.3V18a2 2 0 0 1 2-2h2a2 2 0 0 1 2 2v5.3"/>',
    "history-thin": '<circle cx="14" cy="14" r="9.3"/><path d="M14 8.8V14l3.7 1.6"/>',
    "exercises-thin": '<path d="M4.7 11v6M23.3 11v6M11.4 14h5.2"/><rect x="7.6" y="5.2" width="3.8" height="17.6" rx="1.9"/><rect x="16.6" y="5.2" width="3.8" height="17.6" rx="1.9"/>',
    "settings-thin": '<path d="M11.8 6.2A2.3 2.3 0 0 1 16.2 6.2A3.2 3.2 0 0 0 19.7 8.2A2.3 2.3 0 0 1 21.8 12A3.2 3.2 0 0 0 21.8 16A2.3 2.3 0 0 1 19.7 19.8A3.2 3.2 0 0 0 16.2 21.8A2.3 2.3 0 0 1 11.8 21.8A3.2 3.2 0 0 0 8.3 19.8A2.3 2.3 0 0 1 6.2 16A3.2 3.2 0 0 0 6.2 12A2.3 2.3 0 0 1 8.3 8.2A3.2 3.2 0 0 0 11.8 6.2z"/><circle cx="14" cy="14" r="3"/>',
    "trophy": '<path d="M7 3h10v7a5 5 0 0 1-10 0zM7 6H3v1.5A3.5 3.5 0 0 0 7 11M17 6h4v1.5A3.5 3.5 0 0 1 17 11M12 15v3M8 21a3 3 0 0 1 3-3h2a3 3 0 0 1 3 3z"/>',
    "trend-flat": '<path d="M4 12h16M13 5l7 7-7 7"/>',
    "trend-down": '<path d="m4 6 6 6 3.5-3.5L20 16.5M20 10.5v6h-6"/>',
    "now": '<circle cx="12" cy="12" r="9" fill="currentColor" stroke="none"/><circle cx="12" cy="12" r="4" fill="var(--wt-accent-ink)" stroke="none"/>',
    "upcoming": '<circle cx="12" cy="12" r="9" fill="currentColor" stroke="none"/><circle cx="12" cy="12" r="8.5" stroke="var(--wt-field-line)" stroke-width="1"/>',
    "minus": '<path d="M5 12h14"/>',
    "plus": '<path d="M5 12h14M12 5v14"/>',
    "tick": '<path d="m4 12.5 5 5L20 7"/>',
    # Filled: a disc in the icon's colour with its sign cut out in the colour of a label on a fill.
    "saved": '<circle cx="12" cy="12" r="10" fill="currentColor" stroke="none"/><path d="m8 12.3 2.7 2.7L16 9.5" stroke="var(--wt-accent-ink)"/>',
    "attention": '<circle cx="12" cy="12" r="10" fill="currentColor" stroke="none"/><path d="M12 7v5.5M12 16.5v.01" stroke="var(--wt-accent-ink)"/>',
}


def icon(name: str, cls: str) -> str:
    grid = 28 if name.endswith("-thin") else 24
    return (f'<svg class="{cls}" viewBox="0 0 {grid} {grid}" fill="none" stroke="currentColor" stroke-width="2" '
            f'stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">{ICONS[name]}</svg>')


def page(title: str, body: str, active: str = "today", focused: bool = False) -> str:
    """A page in the app's frame; the focused layout has no navigation."""
    links = "".join(
        f'<a class="nav-bar__item{" nav-bar__item--active" if k == active else ""}" href="#"'
        f'{" aria-current=page" if k == active else ""}>{icon(f"{k}-thin", "nav-bar__icon nav-bar__icon--thin")}{icon(k, "nav-bar__icon")}<span class="nav-bar__label">{t(f"nav.{k}")}</span></a>'
        for k in ("today", "history", "exercises", "settings"))
    nav = "" if focused else f'<nav class="nav-bar" aria-label="{t("nav.label")}"><div class="nav-bar__bar">{links}</div></nav>'
    return f"""<!DOCTYPE html>
<html lang="en" data-theme="light">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{t("app.document_title", page=title)} mockup</title>
<link rel="stylesheet" href="dist/app.css">
<script>
  const q = new URLSearchParams(location.search);
  document.documentElement.dataset.theme = q.get("theme") === "dark" ? "dark" : "light";
</script>
</head>
<body>
<!-- Generated by docs/mockups/build_mockups.py from tools/reference/expected/reference.json. Do not edit. -->
<div class="app-shell">
<header class="app-shell__header{" app-shell__header--focused" if focused else ""}"><span class="app-shell__brand">{t("app.name")}</span></header>
<div class="app-shell__body">
{nav}
<main class="app-shell__main{" app-shell__main--focused" if focused else ""}" id="main">
{body}
</main>
</div>
</div>
</body>
</html>
"""


# ---------- charts ----------

def progress_chart(key: str, width: int, height: int, variant: str) -> str:
    e = EX[key]
    dates = [d(x) for x in e["dates"]]
    vals = e["values"]
    prs = {p["date"] for p in e["pr_events"] if not p["first_session"]}
    ml, mr, mt, mb = 34, 40, 14, 28
    pw, ph = width - ml - mr, height - mt - mb
    lo = 5 * (min(vals) // 5)
    hi = 5 * (-(-max(vals) // 5))
    x0, x1 = dates[0], dates[-1]
    span = (x1 - x0).days
    X = lambda day: ml + pw * (day - x0).days / span
    Y = lambda v: mt + ph * (hi - v) / (hi - lo)
    out = [f'<svg class="chart__svg chart__svg--{variant}" viewBox="0 0 {width} {height}" role="img" '
           f'aria-labelledby="chart-title-{variant}">'
           f'<title id="chart-title-{variant}">{e["name"]} session totals from {short(e["dates"][0])} to {short(e["dates"][-1])}: '
           f'{vals[0]} to {vals[-1]} reps over {e["sessions"]} sessions</title>']
    for g in e["long_gaps"]:
        gx0, gx1 = X(d(g["from"])), X(d(g["to"]))
        out.append(f'<rect class="chart__gap" x="{gx0:.1f}" y="{mt}" width="{gx1 - gx0:.1f}" height="{ph}" rx="4"/>')
    for t in range(int(lo), int(hi) + 1, 5):
        out.append(f'<line class="chart__grid" x1="{ml}" x2="{ml + pw}" y1="{Y(t):.1f}" y2="{Y(t):.1f}"/>')
        out.append(f'<text class="chart__axis" x="{ml - 8}" y="{Y(t) + 4:.1f}" text-anchor="end">{t}</text>')
    month = dt.date(x0.year, x0.month, 1)
    ticks = [x0]
    while True:
        month = dt.date(month.year + (month.month == 12), month.month % 12 + 1, 1)
        if month > x1:
            break
        ticks.append(month)
    if len(ticks) > 1 and (ticks[1] - ticks[0]).days < 10:
        ticks.pop(0)  # the first session sits too close to the next month tick for both labels
    for tick in ticks:
        out.append(f'<text class="chart__axis" x="{X(tick):.1f}" y="{height - 6}" text-anchor="middle">{short_date(tick)}</text>')
    pts = " ".join(f"{X(a):.1f},{Y(v):.1f}" for a, v in zip(dates, vals))
    out.append(f'<polyline class="chart__line" points="{pts}"/>')
    for a, v in zip(dates, vals):
        pr = a.isoformat() in prs
        out.append(f'<circle class="chart__dot{" chart__dot--pr" if pr else ""}" cx="{X(a):.1f}" cy="{Y(v):.1f}" r="{5 if pr else 4}">'
                   f'<title>{short_date(a)}: {v} reps{" (new best)" if pr else ""}</title></circle>')
    out.append(f'<text class="chart__label" x="{X(dates[-1]) + 10:.1f}" y="{Y(vals[-1]) + 5:.1f}">{vals[-1]}</text>')
    out.append("</svg>")
    return "".join(out)


def week_bars(width: int, height: int, variant: str, label_every: int) -> str:
    weeks = [(w["week"], w) for w in ANA["dashboard_weekly"]]  # Dashboard.weekly: 12 ISO weeks
    ml, mr, mt, mb = 26, 8, 10, 26
    pw, ph = width - ml - mr, height - mt - mb
    hi = max(v["workouts"] for _, v in weeks) + 1
    slot = pw / len(weeks)
    bw = min(24, slot * 0.6)
    Y = lambda v: mt + ph * (hi - v) / hi
    out = [f'<svg class="week-bars__svg week-bars__svg--{variant}" viewBox="0 0 {width} {height}" role="img" aria-labelledby="wk-{variant}">'
           f'<title id="wk-{variant}">Workouts per week for the last {len(weeks)} weeks: '
           + ", ".join(f'{k} {v["workouts"]}' for k, v in weeks) + "</title>"]
    for t in range(0, hi + 1):
        out.append(f'<line class="week-bars__grid" x1="{ml}" x2="{ml + pw}" y1="{Y(t):.1f}" y2="{Y(t):.1f}"/>')
        out.append(f'<text class="week-bars__axis" x="{ml - 8}" y="{Y(t) + 4:.1f}" text-anchor="end">{t}</text>')
    for i, (k, v) in enumerate(weeks):
        complete = v["complete"]
        cx = ml + slot * (i + 0.5)
        if v["workouts"] == 0:
            if i % label_every == label_every - 1:
                out.append(f'<text class="week-bars__axis" x="{cx:.1f}" y="{height - 6}" text-anchor="middle">{short(v["monday"])}</text>')
            continue
        x, y, h = cx - bw / 2, Y(v["workouts"]), Y(0) - Y(v["workouts"])
        r = min(4, h)
        path = (f"M{x:.1f},{Y(0):.1f} V{y + r:.1f} Q{x:.1f},{y:.1f} {x + r:.1f},{y:.1f} H{x + bw - r:.1f} "
                f"Q{x + bw:.1f},{y:.1f} {x + bw:.1f},{y + r:.1f} V{Y(0):.1f} Z")
        cls = "week-bars__bar" + ("" if complete else " week-bars__bar--incomplete")
        out.append(f'<path class="{cls}" d="{path}"><title>Week of {short(v["monday"])}: {v["workouts"]} workouts'
                   f'{"" if complete else " so far"}</title></path>')
        if i % label_every == label_every - 1:
            out.append(f'<text class="week-bars__axis" x="{cx:.1f}" y="{height - 6}" text-anchor="middle">{short(v["monday"])}</text>')
    out.append("</svg>")
    return "".join(out)


# ---------- screens ----------

REASON_KEYS = {
    "last total + 1": "ns.reason.last_plus_one",
    "last total + 5 s": "ns.reason.last_plus_one_time",
    "best of the last 3 sessions": "ns.reason.best_of_last3",
    "re-entry after a long gap: repeat the last total": "ns.reason.reentry",
}


def target_sets(per_set: list[int]) -> str:
    cells = "".join(f'<li class="target-sets__set"><span class="target-sets__index">{t("target_sets.set", n=i)}</span>'
                    f'<span class="target-sets__reps">{reps}</span></li>' for i, reps in enumerate(per_set, 1))
    return f'<ol class="target-sets" aria-label="{t("target_sets.label")}">{cells}</ol>'


def insight(kind: str, name: str, headline: str, detail: str = "") -> str:
    line = f'<span class="insight-list__detail">{detail}</span>' if detail else ""
    return (f'<li class="insight-list__item{kind}">{icon(name, "insight-list__icon")}<span class="insight-list__text">'
            f'<a class="insight-list__headline" href="#">{headline}</a>{line}</span></li>')


def dashboard() -> str:
    ns = ANA["next_session"]
    since = ""
    for row in ns["ranking"]:
        e = EX[row["exercise"]]
        last = {"date": short(e["last"]["date"]), "value": value(e["last"]["value"], e["measure"]).removesuffix(" reps")}
        badge = f' <span class="badge badge--neutral">{t("today.next_badge")}</span>' if row["exercise"] == ns["exercise"] else ""
        days = row["days_since_last"]
        since += (f'<li class="since-list__item"><span><span class="since-list__name">{e["name"]}</span>{badge}'
                  f'<span class="since-list__last">{t("today.since_last_time" if e["measure"] == "time" else "today.since_last", **last)}</span></span>'
                  f'<span class="since-list__days">{days}<span class="since-list__days-unit">{t("today.since_days", days)}</span></span></li>')
    cards = {i["kind"]: i["params"] for i in ANA["dashboard"]["insights"]}
    insights = ""
    if "new_pr" in cards:
        items = cards["new_pr"]["items"]
        detail = ", ".join(t("insight.new_pr.item", exercise=i["exercise"], local_date=short(i["local_date"]),
                             value=value(i["value"], EX[i["exercise_id"]]["measure"]).removesuffix(" reps")) for i in items)
        insights += insight(" insight-list__item--pr", "trophy", t("insight.new_pr.headline", len(items), count=len(items)), detail)
    if "plateau" in cards:
        insights += insight("", "trend-flat", t("insight.plateau.headline", exercise=cards["plateau"]["exercise"]))
    c = ANA["consistency"]
    gap = c["longest_gap_between_workouts"]
    down = c["last4_per_week"] < c["prev4_per_week"]
    insights += insight(" insight-list__item--trend-down" if down else "", "trend-down" if down else "trend-flat",
                        t(f"insight.consistency.headline_{'down' if down else 'up'}", last4_per_week=f'{c["last4_per_week"]:.1f}',
                          prev4_per_week=f'{c["prev4_per_week"]:.1f}'),
                        t("insight.consistency.detail", longest_gap_days=gap["days"], longest_gap_from=short(gap["from"]),
                          longest_gap_to=short(gap["to"])))
    this_week = ANA["dashboard_weekly"][-1]["workouts"]
    body = f"""
<div class="app-shell__columns">
  <div class="app-shell__column--wide">
    <header class="page-header">
      <div>
        <p class="page-header__eyebrow">{AS_OF:%A, %B} {AS_OF.day}</p>
        <h1 class="page-header__title">{t("today.title")}</h1>
      </div>
    </header>
    <section class="panel panel--hero panel--joined" aria-labelledby="next-title">
      <div class="panel__header">
        <h2 class="panel__title" id="next-title">{t("today.next_title", name=ns["name"])}</h2>
        <span class="panel__meta">{t("today.days_since_meta", ns["days_since_last"], days=ns["days_since_last"])}</span>
      </div>
      <div class="stat stat--hero">
        <span class="stat__label">{t("today.target_label")}</span>
        <span class="stat__value">{ns["total"]}<span class="stat__unit">{t("today.target_unit", sets=ns["sets"])}</span></span>
        <span class="stat__delta">{t(REASON_KEYS[ns["reason"]], last=ns["last_value"])}</span>
      </div>
      {target_sets(ns["per_set"])}
      <div class="panel__footer">
        <a class="button button--primary button--large" href="log-session.html">{t("today.start", name=ns["name"].lower())}</a>
        <a class="button button--secondary button--large" href="#">{t("today.choose_another")}</a>
      </div>
    </section>
    <section class="panel" aria-labelledby="since-title">
      <div class="panel__header">
        <h2 class="panel__title" id="since-title">{t("today.since_title")}</h2>
        <a class="panel__link" href="exercise-progress.html">{t("today.all_exercises")}</a>
      </div>
      <ul class="since-list">{since}</ul>
    </section>
  </div>
  <div class="app-shell__column--narrow">
    <section class="panel panel--aside" aria-labelledby="insights-title">
      <div class="panel__header"><h2 class="panel__title" id="insights-title">{t("today.changed_title")}</h2></div>
      <ul class="insight-list">{insights}</ul>
    </section>
    <section class="panel panel--aside" aria-labelledby="weeks-title">
      <div class="panel__header"><h2 class="panel__title" id="weeks-title">{t("today.weekly_title")}</h2><a class="panel__link" href="#">{t("today.show_table")}</a></div>
      <div class="week-bars">
        {week_bars(268, 150, "narrow", 4)}
        {week_bars(358, 170, "wide", 2)}
        <p class="week-bars__note">{t("today.weekly_note", n=this_week)}</p>
      </div>
    </section>
  </div>
</div>"""
    return page(t("today.title"), body)


def progress() -> str:
    key = "pull-up"
    e = EX[key]
    trend = e["trend"]
    lvp = e["last_vs_previous"]
    nt = e["next_target"]
    gap_lines = []
    for g in e["long_gaps"]:
        verb = "matched your previous total" if g["delta"] == 0 else ("beat your previous total" if g["delta"] > 0 else "dropped below your previous total")
        gap_lines.append(f"After {g['days']} days off {e['name'].lower()}s, you {verb}: {g['value_before']} → {g['value_after']}.")
    ge = ANA["gap_effect"]
    if ge["aggregate_shown"]:
        gap_lines.append(f"After long breaks your next session is typically {signed(ge['median_pct_after_long_gap'])}% "
                         f"compared with {signed(ge['median_pct_after_normal_gap'])}% otherwise.")
    else:
        gap_lines.append(f"{ge['event_count']} long breaks so far; too few to see a pattern.")
    rows = []
    prs = {p["date"] for p in e["pr_events"] if not p["first_session"]}
    gap_to = {g["to"] for g in e["long_gaps"]}
    for i, (day, v) in enumerate(zip(e["dates"], e["values"])):
        change = "" if i == 0 else signed(v - e["values"][i - 1], 0)
        note = "New best" if day in prs else ("First session" if i == 0 else "")
        if day in gap_to:
            note = (note + " · " if note else "") + f"After {e['gaps_days'][i - 1]}-day break"
        rows.append(f'<tr class="data-table__row{" data-table__row--gap" if day in gap_to else ""}">'
                    f'<td class="data-table__cell data-table__cell--date">{short(day)}</td><td class="data-table__cell data-table__cell--numeric">{e["work_sets"][i]}</td>'
                    f'<td class="data-table__cell data-table__cell--numeric">{v}</td><td class="data-table__cell data-table__cell--numeric">{change}</td>'
                    f'<td class="data-table__cell">{note}</td></tr>')
    body = f"""
<header class="page-header">
  <div>
    <p class="page-header__eyebrow">Exercises</p>
    <h1 class="page-header__title">{e["name"]}</h1>
    <p class="page-header__meta">Both sides · counted in reps · {e["sessions"]} sessions since {short(e["dates"][0])}</p>
  </div>
  <div class="page-header__actions"><a class="button button--secondary" href="#">Edit</a></div>
</header>
<div class="stat-grid">
  <div class="stat"><span class="stat__label">Best session</span><span class="stat__value">{e["current_pr"]["value"]}<span class="stat__unit">reps</span></span><span class="stat__delta">{short(e["current_pr"]["date"])}</span></div>
  <div class="stat"><span class="stat__label">Last session</span><span class="stat__value">{lvp["last"]}<span class="stat__unit">reps</span></span><span class="stat__delta stat__delta--positive">{signed(lvp["delta"], 0)} vs previous</span></div>
  <div class="stat"><span class="stat__label">Days since</span><span class="stat__value">{e["days_since_last"]}</span><span class="stat__delta">{short(e["last"]["date"])}</span></div>
  <div class="stat"><span class="stat__label">Typical change</span><span class="stat__value">{signed(trend["slope_per_week"])}<span class="stat__unit">a week</span></span><span class="stat__delta">{trend["reliability"].capitalize()}</span></div>
</div>
<div class="app-shell__columns">
  <div class="app-shell__column--wide">
    <section class="panel" aria-labelledby="chart-title">
      <div class="panel__header"><h2 class="panel__title" id="chart-title">Session totals</h2><a class="panel__link" href="#sessions">Show as table</a></div>
      <figure class="chart">
        <div class="chart__legend" aria-hidden="true">
          <span class="chart__key"><span class="chart__swatch"></span>Session total</span>
          <span class="chart__key"><span class="chart__swatch chart__swatch--pr"></span>New best</span>
          <span class="chart__key"><span class="chart__swatch chart__swatch--gap"></span>Break of 14+ days</span>
        </div>
        {progress_chart(key, 340, 220, "narrow")}
        {progress_chart(key, 520, 260, "wide")}
      </figure>
      <div class="trend-note">
        <p class="trend-note__text">About {signed(trend["slope_per_week"])} reps a week (typically {signed(trend["slope_per_week_p25"])} to {signed(trend["slope_per_week_p75"])}).</p>
        <p class="trend-note__meta"><span class="badge badge--{trend["reliability"]}">{trend["reliability"].capitalize()}</span>Based on {e["sessions"]} sessions.{"" if trend["reliability"] == "established" else f' Trends stay tentative until {ANA["thresholds"]["established_sessions"]} sessions.'}</p>
      </div>
    </section>
    <section class="panel" aria-labelledby="sessions-title" id="sessions">
      <div class="panel__header"><h2 class="panel__title" id="sessions-title">Sessions</h2></div>
      <table class="data-table">
        <thead><tr><th class="data-table__head" scope="col">Date</th><th class="data-table__head data-table__head--numeric" scope="col">Sets</th>
        <th class="data-table__head data-table__head--numeric" scope="col">Total reps</th><th class="data-table__head data-table__head--numeric" scope="col">Change</th>
        <th class="data-table__head" scope="col">Note</th></tr></thead>
        <tbody>{"".join(rows)}</tbody>
      </table>
    </section>
  </div>
  <div class="app-shell__column--narrow">
    <section class="panel" aria-labelledby="next-title">
      <div class="panel__header"><h2 class="panel__title" id="next-title">Next time</h2></div>
      <div class="stat"><span class="stat__label">Target</span><span class="stat__value">{nt["total"]}<span class="stat__unit">reps in {nt["sets"]} sets</span></span>
        <span class="stat__delta">{t(REASON_KEYS[nt["reason"]], last=e["values"][-1])}</span></div>
      {target_sets(nt["per_set"])}
    </section>
    <section class="panel" aria-labelledby="breaks-title">
      <div class="panel__header"><h2 class="panel__title" id="breaks-title">Breaks</h2></div>
      <ul class="insight-list">{"".join(f'<li class="insight-list__item"><span class="insight-list__text"><span class="insight-list__detail">{html.escape(x)}</span></span></li>' for x in gap_lines)}</ul>
    </section>
  </div>
</div>"""
    return page(e["name"], body, active="exercises")


def log_session(offline: bool = False) -> str:
    ns = ANA["next_session"]
    per_set = ns["per_set"]
    current = 2
    rows = ""
    for i, reps in enumerate(per_set):
        state, symbol, unit, status = " set-list__item--upcoming", "upcoming", t("log.reps_unit"), ""
        if i < current:
            state, symbol = "", "saved"
            status = f'<span class="set-list__status"><span class="visually-hidden">{t("log.status_saved")}</span></span>'
            if offline and i == current - 1:
                state, symbol = " set-list__item--pending", "clock"
                status = f'<span class="set-list__status">{t("log.status_pending")}</span>'
        elif i == current:
            state, symbol = ' set-list__item--current" aria-current="step', "now"
            status = f'<span class="set-list__status">{t("log.status_now")}</span>'
        saved = " set-list__icon--saved" if symbol == "saved" else ""
        rows += (f'<li class="set-list__item{state}">{icon(symbol, f"set-list__icon{saved}")}<span class="set-list__index">{t("log.set_index", n=i + 1)}</span>'
                 f'<span class="set-list__value">{reps}<span class="set-list__unit">{unit}</span></span>{status}</li>')
    banner = (f'<div class="connection-banner connection-banner--offline">{icon("attention", "connection-banner__icon")}<span>{t("sync.offline", 1)}</span></div>'
              if offline else "")
    tick = icon("tick", "segmented__tick")
    options = "".join(
        f'<button class="segmented__option{" segmented__option--selected" if i == 0 else ""}" type="button" role="radio" '
        f'aria-checked="{"true" if i == 0 else "false"}">{tick if i == 0 else ""}{label}</button>'
        for i, label in enumerate([t("log.rir_skip"), "0", "1", "2", "3", t("log.rir_most")]))
    n, reps = current + 1, per_set[current]
    body = f"""
{banner}<header class="page-header page-header--compact">
  <div>
    <p class="page-header__eyebrow">{t("log.eyebrow", total=ns["total"])}</p>
    <h1 class="page-header__title">{ns["name"]}</h1>
  </div>
  <div class="page-header__actions"><button class="button button--secondary button--small" type="button">{t("log.finish")}</button></div>
</header>
<div class="panel panel--joined"><ol class="set-list" aria-label="{t("log.sets")}">{rows}</ol></div>
<div class="panel">
  <div class="stepper">
    <div class="stepper__label"><span id="reps-label">{t("log.stepper_label", n=n)}</span><span class="stepper__target">{t("log.stepper_hint", total=ns["last_value"])}</span></div>
    <div class="stepper__control">
      <button class="stepper__button" type="button" aria-label="{t("log.decrement")}">{icon("minus", "stepper__icon")}</button>
      <div class="stepper__value" role="spinbutton" aria-labelledby="reps-label" aria-valuenow="{reps}" aria-valuemin="0" aria-valuemax="1000" aria-valuetext="{t("log.reps_value", reps)}" tabindex="0">{reps}<span class="stepper__unit">{t("log.reps_unit")}</span></div>
      <button class="stepper__button" type="button" aria-label="{t("log.increment")}">{icon("plus", "stepper__icon")}</button>
    </div>
  </div>
  <div class="segmented" role="radiogroup" aria-labelledby="rir-label">
    <span class="segmented__legend" id="rir-label">{t("log.rir_legend")}</span>
    <div class="segmented__options">{options}</div>
  </div>
</div>
<div class="rest-timer" role="timer" aria-live="off">
  <div><p class="rest-timer__label">{t("log.rest_label", n=current)}</p><p class="rest-timer__time">1:12</p></div>
  <div class="rest-timer__actions"><button class="rest-timer__button" type="button">{t("log.rest_add")}</button><button class="rest-timer__button" type="button">{t("log.rest_skip")}</button></div>
</div>
<div class="action-bar">
  <button class="button button--primary button--large button--block" type="button">{t("log.log_set", n=n, value=reps)}</button>
</div>"""
    return page(ns["name"], body, focused=True)


def main() -> None:
    for name, fn in (("dashboard.html", dashboard), ("exercise-progress.html", progress), ("log-session.html", log_session),
                     ("log-session-offline.html", lambda: log_session(offline=True))):
        (HERE / name).write_text(fn(), encoding="utf-8", newline="\n")
        print("wrote", name)


if __name__ == "__main__":
    main()
