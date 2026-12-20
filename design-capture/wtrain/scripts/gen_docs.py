#!/usr/bin/env python3
"""Builds storybook/_sheets/<component>.webp (one contact sheet per Storybook component: a row per
story, light on the left, dark on the right) and components.md (each BEM block of 05's two block
tables with its stories, the screens it appears on and its sheet). Run after storybook.mjs and finish.py.
"""
import json
import re
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

HERE = Path(__file__).resolve().parent
OUT = HERE.parent
ROOT = HERE.parents[2]
SHEETS = OUT / "storybook/_sheets"
SHEETS.mkdir(parents=True, exist_ok=True)
COL_W = 640  # CSS width of one theme frame at 1280 px
GAP = 16
LABEL_H = 44
MAX_H = 16000

FONT_PATHS = [
    ROOT / "frontend/node_modules/@fontsource/atkinson-hyperlegible-next/files",
]


def font(size):
    for d in FONT_PATHS:
        for f in sorted(d.glob("*latin-700-normal.woff")) if d.exists() else []:
            try:
                return ImageFont.truetype(str(f), size)
            except OSError:
                pass
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf", "/usr/share/fonts/dejavu/DejaVuSans-Bold.ttf"]:
        if Path(p).exists():
            return ImageFont.truetype(p, size)
    return ImageFont.load_default()


F = font(22)
F_SMALL = font(16)


def slug(title):
    return title.replace("/", "--")


def component_of(title):
    return title.split("/")[-1]


def build_sheets(stories):
    by_title = {}
    for s in stories:
        by_title.setdefault(s["title"], []).append(s)
    sheets = {}
    for title, group in sorted(by_title.items()):
        rows = []
        for s in group:
            imgs = []
            for theme in ("light", "dark"):
                p = OUT / f"storybook/{s['id']}--{theme}.webp"
                if not p.exists():
                    imgs.append(None)
                    continue
                im = Image.open(p).convert("RGB")
                w = COL_W
                h = max(1, round(im.height * w / im.width))
                imgs.append(im.resize((w, h), Image.LANCZOS))
            if any(imgs):
                rows.append((s, imgs))
        pages, cur, cur_h = [], [], 0
        for row in rows:
            rh = LABEL_H + max(i.height for i in row[1] if i) + GAP
            if cur and cur_h + rh > MAX_H:
                pages.append(cur)
                cur, cur_h = [], 0
            cur.append(row)
            cur_h += rh
        if cur:
            pages.append(cur)
        names = []
        for n, page in enumerate(pages, 1):
            width = COL_W * 2 + GAP * 3
            height = 60 + sum(LABEL_H + max(i.height for i in r[1] if i) + GAP for r in page)
            sheet = Image.new("RGB", (width, min(height, 16383)), "#9aa0a6")
            d = ImageDraw.Draw(sheet)
            head = f"{title}  ({len(rows)} stories; light | dark)" + (f"  page {n}/{len(pages)}" if len(pages) > 1 else "")
            d.text((GAP, 18), head, fill="#000", font=F)
            y = 60
            for s, imgs in page:
                d.text((GAP, y + 10), f"{s['name']}   ·   {s['id']}", fill="#000", font=F_SMALL)
                y += LABEL_H
                for k, im in enumerate(imgs):
                    if im:
                        sheet.paste(im, (GAP + k * (COL_W + GAP), y))
                y += max(i.height for i in imgs if i) + GAP
            name = f"{slug(title)}" + (f"--{n}" if len(pages) > 1 else "") + ".webp"
            sheet.save(SHEETS / name, "WEBP", quality=78, method=6)
            names.append(f"storybook/_sheets/{name}")
        sheets[title] = names
    return sheets


def block_tables():
    spec = (ROOT / "docs/spec/05-ux-and-design.md").read_text()
    sec = spec.split("## Components and BEM blocks", 1)[1].split("## Responsive rules", 1)[0]
    blocks = []
    table = 0
    for line in sec.splitlines():
        if line.startswith("| Block |"):
            table += 1
            continue
        if not line.startswith("| `"):
            continue
        cells = [c.strip() for c in line.strip().strip("|").split("|")]
        name = cells[0].strip("`")
        comps = re.findall(r"`(\w+)\.vue`", line)
        if table == 1:
            detail, slice_, feature, used = cells[1], cells[3], cells[4], cells[5]
        else:
            detail, slice_, feature, used = cells[1], cells[3], cells[4], ""
        blocks.append({"block": name, "table": table, "detail": detail, "components": comps, "slice": slice_, "feature": feature, "used_on": used})
    return blocks


def main():
    stories = json.loads((HERE / "results/storybook.json").read_text())
    sheets = build_sheets([s for s in stories if s["status"] == "captured"])
    cov = json.loads((OUT / "coverage.json").read_text())["entries"]
    lines = [
        "# Components (BEM blocks)",
        "",
        "Every block in the two block tables of `docs/spec/05-ux-and-design.md`, \"Components and BEM blocks\" (the first table: blocks proven in the mockups; the second: blocks the app needs that the mockups do not show). For each: its Vue component, its Storybook stories (images in `storybook/`, `<story-id>--light.webp` and `--dark.webp`), its contact sheet, and the captured screens on which the block is present in the DOM (from `coverage.json` → `blocks`; each screen exists as `screens/<id>--{1280x800,pixel7}--{light,dark}.webp`).",
        "",
    ]
    story_ids = {s["id"] for s in stories}
    used_titles = set()
    for b in block_tables():
        lines.append(f"## `{b['block']}`")
        lines.append("")
        comp = ", ".join(f"`{c}.vue`" for c in b["components"]) or "none"
        lines.append(f"Component {comp} in {b['slice']} ({b['feature']}). 05 table {b['table']}: {b['detail']}." + (f" 05 says it is used on: {b['used_on']}." if b["used_on"] else ""))
        lines.append("")
        missing = [c for c in b["components"] if not list((ROOT / "frontend/src").rglob(f"{c}.vue"))]
        if missing:
            lines.append("Not in the codebase: " + ", ".join(f"`{c}.vue`" for c in missing) + " does not exist under frontend/src (05 lists it for a later feature), so there is nothing to capture.")
            lines.append("")
        mine = [s for s in stories if component_of(s["title"]) in b["components"]]
        if mine:
            titles = sorted({s["title"] for s in mine})
            used_titles.update(titles)
            sheet_links = [f"[{Path(x).name}]({x})" for t in titles for x in sheets.get(t, [])]
            lines.append("Contact sheet: " + ", ".join(sheet_links) + ".")
            lines.append("")
            lines.append("Stories: " + ", ".join(f"`{s['id']}`" for s in mine) + ".")
        else:
            lines.append("Stories: none (no Storybook story renders this component on its own; see the screens).")
        lines.append("")
        screens = [e["id"] for e in cov if b["block"] in e.get("blocks", [])]
        if screens:
            lines.append(f"Screens ({len(screens)}): " + ", ".join(f"`{s}`" for s in screens) + ".")
        else:
            lines.append("Screens: not seen in the DOM of any captured screen.")
        lines.append("")
    rest = sorted({s["title"] for s in stories} - used_titles)
    if rest:
        lines.append("## Stories of components that are not a block in 05's tables")
        lines.append("")
        lines.append("These components compose blocks above (their root class is another component's block or a page-local block).")
        lines.append("")
        for t in rest:
            ids = [s["id"] for s in stories if s["title"] == t]
            sh = ", ".join(f"[{Path(x).name}]({x})" for x in sheets.get(t, []))
            lines.append(f"- `{t}`: {len(ids)} stories; sheet {sh}.")
        lines.append("")
    (OUT / "components.md").write_text("\n".join(lines))
    print(f"{sum(len(v) for v in sheets.values())} sheets, components.md with {len(block_tables())} blocks; {len(story_ids)} stories")


if __name__ == "__main__":
    main()
