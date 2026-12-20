# Paths below are those of the design session that produced the mockups; set ROOT, the coverage.json path and the output folders before rerunning.
"""Builds every artboard of the WTrain redesign canvas.
Writes /home/claude/v2/canvas/project/*.dc.html, a local preview copy under /home/claude/v2/canvas/preview/, and plan.json."""
import json, os, re, sys, html as H
sys.path.insert(0, "/home/claude/v2/scripts")
import screens, directions

ROOT = "/home/claude/v2/canvas"
PROJ = f"{ROOT}/project"
PREV = f"{ROOT}/preview"
os.makedirs(PROJ, exist_ok=True); os.makedirs(PREV, exist_ok=True)
COV = json.load(open("/home/claude/capture/x/wtrain-design-capture/wtrain/coverage.json"))["entries"]
IDS = [e["id"] for e in COV]
ROUTE_NAME = {"login": "Login", "setup": "Setup", "today": "Today", "log": "Log session", "workout": "Workout", "history": "History", "exercises": "Exercises",
              "exercise-new": "New exercise", "exercise-edit": "Edit exercise", "exercise": "Exercise progress", "settings": "Settings", "security": "Security",
              "data": "Data", "not-found": "Not found"}

WF_CSS = """
.wf { filter: grayscale(1); }
.wf .app-shell, .wf .login { background: #FFFFFF; }
.wf .panel, .wf .workout-list__item, .wf .login__panel { background: #FFFFFF; box-shadow: inset 0 0 0 1px #8C8C8C; }
.wf .app-shell__header, .wf .nav-bar__list, .wf .action-bar, .wf .rest-timer { background: #FFFFFF; box-shadow: inset 0 0 0 1px #8C8C8C; backdrop-filter: none; }
.wf .button--primary { background: #404040; }
.wf .stat__value, .wf .stepper__value { color: #000000; }
.wf .chart__svg, .wf .week-bars__svg { opacity: .55; }
"""


def theme_attr(theme, preset="classic"):
    if preset == "classic":
        return theme
    return f"{preset}-{theme}"


def preset_fill(markup, theme):
    for p in ("classic", "contrast", "ember"):
        markup = markup.replace("{{ preset_%s }}" % p, theme if p == "classic" else f"{p}-{theme}")
    return markup


def frame(markup, width, theme, kind):
    markup = preset_fill(markup, theme)
    cls = "wt-frame wf" if kind == "wf" else "wt-frame"
    if width == 1280:
        style = "width: 100%; min-height: 800px; position: relative; transform: translateZ(0); overflow: hidden; background: var(--wt-bg); color: var(--wt-ink); font: var(--type-body)"
    else:
        style = f"width: {width}px; min-height: 844px; position: relative; transform: translateZ(0); overflow: hidden; background: var(--wt-bg); color: var(--wt-ink); font: var(--type-body)"
    return f'<div class="{cls}" data-theme="{theme}" style="{style}">{markup}</div>'


def dc(title, body, width, height, extra_css=""):
    return f"""<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>{H.escape(title)}</title>
<script src="./support.js"></script>
<link rel="stylesheet" href="ds/wtrain/tokens.css">
<link rel="stylesheet" href="ds/wtrain/components/bundle.css">
</head>
<body>
<x-dc>
<helmet>
<style>
body{{margin:0}}{extra_css}
</style>
</helmet>
{body}
</x-dc>
<script type="text/x-dc" data-dc-script data-props='{{"$preview":{{"width":{width},"height":{height}}}}}'>
class Component extends DCLogic {{
renderVals() {{
return {{}};
}}
}}
</script>
</body>
</html>
"""


def preview_html(title, body, extra_css=""):
    return f"""<!doctype html><html lang="en"><head><meta charset="utf-8"><title>{H.escape(title)}</title>
<link rel="stylesheet" href="file:///home/claude/v2/ds/project/tokens.css"><link rel="stylesheet" href="file:///home/claude/v2/ds/project/components/bundle.css">
<style>body{{margin:0}}{extra_css}</style></head><body>{body}</body></html>"""


plan = []


def add(fname, title, page, row, markup, width, theme, kind):
    body = frame(markup, width, theme, kind)
    css = WF_CSS if kind == "wf" else ""
    plan.append({"file": fname, "title": title, "page": page, "row": row, "width": width, "theme": theme, "kind": kind})
    open(f"{PREV}/{fname}.html", "w").write(preview_html(title, body, css))
    open(f"{PROJ}/{fname}.pending", "w").write(json.dumps({"title": title, "body": body, "css": css, "width": width}))


def fn(s):
    return re.sub(r"[^A-Za-z0-9_.-]", "-", s)


# ---- 3a wireframes: one per route at 390 and 1280
WF_ROUTES = ["login--idle", "setup--step2-profile", "today--default", "log--first-set", "workout--default", "history--default", "exercises--default",
             "exercise--default", "exercise-new--default", "settings--default", "security--default", "data--default", "not-found--default"]
for i in WF_ROUTES:
    r = i.split("--")[0]
    for w in (390, 1280):
        add(fn(f"3a-{r}-{w}.dc.html"), f"{ROUTE_NAME[r]} · wireframe · {w}", "p3a", ROUTE_NAME[r], screens.render(i), w, "light", "wf")

# ---- 3b directions
for d in directions.DIRS:
    add(fn(f"3b-{d['id']}.dc.html"), d["title"], "p3b", d["row"], d["markup"], 390, "light", "dir")

# ---- 3c hi-fi
HIFI = [("p3c1", "Today", ["today--default"]), ("p3c1", "Log session", ["log--first-set", "log--banner-offline"]),
        ("p3c2", "Exercise progress", ["exercise--default"]), ("p3c2", "History", ["history--default"]),
        ("p3c2", "Workout", ["workout--default", "workout--editing", "workout--delete-dialog"]),
        ("p3c3", "Other routes", ["login--idle", "setup--step1-password", "exercises--default", "exercise-new--default", "exercise-edit--default", "settings--default", "security--default", "data--default", "not-found--default"])]
HIFI_IDS = set()
for page, group, ids in HIFI:
    for i in ids:
        HIFI_IDS.add(i)
        r, st = i.split("--", 1)
        for w in (390, 1280):
            for t in ("light", "dark"):
                add(fn(f"3c-{i}-{w}-{t}.dc.html"), f"{ROUTE_NAME[r]} · {st} · {w} · {t}", page, f"{ROUTE_NAME[r]} · {st}", screens.render(i), w, t, "hifi")

# ---- 4 remaining states at 390 light
GROUP = {"login": "p4a", "setup": "p4a", "today": "p4b", "log": "p4c", "workout": "p4d", "history": "p4d", "exercises": "p4e", "exercise-new": "p4e", "exercise-edit": "p4e",
         "exercise": "p4e", "settings": "p4f", "security": "p4f", "data": "p4f", "not-found": "p4f"}
for i in IDS:
    if i in HIFI_IDS:
        continue
    r, st = i.split("--", 1)
    add(fn(f"4-{i}.dc.html"), f"{ROUTE_NAME[r]} · {st}", GROUP[r], ROUTE_NAME[r], screens.render(i), 390, "light", "state")

json.dump(plan, open(f"{ROOT}/plan.json", "w"), indent=1)
print(len(plan), "boards")
