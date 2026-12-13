#!/usr/bin/env python3
"""Independent reference implementation for WTrain import and analytics.

Standard library only. It reads the workbook with zipfile + XML (not openpyxl,
not the Go code) and computes every data-derived number the spec quotes.

    python3 tools/reference/reference.py            # write expected/reference.json + regenerate doc blocks
    python3 tools/reference/reference.py --check    # fail if reference.json or a doc block is stale

The Go golden tests read tools/reference/expected/reference.json. Never edit it by hand.
Definitions implemented here are normative in docs/spec/02-import-export.md and docs/spec/03-analytics.md.
"""
from __future__ import annotations

import datetime as dt
import hashlib
import json
import math
import re
import sys
import zipfile
import xml.etree.ElementTree as ET
from collections import OrderedDict, defaultdict
from pathlib import Path
from zoneinfo import ZoneInfo

ROOT = Path(__file__).resolve().parents[2]
WORKBOOK = ROOT / "testdata/import/training_data.xlsx"
EXPECTED = ROOT / "tools/reference/expected/reference.json"
DOCS = [ROOT / "docs/spec/02-import-export.md", ROOT / "docs/spec/03-analytics.md", ROOT / "docs/spec/00-product.md"]

# Fixed inputs of the worked examples (docs/spec/assumptions.md A-05, A-09).
IMPORT_TZ = "Europe/Istanbul"
AS_OF_LOCAL = dt.datetime(2026, 12, 13, 12, 0, 0)
NS = {"m": "http://schemas.openxmlformats.org/spreadsheetml/2006/main"}
EXCEL_EPOCH = dt.datetime(1899, 12, 30)

# Alias table seeded by the import mapping (02-import-export.md, rule R-04).
CANONICAL = OrderedDict([
    ("pull-up", {"name": "Pull-up", "laterality": "bilateral", "load_mode": "bodyweight"}),
    ("bar-dip", {"name": "Bar dip", "laterality": "bilateral", "load_mode": "bodyweight"}),
    ("pistol-squat", {"name": "Pistol squat", "laterality": "unilateral", "load_mode": "bodyweight"}),
])
SEED_ALIASES = {
    "standart pull ups": "pull-up", "standard pull ups": "pull-up", "pull ups": "pull-up", "pull-ups": "pull-up", "pullups": "pull-up",
    "standart bar dips": "bar-dip", "standard bar dips": "bar-dip", "bar dips": "bar-dip", "dips": "bar-dip",
    "pistol squads": "pistol-squat", "pistol squats": "pistol-squat", "pistols": "pistol-squat",
}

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


def normalize_alias(text: str) -> str:
    """R-03: NFKC is a no-op for this ASCII data; lower-case, collapse whitespace, trim."""
    import unicodedata
    t = unicodedata.normalize("NFKC", text).casefold()
    t = re.sub(r"\s+", " ", t).strip()
    return t


def read_workbook(path: Path):
    with zipfile.ZipFile(path) as z:
        wb = ET.fromstring(z.read("xl/workbook.xml"))
        sheets = [(s.get("name"), s.get("state", "visible")) for s in wb.find("m:sheets", NS)]
        sst = [si.find("m:t", NS).text for si in ET.fromstring(z.read("xl/sharedStrings.xml")).findall("m:si", NS)]
        ws = ET.fromstring(z.read("xl/worksheets/sheet1.xml"))
        file_sha = hashlib.sha256(path.read_bytes()).hexdigest()
    cells = {}
    formulas = {}
    for row in ws.find("m:sheetData", NS):
        for c in row:
            ref = c.get("r")
            v = c.find("m:v", NS)
            f = c.find("m:f", NS)
            raw = v.text if v is not None else None
            if c.get("t") == "s" and raw is not None:
                cells[ref] = ("s", sst[int(raw)])
            else:
                cells[ref] = ("n", raw)
            if f is not None:
                formulas[ref] = f.text
    return sheets, cells, formulas, file_sha


def serial_to_local(serial_text: str) -> dt.datetime:
    """R-06: Excel 1900 date system, serial days since 1899-12-30, rounded half-up to the millisecond."""
    from decimal import Decimal, ROUND_HALF_UP
    days = Decimal(serial_text)
    ms = (days * Decimal(86_400_000)).quantize(Decimal(1), rounding=ROUND_HALF_UP)
    return EXCEL_EPOCH + dt.timedelta(milliseconds=int(ms))


def iso_utc(d: dt.datetime) -> str:
    return d.astimezone(dt.timezone.utc).strftime("%Y-%m-%dT%H:%M:%S.") + f"{d.astimezone(dt.timezone.utc).microsecond // 1000:03d}Z"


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
    sheets, cells, formulas, file_sha = read_workbook(WORKBOOK)
    tz = ZoneInfo(IMPORT_TZ)
    header = [cells.get(f"{c}1", (None, None))[1] for c in "ABCD"]
    assert header == ["Date", "Exercise", "Sets", "Result"], header

    rows = []
    occurrences = defaultdict(int)
    max_row = max(int(re.sub(r"[A-Z]+", "", k)) for k in cells)
    for n in range(2, max_row + 1):
        a, b, c_, d = (cells.get(f"{col}{n}") for col in "ABCD")
        if not any([a, b, c_, d]):
            continue
        raw = {"A": a[1], "B": b[1], "C": c_[1], "D": d[1]}
        # R-11: only the four mapped cells, in header order Date, Exercise, Sets, Result (never the sheet name or G2).
        canon = "\x1f".join([raw["A"], raw["B"], raw["C"], raw["D"]])
        occurrences[canon] += 1
        fp = hashlib.sha256((canon + "\x1f" + str(occurrences[canon])).encode("utf-8")).hexdigest()
        local = serial_to_local(raw["A"]).replace(tzinfo=tz)
        alias = normalize_alias(raw["B"])
        # R-02: every non-empty cell of the row, columns in sheet order, keys in the order t, v, f.
        row_cells = sorted((k for k in cells if re.sub(r"[A-Z]+", "", k) == str(n)), key=lambda k: (len(k), k))
        raw_cells = {}
        for k in row_cells:
            col = re.sub(r"\d+", "", k)
            cell = {"t": cells[k][0], "v": cells[k][1]}
            if k in formulas:
                cell["f"] = formulas[k]
            raw_cells[col] = cell
        rows.append({
            "row": n,
            "raw": raw,
            "raw_cells": json.dumps(raw_cells, separators=(",", ":"), ensure_ascii=False),
            "fingerprint": fp,
            "local": local.strftime("%Y-%m-%d %H:%M:%S.") + f"{local.microsecond // 1000:03d}",
            "local_date": local.date().isoformat(),
            "started_at_utc": iso_utc(local),
            "started_at_ms": (local - dt.datetime(1970, 1, 1, tzinfo=dt.timezone.utc)) // dt.timedelta(milliseconds=1),
            "alias_key": alias,
            "exercise": SEED_ALIASES[alias],
            "sets": int(raw["C"]),
            "result": int(raw["D"]),
            "_local": local,
        })

    ignored = [{"cell": k, "formula": f"={v}", "cached_value": cells[k][1]} for k, v in formulas.items()]
    ignored += [{"cell": k, "text": v[1]} for k, v in cells.items() if k[0] not in "ABCD" and k not in formulas]
    now_cell = serial_to_local(cells["G2"][1])

    imp = OrderedDict()
    imp["file_sha256"] = file_sha
    imp["sheets"] = [{"name": s, "state": st} for s, st in sheets]
    imp["header"] = header
    imp["data_rows"] = len(rows)
    imp["first_local"] = rows[0]["local"]
    imp["last_local"] = rows[-1]["local"]
    imp["ignored_cells"] = ignored
    imp["now_cell_local"] = now_cell.strftime("%Y-%m-%d %H:%M:%S")
    imp["distinct_raw_names"] = OrderedDict()
    for row in rows:
        imp["distinct_raw_names"].setdefault(row["raw"]["B"], {"alias_key": row["alias_key"], "exercise": row["exercise"], "rows": 0})
        imp["distinct_raw_names"][row["raw"]["B"]]["rows"] += 1
    imp["sets_values"] = sorted({row["sets"] for row in rows})
    imp["rows"] = [{k: v for k, v in row.items() if not k.startswith("_")} for row in rows]
    imp["counts"] = {"import_rows": len(rows), "workouts": len(rows), "workout_exercises": len(rows),
                     "set_entries (result_basis=total)": sum(1 for _ in rows),
                     "set_entries (result_basis=per_set)": sum(x["sets"] for x in rows),
                     "set_entries (result_basis=best_set)": sum(x["sets"] for x in rows),
                     "exercises": len(CANONICAL), "exercise_aliases": len(imp["distinct_raw_names"]),
                     "errors": 0, "warnings (W-05, file level)": 1 if ignored else 0, "ignored_cells": len(ignored)}
    imp["duplicate_fingerprints"] = len(rows) - len({row["fingerprint"] for row in rows})

    # ---------------- analytics ----------------
    as_of = AS_OF_LOCAL.replace(tzinfo=tz)
    by_ex = OrderedDict((k, []) for k in CANONICAL)
    for row in rows:
        by_ex[row["exercise"]].append(row)

    ana = OrderedDict()
    ana["as_of_local"] = AS_OF_LOCAL.strftime("%Y-%m-%d %H:%M")
    ana["time_zone"] = IMPORT_TZ
    ana["thresholds"] = {"min_sessions_trend": MIN_SESSIONS_TREND, "min_span_days_trend": MIN_SPAN_DAYS_TREND,
                         "established_sessions": ESTABLISHED_SESSIONS, "plateau_window": PLATEAU_WINDOW,
                         "plateau_min_sessions": PLATEAU_MIN_SESSIONS, "long_gap_days": LONG_GAP_DAYS,
                         "gap_effect_min_events": GAP_EFFECT_MIN_EVENTS, "consistency_weeks": CONSISTENCY_WEEKS}
    exercises = OrderedDict()
    all_normal_deltas = []
    for key, rs in by_ex.items():
        dates = [x["_local"].date() for x in rs]
        vals = [x["result"] for x in rs]
        n = len(rs)
        e = OrderedDict()
        e["name"] = CANONICAL[key]["name"]
        e["laterality"] = CANONICAL[key]["laterality"]
        e["sessions"] = n
        e["values"] = vals
        e["dates"] = [d.isoformat() for d in dates]
        e["first"] = {"date": dates[0].isoformat(), "value": vals[0]}
        e["last"] = {"date": dates[-1].isoformat(), "value": vals[-1]}
        e["change_abs"] = vals[-1] - vals[0]
        e["last_vs_previous"] = {"previous": vals[-2], "last": vals[-1], "delta": vals[-1] - vals[-2],
                                 "last_is_pr": vals[-1] > max(vals[:-1]), "previous_pr": max(vals[:-1])}
        e["change_pct"] = r(100 * (vals[-1] - vals[0]) / vals[0], 1)
        e["total_reps_all_time"] = sum(vals)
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
            if gaps[i - 1] >= LONG_GAP_DAYS:
                long_gaps.append({"from": dates[i - 1].isoformat(), "to": dates[i].isoformat(), "days": gaps[i - 1],
                                  "value_before": vals[i - 1], "value_after": vals[i], "delta": delta})
            else:
                normal_deltas.append(delta)
        all_normal_deltas += normal_deltas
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
        if e["days_since_last"] >= LONG_GAP_DAYS:
            target, why = vals[-1], "re-entry after a long gap: repeat the last total"
        else:
            target = max(vals[-1] + 1, max(last3))
            why = "last total + 1" if target == vals[-1] + 1 else "best of the last 3 sessions"
        e["next_target"] = {"total": target, "sets": 5, "per_set": split_target(target, 5), "reason": why}
        exercises[key] = e
    ana["exercises"] = exercises

    # gap effect across exercises
    events = [dict(g, exercise=k) for k, e in exercises.items() for g in e["long_gaps"]]
    ana["gap_effect"] = {
        "events": events,
        "event_count": len(events),
        "aggregate_shown": len(events) >= GAP_EFFECT_MIN_EVENTS,
        "median_delta_after_long_gap": median([g["delta"] for g in events]) if events else None,
        "median_delta_after_normal_gap": median(all_normal_deltas),
    }

    # weekly volume and consistency (ISO weeks, local dates)
    weeks = OrderedDict()
    first_monday = rows[0]["_local"].date() - dt.timedelta(days=rows[0]["_local"].weekday())
    as_of_monday = as_of.date() - dt.timedelta(days=as_of.weekday())
    w = first_monday
    while w <= as_of_monday:
        iso = w.isocalendar()
        weeks[f"{iso[0]}-W{iso[1]:02d}"] = {"monday": w.isoformat(), "workouts": 0, "sets": 0, "reps": {k: 0 for k in CANONICAL}}
        w += dt.timedelta(days=7)
    for row in rows:
        iso = row["_local"].date().isocalendar()
        wk = weeks[f"{iso[0]}-W{iso[1]:02d}"]
        wk["workouts"] += 1
        wk["sets"] += row["sets"]
        wk["reps"][row["exercise"]] += row["result"]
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
    wdates = [row["_local"].date() for row in rows]
    wgaps = [(wdates[i] - wdates[i - 1]).days for i in range(1, len(wdates))]
    ana["consistency"] = {
        "total_workouts": len(rows),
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
    last_seen, checks = {}, []
    for row in rows:
        if len(last_seen) == len(CANONICAL):
            lrt = min(last_seen, key=lambda k: (last_seen[k], k))
            checks.append({"date": row["local_date"], "trained": row["exercise"], "least_recent": lrt, "followed": row["exercise"] == lrt})
        last_seen[row["exercise"]] = row["_local"]
    ana["rotation"] = {"shown": len(checks) >= ROTATION_MIN_ELIGIBLE, "eligible_workouts": len(checks), "followed": sum(c["followed"] for c in checks),
                       "adherence_pct": r(100 * sum(c["followed"] for c in checks) / len(checks), 1), "checks": checks}

    # next session suggestion (rule NS-1 + NS-2)
    order = sorted(exercises, key=lambda k: (-exercises[k]["days_since_last"], k))
    pick = order[0]
    ana["next_session"] = {"exercise": pick, "name": exercises[pick]["name"], "days_since_last": exercises[pick]["days_since_last"],
                           "last_value": exercises[pick]["last"]["value"], **exercises[pick]["next_target"],
                           "ranking": [{"exercise": k, "days_since_last": exercises[k]["days_since_last"]} for k in order]}
    ana["dashboard"] = dashboard(ana, as_of)
    return {"generated_by": "tools/reference/reference.py", "import": imp, "analytics": ana}


def dashboard(ana, as_of):
    """The Dashboard response of 04-api.md for the snapshot; every `exercise_id` holds the exercise key (03, "Golden-test contract")."""
    ex, c = ana["exercises"], ana["consistency"]
    # NS-1 order: days since descending, then the earlier latest session, then name_key ascending.
    order = sorted(ex, key=lambda k: (-ex[k]["days_since_last"], ex[k]["last"]["date"], ex[k]["name"].lower()))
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
    recent = [k for k in ex if (as_of.date() - dt.date.fromisoformat(ex[k]["current_pr"]["date"])).days <= 14 and len(ex[k]["pr_events"]) > 1]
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
        "first_run": {"has_exercises": True, "has_workouts": True, "has_import": True},
    }


# ---------------- generated doc blocks ----------------

def md_table(header, rows):
    out = ["| " + " | ".join(header) + " |", "| " + " | ".join("---" for _ in header) + " |"]
    out += ["| " + " | ".join(str(c) for c in row) + " |" for row in rows]
    return "\n".join(out)


def blocks(ref):
    imp, ana = ref["import"], ref["analytics"]
    ex = ana["exercises"]
    b = {}
    b["import-rows"] = md_table(
        ["Row", "A (raw serial)", "B (raw text)", "C", "D", "Local time (Europe/Istanbul)", "started_at (UTC)", "Exercise", "Fingerprint (first 12)"],
        [[x["row"], x["raw"]["A"], x["raw"]["B"], x["raw"]["C"], x["raw"]["D"], x["local"], x["started_at_utc"], x["exercise"], x["fingerprint"][:12]] for x in imp["rows"]])
    b["import-summary"] = md_table(["Fact", "Value"], [
        ["File SHA-256", f"`{imp['file_sha256']}`"],
        ["Sheets", ", ".join(f"{s['name']} ({s['state']})" for s in imp["sheets"])],
        ["Header row", ", ".join(imp["header"])],
        ["Data rows", imp["data_rows"]],
        ["First / last local timestamp", f"{imp['first_local']} / {imp['last_local']}"],
        ["Distinct values in column C (Sets)", ", ".join(map(str, imp["sets_values"]))],
        ["Ignored cells", "; ".join(f"{c['cell']} {c.get('formula', c.get('text'))}" for c in imp["ignored_cells"])],
        ["Cached value of G2 (=NOW()) as local time", imp["now_cell_local"]],
        ["Duplicate fingerprints", imp["duplicate_fingerprints"]],
    ])
    b["import-aliases"] = md_table(["Raw name (column B)", "Normalized alias key", "Exercise", "Rows"],
                                   [[k, v["alias_key"], v["exercise"], v["rows"]] for k, v in imp["distinct_raw_names"].items()])
    b["import-counts"] = md_table(["Entity created by the first import", "Count"], [[k, v] for k, v in imp["counts"].items()])
    b["exercise-summary"] = md_table(
        ["Exercise", "Sessions", "First", "Last", "Change", "Current PR", "Days since last", "Median gap (d)", "Max gap (d)", "Plateau now"],
        [[e["name"], e["sessions"], f"{e['first']['value']} ({e['first']['date']})", f"{e['last']['value']} ({e['last']['date']})",
          f"{e['change_abs']:+d} ({e['change_pct']:+.1f}%)", f"{e['current_pr']['value']} ({e['current_pr']['date']})",
          e["days_since_last"], e["median_gap_days"], e["max_gap_days"], e["plateau_now"]] for e in ex.values()])
    b["trend"] = md_table(["Exercise", "n", "Span (d)", "Pairs", "Slope (reps/week)", "P25–P75 (reps/week)", "Relative (%/week)", "Reliability"],
                          [[e["name"], e["sessions"], e["span_days"], e["trend"]["pairs"], e["trend"]["slope_per_week"],
                            f"{e['trend']['slope_per_week_p25']} – {e['trend']['slope_per_week_p75']}", e["trend"]["relative_pct_per_week"],
                            e["trend"]["reliability"]] for e in ex.values()])
    b["prs"] = md_table(["Exercise", "PR events (date: value)"],
                        [[e["name"], ", ".join(f"{p['date']}: {p['value']}" + (" (first)" if p["first_session"] else "") for p in e["pr_events"])] for e in ex.values()])
    b["plateau"] = md_table(["Exercise", "Timeline (date value status)"],
                            [[e["name"], "<br>".join(f"{t['date']} {t['value']} {t['status']}" for t in e["plateau_timeline"])] for e in ex.values()])
    ge = ana["gap_effect"]
    b["gaps"] = md_table(["Exercise", "Gap", "Days", "Before", "After", "Change"],
                         [[g["exercise"], f"{g['from']} → {g['to']}", g["days"], g["value_before"], g["value_after"], f"{g['delta']:+d}"] for g in ge["events"]]) + \
        f"\n\nLong-gap events: {ge['event_count']}. Aggregate statement shown: {str(ge['aggregate_shown']).lower()}. " \
        f"Median change after a normal gap, all exercises: {ge['median_delta_after_normal_gap']:+}."
    wk = ana["weeks"]
    b["weekly"] = md_table(["ISO week", "Monday", "Workouts", "Sets", "Pull-up reps", "Bar dip reps", "Pistol squat reps"],
                           [[k, v["monday"], v["workouts"], v["sets"], v["reps"]["pull-up"], v["reps"]["bar-dip"], v["reps"]["pistol-squat"]] for k, v in wk.items()])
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
            trend_lines.append(f"- {e['name']}: \"About {fmt_signed(t['slope_per_week'])} reps a week (typically {fmt_signed(t['slope_per_week_p25'])} to {fmt_signed(t['slope_per_week_p75'])}). "
                               f"{t['reliability'].capitalize()}: based on {e['sessions']} sessions.\"")
    gap_lines = []
    for g in ge["events"]:
        verb = "matched your previous total" if g["delta"] == 0 else ("beat your previous total" if g["delta"] > 0 else "dropped below your previous total")
        gap_lines.append(f"- \"After {g['days']} days off {ex[g['exercise']]['name'].lower()}s, you {verb}: {g['value_before']} \u2192 {g['value_after']}.\"")
    if not ge["aggregate_shown"]:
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
    pr_detail = ", ".join(f"{n} {p['value']} ({dt.date.fromisoformat(p['date']).strftime('%b %-d')})" for n, p in recent_prs)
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
