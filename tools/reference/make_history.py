#!/usr/bin/env python3
"""Write tests/testdata/history/history.json, the training history every test and worked example uses.

Standard library only and deterministic: running it twice writes the same bytes.

    python3 tools/reference/make_history.py          # rewrite the fixture
    python3 tools/reference/make_history.py --check  # exit 1 if the committed fixture differs

The fixture is input data, not an expectation. Workouts, workout exercises and sets are in the
shapes of WorkoutPut, WorkoutExercisePut and SetPut (docs/spec/04-api.md), with fixed UUIDv7 ids,
so a test seeds it through the real PUT endpoints. Exercises carry a key instead of an id because
POST /api/v1/exercises assigns ids; tests map keys to ids by name.
"""
from __future__ import annotations

import datetime as dt
import hashlib
import json
import sys
from pathlib import Path
from zoneinfo import ZoneInfo

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "tests/testdata/history/history.json"
HOME_TZ = "Europe/Istanbul"

EXERCISES = [
    {"key": "pull-up", "name": "Pull-up", "laterality": "bilateral", "measure": "reps", "load_mode": "bodyweight", "default_sets": 5, "default_rest_s": 120},
    {"key": "bar-dip", "name": "Bar dip", "laterality": "bilateral", "measure": "reps", "load_mode": "bodyweight", "default_sets": 5, "default_rest_s": 120},
    {"key": "pistol-squat", "name": "Pistol squat", "laterality": "unilateral", "measure": "reps", "load_mode": "bodyweight", "default_sets": 3, "default_rest_s": 90},
    {"key": "plank", "name": "Plank", "laterality": "bilateral", "measure": "time", "load_mode": "bodyweight", "default_sets": 3, "default_rest_s": 60},
]

# Session values (M-01) in order: reps for reps exercises, per side for unilateral ones, seconds for time.
VALUES = {
    "pull-up": [30, 31, 32, 32, 34, 35, 35, 36, 37, 38, 38, 37, 39],
    "bar-dip": [40, 42, 43, 45, 46, 48, 48, 50, 51, 51, 47, 50, 49],
    "pistol-squat": [15, 16, 16, 17, 18, 18, 19, 20, 20, 21, 21, 19, 21, 22],
    "plank": [90, 100, 105, 110, 120, 120, 130, 135, 140, 150, 130, 150, 160],
}

A = ["pull-up", "pistol-squat"]
B = ["bar-dip", "plank"]
PRE_BREAK = ["2026-09-28", "2026-09-30", "2026-10-02", "2026-10-05", "2026-10-07", "2026-10-09", "2026-10-12",
             "2026-10-14", "2026-10-16", "2026-10-19", "2026-10-21", "2026-10-23", "2026-10-26", "2026-10-28",
             "2026-10-30", "2026-11-02", "2026-11-04", "2026-11-06", "2026-11-09", "2026-11-11", "2026-11-13"]
# (local date, local time, zone, exercises, notes); the 2026-10-30 workout happened while travelling.
SCHEDULE = [(d, "18:30", HOME_TZ, A if i % 2 == 0 else B, None) for i, d in enumerate(PRE_BREAK)]
SCHEDULE[14] = ("2026-10-30", "22:30", "Europe/Lisbon", SCHEDULE[14][3], "Hotel gym")
SCHEDULE += [
    ("2026-11-30", "18:30", HOME_TZ, A, None),
    ("2026-12-02", "18:30", HOME_TZ, B, None),
    ("2026-12-04", "07:15", HOME_TZ, A, None),
    ("2026-12-07", "18:30", HOME_TZ, B, None),
    ("2026-12-09", "18:30", HOME_TZ, ["pistol-squat", "plank"], None),
    ("2026-12-11", "18:30", HOME_TZ, ["bar-dip"], None),
]
WARMUP_ON = ("2026-11-30", "pull-up")  # one warm-up set, so tests see that only work sets count
LOADED_FROM = 7  # bar-dip sessions from this index carry 5 kg on their first set
SET_SECONDS = 150  # time from one set's completion to the next


def uuid7(ms: int, salt: str) -> str:
    """UUIDv7 with the given millisecond timestamp and deterministic 'random' bits."""
    h = int.from_bytes(hashlib.sha256(salt.encode()).digest()[:10], "big")
    rand_a = h & 0xFFF
    rand_b = (h >> 12) & ((1 << 62) - 1)
    value = (ms << 80) | (0x7 << 76) | (rand_a << 64) | (0b10 << 62) | rand_b
    s = f"{value:032x}"
    return f"{s[:8]}-{s[8:12]}-{s[12:16]}-{s[16:20]}-{s[20:]}"


def iso(d: dt.datetime) -> str:
    u = d.astimezone(dt.timezone.utc)
    return u.strftime("%Y-%m-%dT%H:%M:%S.") + f"{u.microsecond // 1000:03d}Z"


def ms(d: dt.datetime) -> int:
    return int(d.timestamp() * 1000)


def split_desc(total: int, n: int) -> list[int]:
    base, rem = divmod(total, n)
    return [base + 1 if i < rem else base for i in range(n)]


def sets_for(ex: dict, value: int, index: int, date: str) -> list[dict]:
    """The sets of one session whose M-01 value is `value`."""
    rows = []
    if (date, ex["key"]) == WARMUP_ON:
        rows.append({"kind": "warmup", "reps": 5, "duration_ms": None, "load_g": None, "side": "none"})
    if ex["measure"] == "time":
        rows += [{"kind": "work", "reps": None, "duration_ms": s * 1000, "load_g": None, "side": "none"}
                 for s in split_desc(value, ex["default_sets"])]
    elif ex["laterality"] == "unilateral":
        # The right leg gets one extra rep every other session, so the weaker side (left) is the value.
        left = split_desc(value, ex["default_sets"])
        right = split_desc(value + (index % 2), ex["default_sets"])
        for lv, rv in zip(left, right):
            rows.append({"kind": "work", "reps": lv, "duration_ms": None, "load_g": None, "side": "left"})
            rows.append({"kind": "work", "reps": rv, "duration_ms": None, "load_g": None, "side": "right"})
    else:
        reps = split_desc(value, ex["default_sets"])
        for i, rv in enumerate(reps):
            load = 5000 if ex["key"] == "bar-dip" and index >= LOADED_FROM and i == 0 else None
            rows.append({"kind": "work", "reps": rv, "duration_ms": None, "load_g": load, "side": "none"})
    return rows


def build() -> dict:
    by_key = {e["key"]: e for e in EXERCISES}
    used = {k: 0 for k in VALUES}
    workouts = []
    for date, clock, zone, keys, notes in SCHEDULE:
        start = dt.datetime.fromisoformat(f"{date}T{clock}:00").replace(tzinfo=ZoneInfo(zone))
        wid = uuid7(ms(start), f"workout {date}")
        t = start
        wex = []
        for pos, key in enumerate(keys):
            ex = by_key[key]
            idx = used[key]
            used[key] += 1
            weid = uuid7(ms(start) + pos + 1, f"we {date} {key}")
            sets = []
            for spos, row in enumerate(sets_for(ex, VALUES[key][idx], idx, date)):
                t = t + dt.timedelta(seconds=SET_SECONDS)
                sets.append({"id": uuid7(ms(t), f"set {date} {key} {spos}"), "workout_exercise_id": weid, "position": spos,
                             **row, "rir": None, "completed_at": iso(t)})
            wex.append({"id": weid, "workout_id": wid, "exercise": key, "position": pos, "rest_target_s": None, "notes": "", "sets": sets})
        end = t + dt.timedelta(minutes=2)
        workouts.append({"id": wid, "started_at": iso(start), "time_zone": zone, "ended_at": iso(end),
                         "bodyweight_g": None, "notes": notes or "", "exercises": wex})
    for key, n in used.items():
        assert n == len(VALUES[key]), (key, n, len(VALUES[key]))
    return {
        "generated_by": "tools/reference/make_history.py",
        "profile": {"time_zone": HOME_TZ, "unit_system": "metric"},
        "exercises": EXERCISES,
        "workouts": workouts,
    }


def main() -> int:
    text = json.dumps(build(), indent=2, ensure_ascii=False) + "\n"
    if "--check" in sys.argv[1:]:
        if not OUT.exists() or OUT.read_text() != text:
            print(f"{OUT.relative_to(ROOT)} is stale; run make reference", file=sys.stderr)
            return 1
        print("history: OK")
        return 0
    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text(text)
    print(f"wrote {OUT.relative_to(ROOT)}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
