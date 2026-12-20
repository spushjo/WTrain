#!/usr/bin/env python3
"""Scripted checks of the specification package (docs/spec/PLAN.md, "Generated content and checks").

Standard library only, like tools/reference. Run from anywhere:

    python3 tools/speccheck/speccheck.py            # every check except Mermaid rendering
    python3 tools/speccheck/speccheck.py --mermaid  # also render every Mermaid block with mermaid-cli

Exit status 0 when every check passes, 1 otherwise. Each failure is printed as `check: detail`.
"""
from __future__ import annotations

import argparse
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SPEC = ROOT / "docs/spec"
FEATURES = ROOT / ".github/claude/feature_list.json"
SCHEMA = ROOT / ".github/claude/feature_list.schema.json"
TOKENS_CSS = ROOT / "frontend/src/shared/ui/tokens.css"  # ADR-0023: the app file is the source; the mockups use the design system's plain-CSS export
MERMAID_CLI = "@mermaid-js/mermaid-cli@12.2.0"
MILESTONES = ["M0", "M1", "M2", "M3", "M4", "M5", "M6"]

failures: list[str] = []


def fail(check: str, detail: str) -> None:
    failures.append(f"{check}: {detail}")


# ---------------------------------------------------------------- Markdown helpers

FENCE_RE = re.compile(r"^(```|~~~)")


def strip_fences(text: str) -> list[str]:
    """Lines outside fenced code blocks (``` and ~~~ fences, matched by their marker)."""
    out, fence = [], None
    for line in text.splitlines():
        m = FENCE_RE.match(line)
        if m:
            if fence is None:
                fence = m.group(1)
                continue
            if line.startswith(fence):
                fence = None
                continue
        if fence is None:
            out.append(line)
    return out


def github_slug(heading: str) -> str:
    s = heading.strip().lower()
    s = re.sub(r"[^\w\- ]", "", s)
    return s.replace(" ", "-")


def anchors(path: Path) -> set[str]:
    seen: dict[str, int] = {}
    result = set()
    for line in strip_fences(path.read_text()):
        m = re.match(r"^#{1,6} (.+?)\s*#*$", line)
        if not m:
            continue
        slug = github_slug(m.group(1))
        n = seen.get(slug, 0)
        seen[slug] = n + 1
        result.add(slug if n == 0 else f"{slug}-{n}")
    return result


_anchor_cache: dict[Path, set[str]] = {}


def resolve(ref: str, base: Path) -> str | None:
    """Return an error message if `ref` (path[#anchor], relative to base) does not resolve."""
    path_part, _, anchor = ref.partition("#")
    target = (base / path_part).resolve() if path_part else None
    if target is None:
        return None
    if not target.exists():
        return f"missing file {path_part}"
    if anchor and target.suffix == ".md":
        if target not in _anchor_cache:
            _anchor_cache[target] = anchors(target)
        if anchor not in _anchor_cache[target]:
            return f"no heading #{anchor} in {target.relative_to(ROOT)}"
    return None


def tables(lines: list[str]):
    """Yield (heading, header_cells, rows) for each Markdown table, with the nearest preceding heading."""
    heading, i = "", 0
    while i < len(lines):
        line = lines[i]
        h = re.match(r"^#{1,6} (.+)", line)
        if h:
            heading = h.group(1).strip()
        if line.startswith("|") and i + 1 < len(lines) and re.match(r"^\|\s*:?-{3}", lines[i + 1]):
            header = split_row(line)
            rows = []
            i += 2
            while i < len(lines) and lines[i].startswith("|"):
                rows.append(split_row(lines[i]))
                i += 1
            yield heading, header, rows
            continue
        i += 1


def split_row(line: str) -> list[str]:
    cells, cur, code = [], "", False
    body = line.strip()[1:-1] if line.strip().endswith("|") else line.strip()[1:]
    k = 0
    while k < len(body):
        ch = body[k]
        if ch == "`":
            code = not code
        if ch == "\\" and k + 1 < len(body) and body[k + 1] == "|":
            cur += "|"
            k += 2
            continue
        if ch == "|" and not code:
            cells.append(cur.strip())
            cur = ""
        else:
            cur += ch
        k += 1
    cells.append(cur.strip())
    return cells


# ---------------------------------------------------------------- JSON Schema (the subset the schema uses)

def validate(instance, schema, root, where="$"):
    if "$ref" in schema:
        ref = schema["$ref"]
        assert ref.startswith("#/$defs/"), ref
        return validate(instance, root["$defs"][ref.split("/")[-1]], root, where)
    errs = []
    t = schema.get("type")
    types = {"object": dict, "array": list, "string": str, "boolean": bool}
    if t and not isinstance(instance, types[t]):
        return [f"{where}: expected {t}"]
    if "const" in schema and instance != schema["const"]:
        errs.append(f"{where}: must be {schema['const']!r}")
    if "enum" in schema and instance not in schema["enum"]:
        errs.append(f"{where}: {instance!r} not in {schema['enum']}")
    if isinstance(instance, str):
        if len(instance) < schema.get("minLength", 0):
            errs.append(f"{where}: shorter than {schema['minLength']}")
        if "maxLength" in schema and len(instance) > schema["maxLength"]:
            errs.append(f"{where}: longer than {schema['maxLength']}")
        if "pattern" in schema and not re.search(schema["pattern"], instance):
            errs.append(f"{where}: {instance!r} does not match {schema['pattern']}")
    if isinstance(instance, list):
        if len(instance) < schema.get("minItems", 0):
            errs.append(f"{where}: fewer than {schema['minItems']} items")
        if schema.get("uniqueItems") and len({json.dumps(x, sort_keys=True) for x in instance}) != len(instance):
            errs.append(f"{where}: items are not unique")
        for n, item in enumerate(instance):
            errs += validate(item, schema.get("items", {}), root, f"{where}[{n}]")
    if isinstance(instance, dict):
        for key in schema.get("required", []):
            if key not in instance:
                errs.append(f"{where}: missing {key}")
        props = schema.get("properties", {})
        for key, val in instance.items():
            if key in props:
                errs += validate(val, props[key], root, f"{where}.{key}")
            elif schema.get("additionalProperties") is False:
                errs.append(f"{where}: unexpected property {key}")
    return errs


# ---------------------------------------------------------------- checks

def check_feature_list() -> list[dict]:
    schema = json.loads(SCHEMA.read_text())
    data = json.loads(FEATURES.read_text())
    for e in validate(data, schema, schema):
        fail("schema", e)
    try:
        import jsonschema  # optional cross-check with the reference validator
        for e in jsonschema.Draft202012Validator(schema).iter_errors(data):
            fail("schema(jsonschema)", f"{list(e.absolute_path)}: {e.message}")
    except ImportError:
        pass
    feats = data.get("features", [])
    ids = [f["id"] for f in feats]
    for dup in {i for i in ids if ids.count(i) > 1}:
        fail("ids", f"duplicate {dup}")
    pos = {f["id"]: n for n, f in enumerate(feats)}
    ms = {f["id"]: f["milestone"] for f in feats}
    for f in feats:
        if not f["acceptance"]:
            fail("acceptance", f"{f['id']} has none")
        if not f["tests_first"]:
            fail("tests_first", f"{f['id']} has none")
        for d in f["depends_on"]:
            if d not in pos:
                fail("depends_on", f"{f['id']} depends on unknown {d}")
            elif pos[d] >= pos[f["id"]]:
                fail("depends_on", f"{f['id']} depends on {d}, which comes later in the list")
            elif MILESTONES.index(ms[d]) > MILESTONES.index(f["milestone"]):
                fail("depends_on", f"{f['id']} ({f['milestone']}) depends on {d} in a later milestone ({ms[d]})")
        for ref in f["spec_refs"]:
            err = resolve(ref, ROOT)
            if err:
                fail("spec_refs", f"{f['id']}: {ref}: {err}")
    # cycle check (also implied by the ordering rule, kept explicit)
    graph = {f["id"]: f["depends_on"] for f in feats}
    state: dict[str, int] = {}

    def visit(n, stack):
        if state.get(n) == 1:
            fail("depends_on", "cycle " + " -> ".join(stack + [n]))
            return
        if state.get(n) == 2:
            return
        state[n] = 1
        for d in graph.get(n, []):
            visit(d, stack + [n])
        state[n] = 2

    for n in graph:
        visit(n, [])
    # milestones in non-decreasing order along the array (priority order follows milestones)
    last = 0
    for f in feats:
        m = MILESTONES.index(f["milestone"])
        if m < last:
            fail("order", f"{f['id']} ({f['milestone']}) comes after a feature of a later milestone")
        last = max(last, m)
    return feats


def check_endpoints(feats) -> None:
    """Each endpoint row names the feature that creates it; any feature using it must be that one or depend on it."""
    lines = strip_fences((SPEC / "04-api.md").read_text())
    by_id = {f["id"]: f for f in feats}

    def ancestors(fid, seen):
        for d in by_id[fid]["depends_on"]:
            if d in by_id and d not in seen:
                seen.add(d)
                ancestors(d, seen)
        return seen

    count = 0
    for _, header, rows in tables(lines):
        if header[:2] != ["Method", "Path"]:
            continue
        if header[-1] != "Feature":
            fail("endpoints", f"endpoint table {header} has no Feature column")
            continue
        for row in rows:
            method, path, owner = row[0], row[1].strip("`"), row[-1]
            count += 1
            pattern = re.compile(re.escape(f"{method} {path}") + r"(?![/\w{])")
            users = [f["id"] for f in feats if pattern.search(json.dumps(f["acceptance"]))]
            if owner not in by_id:
                fail("endpoints", f"{method} {path} names unknown feature {owner!r}")
                continue
            if owner not in users:
                fail("endpoints", f"{method} {path} belongs to {owner}, whose acceptance criteria never use it")
            for u in users:
                if u != owner and owner not in ancestors(u, set()):
                    fail("endpoints", f"{u} uses {method} {path}, which {owner} creates, without depending on {owner}")
    if count < 30:
        fail("endpoints", f"only {count} endpoint rows parsed from 04-api.md; the table format changed?")


def check_go_test_names(feats) -> None:
    """Two files of one Go package cannot declare the same top-level test function."""
    seen: dict[tuple[str, str], set[str]] = {}
    for f in feats:
        for t in f["tests_first"]:
            if t["file"].endswith("_test.go"):
                key = (str(Path(t["file"]).parent), t["name"].split("/")[0])
                seen.setdefault(key, set()).add(t["file"])
    for (pkg, name), files in sorted(seen.items()):
        if len(files) > 1:
            fail("tests_first", f"{name} is declared in {len(files)} files of {pkg}: {', '.join(sorted(files))}")


def check_fields(feats) -> None:
    ids = {f["id"] for f in feats}
    text = (SPEC / "01-domain-model.md").read_text()
    lines = strip_fences(text)
    justification = text.split("## Field usage justification", 1)[-1]
    n = 0
    for heading, header, rows in tables(lines):
        if not header or header[-1] != "Used by" or header[0] != "Field":
            continue
        table = heading.strip("`")
        for row in rows:
            n += 1
            field = row[0].strip("`")
            used = re.findall(r"F-\d{3}", row[-1])
            for u in used:
                if u not in ids:
                    fail("fields", f"{table}.{field} names {u}, which is not in feature_list.json")
            if not used and f"`{table}.{field}`" not in justification:
                fail("fields", f"{table}.{field} is used by no feature and not justified")
    if n < 60:
        fail("fields", f"only {n} data dictionary rows parsed; the table format changed?")


def check_feature_mentions(feats) -> None:
    ids = {f["id"] for f in feats}
    for p in list(ROOT.glob("docs/**/*.md")) + list((ROOT / ".github/claude").glob("*.md")):
        if not p.exists():
            continue
        for m in set(re.findall(r"\bF-\d{3}\b", p.read_text())):
            if m not in ids:
                fail("feature-mentions", f"{p.relative_to(ROOT)} mentions {m}, which is not in feature_list.json")


def check_links() -> None:
    files = list(ROOT.glob("docs/**/*.md")) + list((ROOT / ".github/claude").glob("*.md"))
    for p in files:
        if not p.exists() or "node_modules" in p.parts:
            continue
        for line in strip_fences(p.read_text()):
            for target in re.findall(r"\]\(([^)\s]+)\)", line):
                if re.match(r"^[a-z]+:", target):
                    continue
                if target.startswith("#"):
                    err = resolve(p.name + target, p.parent)
                else:
                    err = resolve(target, p.parent)
                if err:
                    fail("links", f"{p.relative_to(ROOT)}: ({target}) {err}")
    adr_numbers = {m.group(1) for f in (ROOT / "docs/adr").glob("*.md") if (m := re.match(r"(\d{4})-", f.name))}
    for p in files:
        if not p.exists():
            continue
        for n in set(re.findall(r"ADR-(\d{4})", p.read_text())):
            if n not in adr_numbers:
                fail("adr-refs", f"{p.relative_to(ROOT)} cites ADR-{n}, which does not exist")


def check_doc_headers() -> None:
    for p in sorted(SPEC.glob("*.md")) + sorted((ROOT / "docs/adr").glob("*.md")):
        head = "\n".join(p.read_text().splitlines()[:8])
        if "Read this when" not in head:
            fail("doc-header", f"{p.relative_to(ROOT)} lacks a 'Read this when' line near the top")


def check_reference() -> None:
    r = subprocess.run([sys.executable, str(ROOT / "tools/reference/reference.py"), "--check"], capture_output=True, text=True)
    if r.returncode != 0:
        fail("reference", (r.stdout + r.stderr).strip())


def check_tokens() -> None:
    # tokens.css (ADR-0023): a light block on :root and [data-theme="light"], a dark block, then per accent preset a light and a dark block
    # that set only the accent-dependent tokens. 05's colour table ("Token | Light | Dark") lists Classic; its preset table
    # ("Token | Preset | Light | Dark") lists what Contrast and Ember change.
    css = TOKENS_CSS.read_text().split("@theme")[0]
    blocks = {sel.strip(): dict(re.findall(r"(--wt-[a-z-]+):\s*([^;]+);", body))
              for sel, body in re.findall(r"([^{}]+)\{([^{}]*)\}", re.sub(r"/\*.*?\*/", "", css, flags=re.S))}
    light = next((b for s, b in blocks.items() if '[data-theme="light"]' in s and "data-accent" not in s), {})
    dark = blocks.get('[data-theme="dark"]', {})
    presets = {}
    for sel, body in blocks.items():
        m = re.search(r'data-accent="([a-z]+)"', sel)
        if m:
            presets.setdefault(m[1].capitalize(), {})["Dark" if sel.startswith('[data-theme="dark"]') else "Light"] = body
    if not light or not dark:
        fail("tokens", "could not find the light and dark blocks in tokens.css")
    lines = strip_fences((SPEC / "05-ux-and-design.md").read_text())
    seen, seen_preset = set(), set()
    for _, header, rows in tables(lines):
        if header[:3] == ["Token", "Light", "Dark"]:
            for row in rows:
                tok = row[0].strip("`")
                if not tok.startswith("--wt-"):
                    continue
                seen.add(tok)
                if light.get(tok) != row[1].strip("`") or dark.get(tok) != row[2].strip("`"):
                    fail("tokens", f"{tok}: doc says {row[1]} / {row[2]}, tokens.css says {light.get(tok)} / {dark.get(tok)}")
        if header[:4] == ["Token", "Preset", "Light", "Dark"]:
            for row in rows:
                tok, preset = row[0].strip("`"), row[1].strip()
                seen_preset.add((tok, preset))
                got = presets.get(preset, {})
                if got.get("Light", {}).get(tok) != row[2].strip("`") or got.get("Dark", {}).get(tok) != row[3].strip("`"):
                    fail("tokens", f"{tok} ({preset}): doc says {row[2]} / {row[3]}, tokens.css says "
                                   f"{got.get('Light', {}).get(tok)} / {got.get('Dark', {}).get(tok)}")
    for tok in set(light) - seen:
        fail("tokens", f"{tok} is in tokens.css but not in the 05-ux-and-design.md colour table")
    for preset, modes in presets.items():
        for tok in set(modes.get("Light", {})) | set(modes.get("Dark", {})):
            differs = modes.get("Light", {}).get(tok) != light.get(tok) or modes.get("Dark", {}).get(tok) != dark.get(tok)
            if differs and (tok, preset) not in seen_preset:
                fail("tokens", f"{tok} ({preset}) differs from Classic in tokens.css but is not in the 05-ux-and-design.md preset table")


def check_mermaid() -> None:
    blocks = []
    for p in sorted(ROOT.glob("docs/**/*.md")):
        if "node_modules" in p.parts:
            continue
        for n, m in enumerate(re.finditer(r"```mermaid\n(.*?)```", p.read_text(), re.S)):
            blocks.append((f"{p.relative_to(ROOT)}#{n + 1}", m.group(1)))
    npx = shutil.which("npx")
    if not npx:
        fail("mermaid", "npx not found; install Node to render Mermaid")
        return
    with tempfile.TemporaryDirectory() as tmp:
        cfg = Path(tmp) / "puppeteer.json"
        exe = os.environ.get("WTRAIN_CHROMIUM") or ("/opt/pw-browsers/chromium" if Path("/opt/pw-browsers/chromium").exists() else None)
        conf = {"args": ["--no-sandbox"]}
        if exe:
            conf["executablePath"] = exe
        else:
            # Rendering skips Puppeteer's download, so fetch its browser here; a cached one makes this a no-op.
            r = subprocess.run([npx, "--yes", "-p", MERMAID_CLI, "puppeteer", "browsers", "install", "chrome-headless-shell"],
                               capture_output=True, text=True, timeout=600)
            if r.returncode != 0:
                fail("mermaid", f"cannot install Puppeteer's chrome-headless-shell: {(r.stderr or r.stdout).strip().splitlines()[-1:]}")
                return
        cfg.write_text(json.dumps(conf))
        for name, src in blocks:
            inp, out = Path(tmp) / "in.mmd", Path(tmp) / "out.svg"
            inp.write_text(src)
            env = dict(os.environ, PUPPETEER_SKIP_DOWNLOAD="1")
            r = subprocess.run([npx, "--yes", "-p", MERMAID_CLI, "mmdc", "-q", "-i", str(inp), "-o", str(out), "-p", str(cfg)],
                               capture_output=True, text=True, timeout=300, env=env)
            if r.returncode != 0 or not out.exists():
                fail("mermaid", f"{name}: {(r.stderr or r.stdout).strip().splitlines()[-1:] }")
        print(f"speccheck: rendered {len(blocks)} Mermaid blocks")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--mermaid", action="store_true", help="also render every Mermaid block with mermaid-cli")
    args = ap.parse_args()
    feats = check_feature_list()
    check_endpoints(feats)
    check_go_test_names(feats)
    check_fields(feats)
    check_feature_mentions(feats)
    check_links()
    check_doc_headers()
    check_reference()
    check_tokens()
    if args.mermaid:
        check_mermaid()
    for f in failures:
        print(f)
    print(f"speccheck: {'FAIL' if failures else 'OK'} ({len(feats)} features, {len(failures)} problems)")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
