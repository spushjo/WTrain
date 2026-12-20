#!/usr/bin/env python3
"""Writes ../INDEX.md: the "read these first" list and every file in design-capture/wtrain/ (scripts/ summarised)."""
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
OUT = HERE.parent

READ_FIRST = [
    ("INDEX.md", "this file: what is here and where"),
    ("source/05-ux-and-design.md", "the spec of every route, state, copy key, token and BEM block; it wins over any picture"),
    ("coverage.json", "one entry per route x state from 05, with its 05 section, en-US keys, screenshot files, status and how it was reached"),
    ("screens/today--default--1280x800--light.webp", "the main screen as it ships today, desktop"),
    ("screens/log--first-set--pixel7--light.webp", "the full-focus logging screen on a phone, the one used mid-workout"),
    ("screens/exercise--default--1280x800--dark.webp", "the richest data screen (stats, chart, table), dark theme"),
    ("current-tokens.json", "today's tokens (colour per theme, type, radius, spacing, breakpoints) in DTCG format with their CSS variable names"),
    ("components.md", "every BEM block with its stories, contact sheet and the screens it appears on"),
    ("source/0018-visual-direction.md", "why the current look is what it is (the ADR the redesign replaces)"),
    ("source/00-product.md", "who uses WTrain and for what"),
]

DESCRIBE = {
    "coverage.json": "Machine-readable map: every route x state in 05, its section, keys shown, files, status (captured / not-reproducible) with reason, notes where an API answer was edited to reach the state, and the BEM blocks present in the DOM.",
    "current-tokens.json": "Today's tokens from frontend/src/shared/ui/tokens.css in W3C Design Tokens (DTCG) format, light and dark.",
    "components.md": "Each BEM block from 05's two block tables: component, stories, contact sheet, screens.",
    "verification.md": "Independent check of 10 random coverage entries against their images.",
    "INDEX.md": "This file.",
    "source/tokens.css": "Copy of frontend/src/shared/ui/tokens.css.",
    "source/05-ux-and-design.md": "Copy of docs/spec/05-ux-and-design.md.",
    "source/00-product.md": "Copy of docs/spec/00-product.md.",
    "source/0018-visual-direction.md": "Copy of docs/adr/0018-visual-direction.md.",
    "source/0020-component-scoped-styles.md": "Copy of docs/adr/0020-component-scoped-styles.md.",
    "source/en-US.json": "Copy of internal/i18n/translation/en-US.json (every user-facing string; coverage.json keys point here).",
}


def main():
    cov = json.loads((OUT / "coverage.json").read_text())["entries"]
    counts = {}
    for e in cov:
        counts[e["status"]] = counts.get(e["status"], 0) + 1
    sb = json.loads((HERE / "results/storybook.json").read_text())
    L = ["# WTrain current-state capture", ""]
    L.append(
        "Everything a designer needs to see WTrain as it is before the dtf.ru-style redesign, without running it: "
        f"{len(cov)} route x state entries from docs/spec/05-ux-and-design.md ({', '.join(f'{v} {k}' for k, v in sorted(counts.items()))}), "
        f"each as a full-page screenshot at 1280x800 (desktop Chrome) and on Pixel 7, in light and dark; all {len(sb)} Storybook stories in light and dark with one contact sheet per component; "
        "today's tokens in DTCG format; a block-by-block component map; and copies of the specs they come from."
    )
    L.append("")
    L.append(
        "File names: `screens/<route>--<state>--<viewport>--<theme>.webp` (route names are the router's `name` values in 05's route table; viewport is `1280x800` or `pixel7`; theme `light` or `dark`). "
        "`storybook/<story-id>--<theme>.webp`, where the story id is Storybook's (`frontend/storybook-static/index.json`). "
        "Screens are full-page: the viewport was grown to the page height before each shot, so fixed bars (bottom navigation, action bar) sit at the page end and the side navigation spans the page. "
        "Pixel 7 shots are at its device pixel ratio (2.625, 1082 px wide); desktop at 1x; stories at 2x. The browser clock is pinned to the fixture's as-of instant (Sunday, December 13 2026, 09:00 UTC; profile zone Europe/Istanbul) unless an entry's note says otherwise."
    )
    L.append("")
    L.append("## Read these first")
    L.append("")
    for i, (f, why) in enumerate(READ_FIRST, 1):
        assert (OUT / f).exists() or f == "INDEX.md", f
        L.append(f"{i}. [{f}]({f}): {why}.")
    L.append("")
    L.append("## Top-level files")
    L.append("")
    for f in ["coverage.json", "current-tokens.json", "components.md", "verification.md", "INDEX.md"]:
        if (OUT / f).exists():
            L.append(f"- [{f}]({f}): {DESCRIBE[f]}")
    L.append("")
    L.append("## source/")
    L.append("")
    for p in sorted((OUT / "source").rglob("*")):
        if p.is_file():
            rel = p.relative_to(OUT).as_posix()
            d = DESCRIBE.get(rel, "Copy of docs/mockups/screenshots/ (the four static mockups at 390 and 1280 px).")
            L.append(f"- [{rel}]({rel}): {d}")
    L.append("")
    L.append("## screens/ (by coverage entry)")
    L.append("")
    for e in cov:
        if e["files"]:
            links = " · ".join(f"[{Path(f).stem.split('--', 2)[2]}]({f})" for f in e["files"])
            note = f" Note: {e['note']}" if e.get("note") else ""
            L.append(f"- `{e['id']}` ({e['section'].split(', ', 1)[1]}): {links}.{note}")
        else:
            L.append(f"- `{e['id']}`: {e['status']}: {e['reason']}")
    L.append("")
    L.append("## storybook/_sheets/ (one contact sheet per component)")
    L.append("")
    for p in sorted((OUT / "storybook/_sheets").glob("*.webp")):
        rel = p.relative_to(OUT).as_posix()
        L.append(f"- [{rel}]({rel})")
    L.append("")
    L.append("## storybook/ (every story)")
    L.append("")
    for s in sb:
        links = " · ".join(f"[{Path(f).stem.rsplit('--', 1)[1]}]({f})" for f in s["files"])
        L.append(f"- `{s['id']}` ({s['title']}, {s['name']}): {links}")
    L.append("")
    L.append("## scripts/")
    L.append("")
    L.append(
        "Throwaway tooling that produced the above (not part of the app): `gen_coverage.py` (coverage.json from 05), `capture.config.ts` and `specs/*.spec.ts` (Playwright capture of the app, reusing frontend/e2e/support/server.ts and seed.ts), "
        "`storybook.mjs` (every story), `finish.py` (PNG to WebP, results into coverage.json), `gen_tokens.py`, `gen_docs.py` (sheets and components.md), `gen_index.py` (this file), `BRIEF.md` (instructions given to the capture workers), and `results/` (per-shot outcomes). "
        "To rerun: `make build && make build-storybook`, then from frontend/ `npx playwright test -c ../design-capture/wtrain/scripts/capture.config.ts`, `node ../design-capture/wtrain/scripts/storybook.mjs`, then the Python scripts in the order above."
    )
    L.append("")
    (OUT / "INDEX.md").write_text("\n".join(L))
    print("INDEX.md written")


if __name__ == "__main__":
    main()
