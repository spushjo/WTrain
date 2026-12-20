#!/usr/bin/env python3
"""frontend/src/shared/ui/tokens.css -> ../current-tokens.json in W3C Design Tokens (DTCG 2025.10) format.

Layout: `color` holds one token per colour with the light value as $value and both themes under
$extensions["org.wtrain"].modes; `light` and `dark` repeat the colours as plain per-theme groups for
tools that read one set at a time. Every token names its CSS variable and Tailwind utility stem in
$extensions["org.wtrain"], so old names can be mapped onto new values. Descriptions are 05's "Use" column.
"""
import json
import re
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
CSS = (ROOT / "frontend/src/shared/ui/tokens.css").read_text()
SPEC = (ROOT / "docs/spec/05-ux-and-design.md").read_text()

USE = {}
for m in re.finditer(r"^\| `(--[\w-]+)`(?: / `?(\w+)`?)*.*$", SPEC, re.M):
    cells = [c.strip() for c in m.group(0).strip("|").split("|")]
    USE[cells[0].strip("`").split("`")[0]] = cells[-1]


def block(selector_re):
    m = re.search(selector_re + r"\s*\{(.*?)\n\}", CSS, re.S)
    return dict(re.findall(r"(--[\w*-]+):\s*([^;]+);", m.group(1)))


light = block(r":root,\s*\[data-theme=\"light\"\]")
dark = block(r"\[data-theme=\"dark\"\]")
inline = block(r"@theme inline")
theme = block(r"@theme(?! inline)")


def color(v):
    v = v.strip()
    if v.startswith("#"):
        h = v[1:]
        if len(h) == 3:
            h = "".join(c * 2 for c in h)
        comps = [round(int(h[i : i + 2], 16) / 255, 4) for i in (0, 2, 4)]
        return {"colorSpace": "srgb", "components": comps, "alpha": 1, "hex": "#" + h.lower()}
    m = re.match(r"rgb\((\d+) (\d+) (\d+) / (\d+)%\)", v)
    if m:
        r, g, b, a = (int(x) for x in m.groups())
        return {
            "colorSpace": "srgb",
            "components": [round(r / 255, 4), round(g / 255, 4), round(b / 255, 4)],
            "alpha": a / 100,
            "hex": "#%02x%02x%02x" % (r, g, b),
        }
    raise ValueError(v)


def dim(v):
    m = re.match(r"([\d.]+)(rem|px|em)$", v.strip())
    return {"value": float(m.group(1)), "unit": m.group(2)}


def ext(css_var, tailwind=None, **more):
    d = {"cssVariable": css_var}
    if tailwind:
        d["tailwind"] = tailwind
    d.update(more)
    return {"org.wtrain": d}


out = {
    "$description": "WTrain design tokens as of this capture, converted from frontend/src/shared/ui/tokens.css (verbatim copy in source/tokens.css). Light is the default theme; dark is selected by data-theme=\"dark\" on <html>.",
    "color": {},
    "light": {"color": {}},
    "dark": {"color": {}},
}
tw_of = {v.strip()[4:-1]: k for k, v in inline.items() if k.startswith("--color-") and v.strip().startswith("var(")}
for name, lv in light.items():
    if name == "--wt-shadow-color":
        pass
    key = name[len("--wt-"):]
    tw = tw_of.get(name)
    stem = tw[len("--color-"):] if tw else None
    out["color"][key] = {
        "$type": "color",
        "$value": color(lv),
        "$description": USE.get(name, ""),
        "$extensions": ext(
            name,
            f"{tw} (bg-{stem}, text-{stem}, border-{stem})" if tw else None,
            modes={"light": color(lv), "dark": color(dark[name])},
            source={"light": lv.strip(), "dark": dark[name].strip()},
        ),
    }
    out["light"]["color"][key] = {"$type": "color", "$value": color(lv), "$extensions": ext(name)}
    out["dark"]["color"][key] = {"$type": "color", "$value": color(dark[name]), "$extensions": ext(name)}

out["shadow"] = {
    "raised": {
        "$type": "shadow",
        "$value": {"color": "{color.shadow-color}", "offsetX": {"value": 0, "unit": "px"}, "offsetY": {"value": 2, "unit": "px"}, "blur": {"value": 6, "unit": "px"}, "spread": {"value": -2, "unit": "px"}},
        "$description": "Menus only",
        "$extensions": ext("--shadow-raised", "shadow-raised", source=inline["--shadow-raised"].strip()),
    },
    "overlay": {
        "$type": "shadow",
        "$value": {"color": "{color.shadow-color}", "offsetX": {"value": 0, "unit": "px"}, "offsetY": {"value": 12, "unit": "px"}, "blur": {"value": 32, "unit": "px"}, "spread": {"value": -8, "unit": "px"}},
        "$description": "Dialogs only",
        "$extensions": ext("--shadow-overlay", "shadow-overlay", source=inline["--shadow-overlay"].strip()),
    },
}

fam = lambda v: [f.strip().strip('"') for f in v.split(",")]  # noqa: E731
out["font"] = {
    "family": {
        "display": {"$type": "fontFamily", "$value": fam(theme["--font-display"]), "$description": USE.get("--font-display", "") + " Weight 600 (SemiBold).", "$extensions": ext("--font-display", "font-display")},
        "body": {"$type": "fontFamily", "$value": fam(theme["--font-body"]), "$description": USE.get("--font-body", "") + " Weights 400 and 700; tabular figures where numbers line up.", "$extensions": ext("--font-body", "font-body")},
    },
    "weight": {
        k.split("-")[-1]: {"$type": "fontWeight", "$value": int(v), "$extensions": ext(k, "font-" + k.split("-")[-1])}
        for k, v in theme.items()
        if k.startswith("--font-weight-") and "*" not in k
    },
    "size": {},
    "lineHeight": {},
}
uses = {"xs": "Axis labels, captions", "sm": "Labels, meta lines, table cells", "base": "Body", "lg": "Emphasised body, list names", "xl": "Panel titles", "2xl": "Stat values, days in since-list", "3xl": "Page titles, stepper value", "hero": "The one hero number per screen"}
for k, v in theme.items():
    m = re.match(r"--text-([\w]+)$", k)
    if m and "*" not in k:
        s = m.group(1)
        out["font"]["size"][s] = {"$type": "dimension", "$value": dim(v), "$description": uses.get(s, ""), "$extensions": ext(k, "text-" + s)}
        lh = theme[f"--text-{s}--line-height"]
        out["font"]["lineHeight"][s] = {"$type": "dimension", "$value": dim(lh), "$extensions": ext(f"--text-{s}--line-height", "text-" + s)}
out["typography"] = {
    s: {
        "$type": "typography",
        "$value": {
            "fontFamily": "{font.family.display}" if s in ("xl", "3xl") else "{font.family.body}",
            "fontSize": f"{{font.size.{s}}}",
            "lineHeight": f"{{font.lineHeight.{s}}}",
            "fontWeight": "{font.weight.semibold}" if s in ("xl", "3xl") else "{font.weight.regular}",
            "letterSpacing": {"value": 0, "unit": "em"},
        },
        "$description": uses[s] + (" (display face for page and panel titles; numbers at this size use the body face)" if s in ("xl", "3xl") else ""),
    }
    for s in uses
}
out["letterSpacing"] = {"label": {"$type": "dimension", "$value": dim(theme["--tracking-label"]), "$description": USE.get("--tracking-label", ""), "$extensions": ext("--tracking-label", "tracking-label")}}
out["radius"] = {
    k.split("-")[-1]: {"$type": "dimension", "$value": dim(v), "$description": {"sm": "Badges and bars", "md": "Controls", "lg": "Panels"}[k.split("-")[-1]], "$extensions": ext(k, "rounded-" + k.split("-")[-1])}
    for k, v in theme.items()
    if k.startswith("--radius-") and "*" not in k
}
out["spacing"] = {"unit": {"$type": "dimension", "$value": dim(theme["--spacing"]), "$description": "The spacing unit; p-4 is 1rem (multiples of 0.25rem)", "$extensions": ext("--spacing", "p-*, m-*, gap-*")}}
out["breakpoint"] = {
    k.split("-")[-1]: {"$type": "dimension", "$value": dim(v), "$description": USE.get(k, ""), "$extensions": ext(k, k.split("-")[-1] + ":")}
    for k, v in theme.items()
    if k.startswith("--breakpoint-") and "*" not in k
}
out["easing"] = {"out": {"$type": "cubicBezier", "$value": [0.2, 0, 0, 1], "$description": USE.get("--ease-out", ""), "$extensions": ext("--ease-out", "ease-out")}}
out["duration"] = {"transition": {"$type": "duration", "$value": {"value": 150, "unit": "ms"}, "$description": "All transitions; removed under prefers-reduced-motion (05, Accessibility). Not a CSS variable."}}

(HERE.parent / "current-tokens.json").write_text(json.dumps(out, indent=2, ensure_ascii=False) + "\n")
print("colors:", len(out["color"]), "sizes:", len(out["font"]["size"]))
