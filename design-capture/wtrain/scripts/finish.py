#!/usr/bin/env python3
"""Converts every PNG under screens/ and storybook/ to WebP (and deletes the PNG), then merges
scripts/results/*.json into coverage.json and prints the counts.

An entry is `captured` when every expected file exists; `not-reproducible` when a result says so
(its reason is kept); otherwise it stays `pending`, or `partial` when some files exist.
"""
import json
import sys
from pathlib import Path

from PIL import Image

HERE = Path(__file__).resolve().parent
OUT = HERE.parent
QUALITY = 80

# Entries whose screenshots exist but do not show the state 05 defines, because the app does not
# implement it. Their files stay listed as a reference of what the app shows instead.
OVERRIDES = {
    "exercise-edit--has-sets": "Not implemented in the app: 05 says laterality and measure are disabled with the hint \"Can't change once you have logged sets.\" for an exercise with sets, but ExerciseFormPage.vue never disables them and en-US.json has no such key. The files show Pull-up's edit form (which has sets) as the app renders it.",
}


def convert(folder: Path) -> int:
    n = 0
    for png in sorted(folder.rglob("*.png")):
        webp = png.with_suffix(".webp")
        with Image.open(png) as im:
            im = im.convert("RGB")
            # WebP's limit is 16383 px a side.
            if im.height > 16383:
                im = im.crop((0, 0, im.width, 16383))
            im.save(webp, "WEBP", quality=QUALITY, method=6)
        png.unlink()
        n += 1
    return n


def merge() -> None:
    cov_path = OUT / "coverage.json"
    cov = json.loads(cov_path.read_text())
    results = {}
    for f in sorted((HERE / "results").glob("*--*.json")):
        r = json.loads(f.read_text())
        results.setdefault(r["id"], []).append(r)
    for e in cov["entries"]:
        rs = results.get(e["id"], [])
        present = [f for f in e["expected_files"] if (OUT / f).exists()]
        nr = [r for r in rs if r["status"] == "not-reproducible"]
        blocks = sorted({b for r in rs for b in r.get("blocks", [])})
        if blocks:
            e["blocks"] = blocks
        notes = sorted({r.get("note", "") for r in rs if r.get("note")})
        if notes:
            e["note"] = " ".join(notes)
        if len(present) == len(e["expected_files"]):
            e["status"], e["files"], e["reason"] = "captured", present, ""
        elif nr and not present:
            e["status"], e["files"] = "not-reproducible", []
            e["reason"] = " ".join(sorted({r["reason"] for r in nr}))
        elif present:
            e["status"], e["files"] = "partial", present
            missing = [f for f in e["expected_files"] if f not in present]
            e["reason"] = (" ".join(sorted({r["reason"] for r in nr})) + " missing: " + ", ".join(missing)).strip()
        else:
            e["status"], e["files"] = "pending", []
        if e["id"] in OVERRIDES:
            e["status"], e["reason"] = "not-reproducible", OVERRIDES[e["id"]]
    cov_path.write_text(json.dumps(cov, indent=2) + "\n")
    counts = {}
    for e in cov["entries"]:
        counts[e["status"]] = counts.get(e["status"], 0) + 1
    print("coverage:", counts, "of", len(cov["entries"]))
    if "-v" in sys.argv:
        for e in cov["entries"]:
            if e["status"] != "captured":
                print(f"  {e['status']:17} {e['id']}  {e['reason']}")


if __name__ == "__main__":
    n = convert(OUT / "screens") + convert(OUT / "storybook")
    print(f"converted {n} PNG files")
    merge()
