"""INDEX.md: every file in the pack with its size and a one-line description.
Usage: python3 -I gen_index.py <research_dir>"""
import sys, os, re, fnmatch
root = sys.argv[1]
DESC = [
 ('README.md', 'Start here: principles, top tokens, read-first list, file map'),
 ('INDEX.md', 'This list'),
 ('design-tokens.json', 'Curated W3C DTCG tokens, light and dark, each with its source'),
 ('tokens-raw.json', 'Every CSS custom property per theme scope, @font-face names/weights, @media queries'),
 ('scales.md', 'Frequency inventories, inferred scales, grid fits, contrast'),
 ('layout.md', 'Grid per viewport, fixed/sticky elements, scroll behaviour, diagrams'),
 ('icons.md', 'Icon style described (no geometry)'),
 ('accessibility.md', 'Focus, keyboard, structure, targets, contrast; where WTrain must beat dtf'),
 ('gaps.md', 'What is not covered and why'),
 ('verification.md', 'Independent re-measurement of 15 random values'),
 ('research-notes.md', 'Running notes and settled hypotheses'),
 ('research-state.json', 'Status of every page, component state, motion item and document'),
 ('.gitignore', 'Keeps images and clips out of the public repository'),
 ('components/_sheets/*.png', 'Contact sheet: every captured state of one component, both themes'),
 ('components/*.md', 'Component: anatomy, state coverage, generated measurements'),
 ('components/*/*.webp', 'State crop <state>--<theme>--<target> at device scale 2'),
 ('motion/motion.md', 'Motion catalogue, tokens, stylesheet inventory'),
 ('motion/clips/*.webm', 'Screen recording of one motion scenario (VP9, <=10 s)'),
 ('motion/strips/*.times.json', 'Frame times (s) of the key-frame strip'),
 ('motion/strips/*.webp', 'Eight evenly spaced key frames of the clip'),
 ('pages/segments/*.webp', 'Native-scale viewport tile of a full page (s1 = first screen, s2 = second)'),
 ('pages/*.webp', 'Full-page screenshot <page>--<viewport>--<theme> (longest side <=1920)'),
 ('raw/inventory/*.json', 'Per-capture inventory of computed colours, type, spacing, radius, shadow, z-index'),
 ('raw/layout/*.json', 'Layout container boxes and positions per page and viewport'),
 ('raw/components/*.json', 'Component probe record: parts, states, diffs (one theme)'),
 ('raw/components-md/*.md', 'Generated measurement tables included in components/*.md'),
 ('raw/motion/*.json', 'Motion run: getAnimations samples, element position track, frame list'),
 ('raw/scales-data.json', 'Aggregated inventories and grid fits'),
 ('raw/scales-tables.md', 'Generated frequency tables (included in scales.md)'),
 ('raw/scales-narrative.md', 'Hand-written part of scales.md'),
 ('raw/motion-catalogue.md', 'Generated motion rows and stylesheet inventory (included in motion.md)'),
 ('raw/css-states.json', 'State rules (:hover, :active, --selected...) per BEM block from the stylesheets'),
 ('raw/icons.json', 'Rendered icons: size, colour, host (no geometry)'),
 ('raw/icon-symbols.json', 'Sprite symbol attribute statistics (no geometry)'),
 ('raw/a11y.json', 'Target sizes, tab walk, structure, reduced-motion survey'),
 ('raw/a11y-reduced-motion.json', 'Animations seen opening modal/search with and without reduced motion'),
 ('raw/tokens-measured.json', 'Measured tokens merged into design-tokens.json'),
 ('raw/*', 'Raw evidence'),
 ('scripts/verify/*', 'Verifier scripts (independent re-measurement)'),
 ('scripts/*.mjs', 'Playwright capture script'),
 ('scripts/*.py', 'Python post-processing script'),
 ('scripts/*', 'Toolkit file'),
]
def desc(rel):
    for pat, d in DESC:
        if fnmatch.fnmatch(rel, pat) and (pat.count('/') == rel.count('/') or pat.endswith('raw/*') or pat == 'scripts/*'):
            return d
    return ''
rows = []
for dp, dn, fn in os.walk(root):
    dn.sort()
    for f in sorted(fn):
        p = os.path.join(dp, f); rel = os.path.relpath(p, root)
        if rel.startswith('scripts/__pycache__'): continue
        rows.append((rel, os.path.getsize(p)))
rows.sort(key=lambda r: (r[0].count('/') > 0, r[0]))
total = sum(s for _, s in rows)
L = ['# Index', '', f'Every file in the pack ({len(rows)} files, {total / 1e6:.1f} MB). Images, clips and sheets are git-ignored and travel in the hand-over zip.', '', '| File | Size | What it is |', '|---|---:|---|']
for rel, s in rows:
    L.append(f'| [{rel}]({rel}) | {s / 1024:.0f} KB | {desc(rel)} |')
open(os.path.join(root, 'INDEX.md'), 'w').write('\n'.join(L) + '\n')
print('INDEX rows', len(rows), 'total MB', round(total / 1e6, 1))
