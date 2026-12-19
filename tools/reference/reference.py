#!/usr/bin/env python3
"""Independent reference implementation of WTrain's analytics.

Standard library only. It reads the training history fixture tests/testdata/history/history.json
(written by make_history.py) and computes every data-derived number the spec quotes,
without sharing code with internal/.

    python3 tools/reference/reference.py            # write expected/reference.json + regenerate doc blocks
    python3 tools/reference/reference.py --check    # fail if reference.json or a doc block is stale

The Go golden tests read tools/reference/expected/reference.json. Never edit it by hand.
Definitions implemented here are normative in docs/spec/03-analytics.md.
"""
from __future__ import annotations

import datetime as dt
import json
import math
import re
import sys
import unicodedata
from collections import OrderedDict
from pathlib import Path
from zoneinfo import ZoneInfo

ROOT = Path(__file__).resolve().parents[2]
HISTORY = ROOT / "tests/testdata/history/history.json"
EXPECTED = ROOT / "tools/reference/expected/reference.json"
DOCS = [ROOT / "docs/spec/03-analytics.md", ROOT / "docs/spec/00-product.md", ROOT / "docs/spec/07-testing-strategy.md"]

# The "as of" instant of every worked example (docs/spec/assumptions.md A-06), in the profile time zone.
AS_OF_LOCAL = dt.datetime(2026, 12, 13, 12, 0, 0)

# Analytics thresholds (03-analytics.md section "Thresholds").
MIN_SESSIONS_TREND = 6
MIN_SPAN_DAYS_TREND = 21
ESTABLISHED_SESSIONS = 10
PLATEAU_WINDOW = 3
PLATEAU_MIN_SESSIONS = 4
ROTATION_MIN_ELIGIBLE = 6
LONG_GAP_DAYS = 14
GAP_EFFECT_MIN_EVENTS = 3
CONSISTENCY_WEEKS = 4
RECENT_PR_DAYS = 14
TIME_STEP_S = 5  # NS-2: a time exercise progresses by 5 s instead of 1 rep


def parse_utc(text: str) -> dt.datetime:
    return dt.datetime.fromisoformat(text.replace("Z", "+00:00"))


def name_key(name: str) -> str:
    """01-domain-model.md, "Conventions": NFKC, case folding, Unicode White_Space runs as one space, trimmed."""
    return re.sub(r"[^\S\x1c-\x1f]+", " ", unicodedata.normalize("NFKC", name).casefold()).strip(" ")


def session_value(ex: dict, sets: list[dict]):
    """M-01 over work sets: per side totals, `each` counting for both sides; seconds for time."""
    work = [x for x in sets if x["kind"] == "work"]
    if not work:
        return None
    field = "duration_ms" if ex["measure"] == "time" else "reps"
    totals = {"none": 0, "left": 0, "right": 0}
    for x in work:
        if x[field] is None:
            return None
        sides = ["left", "right"] if x["side"] == "each" else [x["side"]]
        for sd in sides:
            totals[sd] += x[field]
    value = min(totals["left"], totals["right"]) if ex["laterality"] == "unilateral" else totals["none"]
    return value // 1000 if ex["measure"] == "time" else value


def percentile_type7(sorted_vals, p):
    """Hyndman-Fan type 7: h = (n-1)p, linear interpolation between floor(h) and ceil(h)."""
    n = len(sorted_vals)
    h = (n - 1) * p
    lo = math.floor(h)
    hi = math.ceil(h)
    return sorted_vals[lo] + (h - lo) * (sorted_vals[hi] - sorted_vals[lo])


def median(vals):
    s = sorted(vals)
    n = len(s)
    if n == 0:
        return None
    return s[n // 2] if n % 2 else (s[n // 2 - 1] + s[n // 2]) / 2


def r(x, nd=3):
    return None if x is None else round(x + 0.0, nd)


def split_target(total: int, sets: int):
    base, rem = divmod(total, sets)
    return [base + 1 if i < rem else base for i in range(sets)]


def build():
    hist = json.loads(HISTORY.read_text())
    tz = ZoneInfo(hist["profile"]["time_zone"])
    catalogue = OrderedDict((e["key"], e) for e in hist["exercises"])

    workouts, sessions = [], []
    for w in hist["workouts"]:
        start = parse_utc(w["started_at"])
        local = start.astimezone(ZoneInfo(w["time_zone"]))
        workouts.append({"id": w["id"], "_local": local, "local_date": local.date().isoformat(),
                         "started_at_ms": int(start.timestamp() * 1000), "exercises": [we["exercise"] for we in w["exercises"]]})
        for we in w["exercises"]:
            ex = catalogue[we["exercise"]]
            work = [x for x in we["sets"] if x["kind"] == "work"]
            sessions.append({"exercise": we["exercise"], "workout_id": w["id"], "position": we["position"], "id": we["id"],
                             "_local": local, "started_at_ms": workouts[-1]["started_at_ms"],
                             "result": session_value(ex, we["sets"]), "sets": len(work),
                             "load_volume_g": sum((x["reps"] or 0) * x["load_g"] for x in work if x["load_g"] is not None)})
    workouts.sort(key=lambda x: (x["started_at_ms"], x["id"]))
    sessions.sort(key=lambda x: (x["started_at_ms"], x["position"], x["id"]))

    fixture = OrderedDict()
    fixture["counts"] = {"exercises": len(catalogue), "workouts": len(workouts), "workout_exercises": len(sessions),
                         "set_entries": sum(len(we["sets"]) for w in hist["workouts"] for we in w["exercises"])}
    fixture["first_local_date"] = workouts[0]["local_date"]
    fixture["last_local_date"] = workouts[-1]["local_date"]
    fixture["months"] = sorted({w["local_date"][:7] for w in workouts})

    as_of = AS_OF_LOCAL.replace(tzinfo=tz)
    by_ex = OrderedDict((k, []) for k in catalogue)
    for row in sessions:
        by_ex[row["exercise"]].append(row)

    ana = OrderedDict()
    ana["as_of_local"] = AS_OF_LOCAL.strftime("%Y-%m-%d %H:%M")
    ana["time_zone"] = hist["profile"]["time_zone"]
    ana["thresholds"] = {"min_sessions_trend": MIN_SESSIONS_TREND, "min_span_days_trend": MIN_SPAN_DAYS_TREND,
                         "established_sessions": ESTABLISHED_SESSIONS, "plateau_window": PLATEAU_WINDOW,
                         "plateau_min_sessions": PLATEAU_MIN_SESSIONS, "long_gap_days": LONG_GAP_DAYS,
                         "gap_effect_min_events": GAP_EFFECT_MIN_EVENTS, "consistency_weeks": CONSISTENCY_WEEKS,
                         "recent_pr_days": RECENT_PR_DAYS}
    exercises = OrderedDict()
    all_normal_pcts = []  # percent, so reps and seconds can be pooled across exercises
    for key, rs in by_ex.items():
        rs = [x for x in rs if x["result"] is not None]
        dates = [x["_local"].date() for x in rs]
        vals = [x["result"] for x in rs]
        n = len(rs)
        e = OrderedDict()
        e["name"] = catalogue[key]["name"]
        e["laterality"] = catalogue[key]["laterality"]
        e["measure"] = catalogue[key]["measure"]
        e["sessions"] = n
        e["values"] = vals
        e["work_sets"] = [x["sets"] for x in rs]
        e["dates"] = [d.isoformat() for d in dates]
        e["first"] = {"date": dates[0].isoformat(), "value": vals[0]}
        e["last"] = {"date": dates[-1].isoformat(), "value": vals[-1]}
        e["change_abs"] = vals[-1] - vals[0]
        e["last_vs_previous"] = {"previous": vals[-2], "last": vals[-1], "delta": vals[-1] - vals[-2],
                                 "last_is_pr": vals[-1] > max(vals[:-1]), "previous_pr": max(vals[:-1])}
        e["change_pct"] = r(100 * (vals[-1] - vals[0]) / vals[0], 1)
        e["total_all_time"] = sum(vals)
        e["days_since_last"] = (as_of.date() - dates[-1]).days
        # personal records: strictly greater than every earlier value
        prs, best = [], None
        for d, v in zip(dates, vals):
            if best is None or v > best:
                prs.append({"date": d.isoformat(), "value": v, "first_session": best is None})
                best = v
        e["pr_events"] = prs
        e["current_pr"] = {"value": best, "date": prs[-1]["date"]}
        # gaps
        gaps = [(dates[i] - dates[i - 1]).days for i in range(1, n)]
        e["gaps_days"] = gaps
        e["median_gap_days"] = median(gaps)
        e["max_gap_days"] = max(gaps)
        long_gaps, normal_deltas = [], []
        for i in range(1, n):
            delta = vals[i] - vals[i - 1]
            pct = r(100 * delta / vals[i - 1], 1)
            if gaps[i - 1] >= LONG_GAP_DAYS:
                long_gaps.append({"from": dates[i - 1].isoformat(), "to": dates[i].isoformat(), "days": gaps[i - 1],
                                  "value_before": vals[i - 1], "value_after": vals[i], "delta": delta, "delta_pct": pct})
            else:
                normal_deltas.append(delta)
                all_normal_pcts.append(pct)
        e["long_gaps"] = long_gaps
        e["median_delta_after_normal_gap"] = median(normal_deltas)
        # trend: Theil-Sen over local calendar-day index
        x = [(d - dates[0]).days for d in dates]
        span = x[-1]
        slopes = sorted((vals[j] - vals[i]) / (x[j] - x[i]) for i in range(n) for j in range(i + 1, n) if x[j] != x[i])
        trend_ok = n >= MIN_SESSIONS_TREND and span >= MIN_SPAN_DAYS_TREND
        e["span_days"] = span
        e["trend"] = {
            "shown": trend_ok,
            "reliability": "insufficient" if not trend_ok else ("established" if n >= ESTABLISHED_SESSIONS else "tentative"),
            "pairs": len(slopes),
            "slope_per_week": r(7 * median(slopes)) if trend_ok else None,
            "slope_per_week_p25": r(7 * percentile_type7(slopes, 0.25)) if trend_ok else None,
            "slope_per_week_p75": r(7 * percentile_type7(slopes, 0.75)) if trend_ok else None,
            "relative_pct_per_week": r(100 * 7 * median(slopes) / median(vals), 2) if trend_ok else None,
        }
        # plateau timeline
        timeline = []
        for k in range(n):
            if k + 1 < PLATEAU_MIN_SESSIONS:
                status = "insufficient"
            else:
                window = range(k + 1 - PLATEAU_WINDOW, k + 1)
                any_pr = any(vals[i] > max(vals[:i]) for i in window)
                status = "progressing" if any_pr else "plateau"
            timeline.append({"date": dates[k].isoformat(), "value": vals[k], "status": status})
        e["plateau_timeline"] = timeline
        e["plateau_now"] = timeline[-1]["status"]
        # next-session target for this exercise (rule NS-2)
        last3 = vals[-3:]
        step = TIME_STEP_S if catalogue[key]["measure"] == "time" else 1
        if e["days_since_last"] >= LONG_GAP_DAYS:
            target, why = vals[-1], "re-entry after a long gap: repeat the last total"
        else:
            target = max(vals[-1] + step, max(last3))
            why = "last total + 1" if target == vals[-1] + step else "best of the last 3 sessions"
        n_sets = catalogue[key]["default_sets"]
        e["next_target"] = {"total": target, "sets": n_sets, "per_set": split_target(target, n_sets), "reason": why}
        exercises[key] = e
    ana["exercises"] = exercises

    # gap effect across exercises
    events = [dict(g, exercise=k) for k, e in exercises.items() for g in e["long_gaps"]]
    ana["gap_effect"] = {
        "events": events,
        "event_count": len(events),
        "aggregate_shown": len(events) >= GAP_EFFECT_MIN_EVENTS,
        "median_pct_after_long_gap": r(median([g["delta_pct"] for g in events]), 1) if events else None,
        "median_pct_after_normal_gap": r(median(all_normal_pcts), 1),
    }

    # weekly volume and consistency (ISO weeks, local dates)
    weeks = OrderedDict()
    first_monday = workouts[0]["_local"].date() - dt.timedelta(days=workouts[0]["_local"].weekday())
    as_of_monday = as_of.date() - dt.timedelta(days=as_of.weekday())
    w = first_monday
    while w <= as_of_monday:
        iso = w.isocalendar()
        weeks[f"{iso[0]}-W{iso[1]:02d}"] = {"monday": w.isoformat(), "workouts": 0, "sets": 0, "totals": {k: 0 for k in catalogue}, "load_volume_g": 0}
        w += dt.timedelta(days=7)
    def week_of(local):
        iso = local.date().isocalendar()
        return weeks[f"{iso[0]}-W{iso[1]:02d}"]
    for w in workouts:
        week_of(w["_local"])["workouts"] += 1
    for row in sessions:
        wk = week_of(row["_local"])
        wk["sets"] += row["sets"]
        wk["totals"][row["exercise"]] += row["result"] or 0
        wk["load_volume_g"] += row["load_volume_g"]
    ana["weeks"] = weeks
    # Dashboard.weekly (04-api.md): the 12 ISO weeks ending with the as-of week, oldest first, zero-filled.
    dash = []
    for i in range(11, -1, -1):
        monday = as_of_monday - dt.timedelta(days=7 * i)
        iso = monday.isocalendar()
        key = f"{iso[0]}-W{iso[1]:02d}"
        dash.append({"week": key, "monday": monday.isoformat(),
                     "workouts": weeks[key]["workouts"] if key in weeks else 0,
                     "complete": monday + dt.timedelta(days=7) <= as_of.date()})
    ana["dashboard_weekly"] = dash
    complete = [k for k, v in weeks.items() if dt.date.fromisoformat(v["monday"]) + dt.timedelta(days=7) <= as_of.date()]
    last4 = complete[-CONSISTENCY_WEEKS:]
    prev4 = complete[-2 * CONSISTENCY_WEEKS:-CONSISTENCY_WEEKS]
    wdates = [w["_local"].date() for w in workouts]
    wgaps = [(wdates[i] - wdates[i - 1]).days for i in range(1, len(wdates))]
    ana["consistency"] = {
        "total_workouts": len(workouts),
        "complete_weeks": len(complete),
        "last4_weeks": last4,
        "last4_workouts": sum(weeks[k]["workouts"] for k in last4),
        "last4_per_week": r(sum(weeks[k]["workouts"] for k in last4) / len(last4), 2),
        "prev4_weeks": prev4,
        "prev4_per_week": r(sum(weeks[k]["workouts"] for k in prev4) / len(prev4), 2),
        "all_complete_weeks_per_week": r(sum(weeks[k]["workouts"] for k in complete) / len(complete), 2),
        "median_gap_between_workouts_days": median(wgaps),
        "longest_gap_between_workouts": {"days": max(wgaps), "from": wdates[wgaps.index(max(wgaps))].isoformat(),
                                          "to": wdates[wgaps.index(max(wgaps)) + 1].isoformat()},
        "weeks_with_zero_workouts": [k for k in complete if weeks[k]["workouts"] == 0],
    }

    # rotation adherence: was the workout's exercise the least recently trained one?
    # A workout with several exercises follows the rule if any of them was the least recently trained.
    last_seen, checks = {}, []
    for w in workouts:
        if len(last_seen) == len(catalogue):
            lrt = min(last_seen, key=lambda k: (last_seen[k], name_key(catalogue[k]["name"])))
            checks.append({"date": w["local_date"], "trained": " + ".join(w["exercises"]), "least_recent": lrt, "followed": lrt in w["exercises"]})
        for k in w["exercises"]:
            last_seen[k] = w["started_at_ms"]
    ana["rotation"] = {"shown": len(checks) >= ROTATION_MIN_ELIGIBLE, "eligible_workouts": len(checks), "followed": sum(c["followed"] for c in checks),
                       "adherence_pct": r(100 * sum(c["followed"] for c in checks) / len(checks), 1), "checks": checks}

    # next session suggestion (rule NS-1 + NS-2)
    # NS-1 order: days since descending, then the earlier latest session, then name_key ascending.
    order = sorted(exercises, key=lambda k: (-exercises[k]["days_since_last"], by_ex[k][-1]["started_at_ms"], name_key(exercises[k]["name"])))
    pick = order[0]
    ana["next_session"] = {"exercise": pick, "name": exercises[pick]["name"], "days_since_last": exercises[pick]["days_since_last"],
                           "last_value": exercises[pick]["last"]["value"], **exercises[pick]["next_target"],
                           "ranking": [{"exercise": k, "days_since_last": exercises[k]["days_since_last"]} for k in order]}
    ana["dashboard"] = dashboard(ana, as_of)
    return {"generated_by": "tools/reference/reference.py", "fixture": fixture, "analytics": ana}


def dashboard(ana, as_of):
    """The Dashboard response of 04-api.md for the fixture; every `exercise_id` holds the exercise key (03, "Golden-test contract")."""
    ex, c = ana["exercises"], ana["consistency"]
    order = [x["exercise"] for x in ana["next_session"]["ranking"]]
    empty = {f: None for f in ("exercise_id", "exercise", "days", "last_value", "count", "items", "last4_per_week",
                               "prev4_per_week", "longest_gap_days", "longest_gap_from", "longest_gap_to")}

    def card(kind, priority, headline, detail, params, route, route_params):
        return {"kind": kind, "priority": priority, "headline_key": headline, "detail_key": detail,
                "params": {**empty, **params}, "link": {"route": route, "params": route_params}}

    insights = []
    for k in sorted((k for k in order if ex[k]["days_since_last"] >= LONG_GAP_DAYS), key=lambda k: -ex[k]["days_since_last"]):
        insights.append(card("long_break", 2, "insight.long_break.headline", "insight.long_break.detail",
                             {"exercise_id": k, "exercise": ex[k]["name"], "days": ex[k]["days_since_last"], "last_value": ex[k]["last"]["value"]},
                             "exercise", {"id": k}))
    recent = [k for k in ex if (as_of.date() - dt.date.fromisoformat(ex[k]["current_pr"]["date"])).days <= RECENT_PR_DAYS and len(ex[k]["pr_events"]) > 1]
    recent.sort(key=lambda k: ex[k]["current_pr"]["date"], reverse=True)
    if recent:
        insights.append(card("new_pr", 3, "insight.new_pr.headline", "insight.new_pr.detail",
                             {"count": len(recent), "items": [{"exercise_id": k, "exercise": ex[k]["name"], "value": ex[k]["current_pr"]["value"],
                                                               "local_date": ex[k]["current_pr"]["date"]} for k in recent]},
                             "exercises", {}))
    for k in order:
        if ex[k]["plateau_now"] == "plateau":
            insights.append(card("plateau", 4, "insight.plateau.headline", None, {"exercise_id": k, "exercise": ex[k]["name"]}, "exercise", {"id": k}))
    gap = c["longest_gap_between_workouts"]
    if abs(c["last4_per_week"] - c["prev4_per_week"]) >= 0.5:
        insights.append(card("consistency", 5, "insight.consistency.headline_" + ("down" if c["last4_per_week"] < c["prev4_per_week"] else "up"),
                             "insight.consistency.detail",
                             {"last4_per_week": c["last4_per_week"], "prev4_per_week": c["prev4_per_week"], "longest_gap_days": gap["days"],
                              "longest_gap_from": gap["from"], "longest_gap_to": gap["to"]}, "history", {}))
    ns = ana["next_session"]
    reason_key = {"last total + 1": "ns.reason.last_plus_one", "best of the last 3 sessions": "ns.reason.best_of_last3"}.get(ns["reason"], "ns.reason.reentry")
    as_of_utc = as_of.astimezone(dt.timezone.utc)
    return {
        "as_of": as_of_utc.strftime("%Y-%m-%dT%H:%M:%S.") + f"{as_of_utc.microsecond // 1000:03d}Z",
        "local_date": as_of.date().isoformat(),
        "next_session": {"exercise_id": ns["exercise"], "name": ns["name"], "days_since_last": ns["days_since_last"], "last_value": ns["last_value"],
                         "target_total": ns["total"], "per_set": ns["per_set"], "reason_key": reason_key, "not_trained_yet": []},
        "insights": insights[:4],
        "days_since": [{"exercise_id": k, "name": ex[k]["name"], "days": ex[k]["days_since_last"], "last_local_date": ex[k]["last"]["date"],
                        "last_value": ex[k]["last"]["value"]} for k in order],
        "consistency": {"last4_per_week": c["last4_per_week"], "prev4_per_week": c["prev4_per_week"], "longest_gap_days": gap["days"],
                        "longest_gap_from": gap["from"], "longest_gap_to": gap["to"]},
        "weekly": ana["dashboard_weekly"],
        "first_run": {"has_exercises": True, "has_workouts": True},
    }


# ---------------- generated doc blocks ----------------

def md_table(header, rows):
    out = ["| " + " | ".join(header) + " |", "| " + " | ".join("---" for _ in header) + " |"]
    out += ["| " + " | ".join(str(c) for c in row) + " |" for row in rows]
    return "\n".join(out)


def blocks(ref):
    ana = ref["analytics"]
    ex = ana["exercises"]
    b = {}
    fx = ref["fixture"]
    b["fixture-summary"] = md_table(["Fact", "Value"], [
        ["Exercises", ", ".join(f"{e['name']} ({e['laterality']}, {e['measure']})" for e in ex.values())],
        ["Workouts", fx["counts"]["workouts"]],
        ["Exercise sessions (workout exercises)", fx["counts"]["workout_exercises"]],
        ["Sets", fx["counts"]["set_entries"]],
        ["First / last workout (local date)", f"{fx['first_local_date']} / {fx['last_local_date']}"],
        ["Months with workouts", ", ".join(fx["months"])],
    ])
    b["exercise-summary"] = md_table(
        ["Exercise", "Sessions", "First", "Last", "Change", "Current PR", "Days since last", "Median gap (d)", "Max gap (d)", "Plateau now"],
        [[e["name"], e["sessions"], f"{e['first']['value']} ({e['first']['date']})", f"{e['last']['value']} ({e['last']['date']})",
          f"{e['change_abs']:+d} ({e['change_pct']:+.1f}%)", f"{e['current_pr']['value']} ({e['current_pr']['date']})",
          e["days_since_last"], e["median_gap_days"], e["max_gap_days"], e["plateau_now"]] for e in ex.values()])
    b["trend"] = md_table(["Exercise", "n", "Span (d)", "Pairs", "Slope (per week)", "P25–P75 (per week)", "Relative (%/week)", "Reliability"],
                          [[e["name"], e["sessions"], e["span_days"], e["trend"]["pairs"], e["trend"]["slope_per_week"],
                            f"{e['trend']['slope_per_week_p25']} – {e['trend']['slope_per_week_p75']}", e["trend"]["relative_pct_per_week"],
                            e["trend"]["reliability"]] for e in ex.values()])
    b["prs"] = md_table(["Exercise", "PR events (date: value)"],
                        [[e["name"], ", ".join(f"{p['date']}: {p['value']}" + (" (first)" if p["first_session"] else "") for p in e["pr_events"])] for e in ex.values()])
    b["plateau"] = md_table(["Exercise", "Timeline (date value status)"],
                            [[e["name"], "<br>".join(f"{t['date']} {t['value']} {t['status']}" for t in e["plateau_timeline"])] for e in ex.values()])
    ge = ana["gap_effect"]
    b["gaps"] = md_table(["Exercise", "Gap", "Days", "Before", "After", "Change", "Change %"],
                         [[g["exercise"], f"{g['from']} → {g['to']}", g["days"], g["value_before"], g["value_after"], f"{g['delta']:+d}", f"{g['delta_pct']:+.1f}"] for g in ge["events"]]) + \
        f"\n\nLong-gap events: {ge['event_count']}. Aggregate statement shown: {str(ge['aggregate_shown']).lower()}. " \
        f"Median change after a long gap: {ge['median_pct_after_long_gap']:+.1f}%; after a normal gap, all exercises: {ge['median_pct_after_normal_gap']:+.1f}%."
    wk = ana["weeks"]
    unit = {k: ("s" if e["measure"] == "time" else "reps") for k, e in ex.items()}
    b["weekly"] = md_table(["ISO week", "Monday", "Workouts", "Sets"] + [f"{e['name']} {unit[k]}" for k, e in ex.items()] + ["Load volume (kg·reps)"],
                           [[k, v["monday"], v["workouts"], v["sets"]] + [v["totals"][x] for x in ex] + [v["load_volume_g"] / 1000] for k, v in wk.items()])
    c = ana["consistency"]
    b["consistency"] = md_table(["Fact", "Value"], [
        ["Complete ISO weeks before as-of", c["complete_weeks"]],
        ["Last 4 complete weeks", ", ".join(c["last4_weeks"])],
        ["Workouts in last 4 weeks", c["last4_workouts"]],
        ["Workouts per week, last 4", c["last4_per_week"]],
        ["Workouts per week, previous 4", c["prev4_per_week"]],
        ["Workouts per week, all complete weeks", c["all_complete_weeks_per_week"]],
        ["Median days between workouts", c["median_gap_between_workouts_days"]],
        ["Longest gap between workouts", f"{c['longest_gap_between_workouts']['days']} days ({c['longest_gap_between_workouts']['from']} → {c['longest_gap_between_workouts']['to']})"],
        ["Complete weeks with zero workouts", ", ".join(c["weeks_with_zero_workouts"]) or "none"],
    ])
    rot = ana["rotation"]
    b["rotation"] = f"Eligible workouts: {rot['eligible_workouts']}. Followed the least-recently-trained rule: {rot['followed']}. Adherence: {rot['adherence_pct']}%.\n\n" + \
        md_table(["Date", "Trained", "Least recently trained", "Followed"], [[x["date"], x["trained"], x["least_recent"], "yes" if x["followed"] else "no"] for x in rot["checks"]])
    ns = ana["next_session"]
    b["next-session"] = md_table(["Fact", "Value"], [
        ["As of", f"{ana['as_of_local']} {ana['time_zone']}"],
        ["Ranking by days since last (desc)", ", ".join(f"{x['exercise']} {x['days_since_last']} d" for x in ns["ranking"])],
        ["Suggested exercise", ns["name"]],
        ["Last total", ns["last_value"]],
        ["Target total", ns["total"]],
        ["Per-set targets", " / ".join(map(str, ns["per_set"]))],
        ["Reason", ns["reason"]],
    ]) + "\n\nTargets each exercise would get if chosen:\n\n" + md_table(
        ["Exercise", "Last", "Days since", "Target", "Per set", "Reason"],
        [[e["name"], e["last"]["value"], e["days_since_last"], e["next_target"]["total"], " / ".join(map(str, e["next_target"]["per_set"])), e["next_target"]["reason"]] for e in ex.values()])
    b["session-summary"] = md_table(["Exercise", "Last session", "Previous", "Change", "Previous best", "New PR"],
                                    [[e["name"], f"{e['last']['value']} ({e['last']['date']})", e["last_vs_previous"]["previous"],
                                      f"{e['last_vs_previous']['delta']:+d}", e["last_vs_previous"]["previous_pr"],
                                      "yes" if e["last_vs_previous"]["last_is_pr"] else "no"] for e in ex.values()])
    # en-US copy exactly as the interface renders it (05-ux-and-design.md copy rules)
    def fmt_signed(x):
        return f"+{x:.1f}" if x >= 0 else f"\u2212{abs(x):.1f}"
    trend_lines = []
    for e in ex.values():
        t = e["trend"]
        if t["shown"]:
            word = "seconds" if e["measure"] == "time" else "reps"
            trend_lines.append(f"- {e['name']}: \"About {fmt_signed(t['slope_per_week'])} {word} a week (typically {fmt_signed(t['slope_per_week_p25'])} to {fmt_signed(t['slope_per_week_p75'])}). "
                               f"{t['reliability'].capitalize()}: based on {e['sessions']} sessions.\"")
    gap_lines = []
    for g in ge["events"]:
        verb = "matched your previous total" if g["delta"] == 0 else ("beat your previous total" if g["delta"] > 0 else "dropped below your previous total")
        gap_lines.append(f"- \"After {g['days']} days off {ex[g['exercise']]['name'].lower()}s, you {verb}: {g['value_before']} \u2192 {g['value_after']}.\"")
    if ge["aggregate_shown"]:
        gap_lines.append(f"- \"After long breaks your next session is typically {fmt_signed(ge['median_pct_after_long_gap'])}% compared with {fmt_signed(ge['median_pct_after_normal_gap'])}% otherwise.\"")
    else:
        gap_lines.append(f"- \"{ge['event_count']} long breaks so far; too few to see a pattern.\"")
    c = ana["consistency"]
    direction = "down" if c["last4_per_week"] < c["prev4_per_week"] else "up"
    cons_line = f"\"{c['last4_per_week']:.1f} workouts a week over the last 4 weeks, {direction} from {c['prev4_per_week']:.1f}.\""
    ns = ana["next_session"]
    as_of = dt.date.fromisoformat(ana["as_of_local"][:10])
    recent_prs = [(e["name"], e["current_pr"]) for e in ex.values()
                  if (as_of - dt.date.fromisoformat(e["current_pr"]["date"])).days <= 14 and len(e["pr_events"]) > 1]
    cards = [f"1. Next session: \"Next: {ns['name']} \u2014 {ns['total']} reps ({' \u00b7 '.join(map(str, ns['per_set']))})\""]
    long_breaks = [e for e in ex.values() if e["days_since_last"] >= 14]
    cards.append("2. Long break: " + ("; ".join(f"\"{e['days_since_last']} days since {e['name']}. Start with your last total, {e['last']['value']}.\"" for e in long_breaks) if long_breaks else "not shown (no exercise at 14 days or more)"))
    recent_prs.sort(key=lambda np: np[1]["date"], reverse=True)
    pr_head = f"{len(recent_prs)} new best{'s' if len(recent_prs) != 1 else ''} in the last 14 days"
    pr_detail = ", ".join(f"{n} {p['value']} ({(d := dt.date.fromisoformat(p['date'])):%b} {d.day})" for n, p in recent_prs)
    cards.append("3. New PR: " + (f"\"{pr_head}\" with the detail line \"{pr_detail}\"" if recent_prs else "not shown"))
    plateaus = [e["name"] for e in ex.values() if e["plateau_now"] == "plateau"]
    cards.append("4. Plateau: " + (", ".join(plateaus) if plateaus else "not shown (no exercise on a plateau)"))
    cards.append("5. Consistency change: " + (cons_line if abs(c["last4_per_week"] - c["prev4_per_week"]) >= 0.5 else "not shown"))
    b["copy-trend"] = "\n".join(trend_lines)
    b["copy-gaps"] = "\n".join(gap_lines)
    b["copy-consistency"] = f"Copy for this case: {cons_line}"
    b["insight-cards"] = "\n".join(cards)
    b["days-since"] = md_table(["Exercise", "Last trained (local)", "Days since, as of 2026-12-13"], [[e["name"], e["last"]["date"], e["days_since_last"]] for e in ex.values()])
    return b


# The body may be empty and never spans another marker, so one malformed block cannot swallow its neighbours.
BLOCK_RE = re.compile(r"(<!-- BEGIN GENERATED: (?P<name>[a-z0-9-]+) -->\n)(?P<body>(?:(?!<!-- (?:BEGIN|END) GENERATED)[^\n]*\n)*?)(<!-- END GENERATED -->)")


def sync_docs(ref, check: bool) -> list[str]:
    gen = blocks(ref)
    stale = []
    for doc in DOCS:
        if not doc.exists():
            continue
        text = doc.read_text()
        def sub(m):
            name = m.group("name")
            if name not in gen:
                stale.append(f"{doc.relative_to(ROOT)}: unknown generated block '{name}'")
                return m.group(0)
            if m.group("body") != gen[name] + "\n":
                stale.append(f"{doc.relative_to(ROOT)}: block '{name}' is stale")
            return m.group(1) + gen[name] + "\n" + m.group(4)
        if text.count("<!-- BEGIN GENERATED:") != text.count("<!-- END GENERATED -->"):
            stale.append(f"{doc.relative_to(ROOT)}: unbalanced GENERATED markers")
            continue
        new = BLOCK_RE.sub(sub, text)
        if len(BLOCK_RE.findall(text)) != text.count("<!-- BEGIN GENERATED:"):
            stale.append(f"{doc.relative_to(ROOT)}: a GENERATED block is malformed")
        if not check and new != text:
            doc.write_text(new)
    return stale


def main():
    check = "--check" in sys.argv
    ref = build()
    payload = json.dumps(ref, indent=2, ensure_ascii=False) + "\n"
    stale = sync_docs(ref, check)
    if check:
        if not EXPECTED.exists() or EXPECTED.read_text() != payload:
            stale.append("tools/reference/expected/reference.json is stale")
        if stale:
            print("\n".join(stale))
            sys.exit(1)
        print("reference: OK")
        return
    EXPECTED.parent.mkdir(parents=True, exist_ok=True)
    EXPECTED.write_text(payload)
    print(f"wrote {EXPECTED.relative_to(ROOT)}")


if __name__ == "__main__":
    main()
