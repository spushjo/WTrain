"""Render the frequency tables of scales.md from raw/scales-data.json.
Writes raw/scales-tables.md (included verbatim at the end of scales.md).
Usage: python3 -I gen_scales.py <research_dir>"""
import sys, os, json, re
root = sys.argv[1]
d = json.load(open(os.path.join(root, 'raw', 'scales-data.json')))

def hexify(s):
    def rep(m):
        r, g, b = (round(float(x)) for x in m.group(1, 2, 3))
        a = m.group(4)
        h = '#%02X%02X%02X' % (r, g, b)
        return h if a is None or float(a) == 1 else f'{h} @{float(a):.2f}'
    s = re.sub(r'color\(srgb ([\d.]+) ([\d.]+) ([\d.]+)(?: / ([\d.]+))?\)',
               lambda m: 'rgba(%s, %s, %s, %s)' % (*(float(x) * 255 for x in m.group(1, 2, 3)), m.group(4) or 1), s)
    return re.sub(r'rgba?\(([\d.]+),\s*([\d.]+),\s*([\d.]+)(?:,\s*([\d.]+))?\)', rep, s)

def table(bucket, limit, theme_list=('light', 'dark'), collapse_sides=False):
    out = []
    for t in theme_list:
        rows = d['themes'][t].get(bucket, [])
        if collapse_sides:  # border: merge identical top/right/bottom/left into one row
            merged = {}
            for e in rows:
                side, _, rest = e['value'].partition(' ')
                m = merged.setdefault(rest, {'value': rest, 'n': 0, 'sides': set(), 'examples': e['examples'], 'pages': e['pages']})
                m['n'] += e['n']; m['sides'].add(side)
            rows = sorted(merged.values(), key=lambda x: -x['n'])
        tot = sum(e['n'] for e in rows) or 1
        out.append(f'\n#### {bucket} ({t}), {len(rows)} distinct values, {tot} samples\n')
        out.append('| value | samples | share | pages | example element |')
        out.append('|---|---:|---:|---:|---|')
        for e in rows[:limit]:
            v = hexify(e['value']).replace('|', '\\|')
            if collapse_sides: v = f"{v} ({'/'.join(sorted(e['sides']))})"
            ex = (e['examples'] or [''])[0].replace('|', '\\|')
            out.append(f"| `{v}` | {e['n']} | {100 * e['n'] / tot:.1f}% | {len(e['pages'])} | `{ex[:60]}` |")
        if len(rows) > limit:
            out.append(f'\n{len(rows) - limit} rarer values omitted; full list in raw/scales-data.json.')
    return '\n'.join(out)

f = d['fits']
parts = ['# Frequency tables (generated)\n',
         f"Source: {d['files']} page inventories in raw/inventory (every visible element sampled once per capture; counts are element samples, not unique elements). Regenerate with `python3 -I scripts/scales.py . && python3 -I scripts/gen_scales.py .`.\n",
         '### Colours (text)', table('color', 12),
         '### Backgrounds', table('background', 20),
         '### Borders', table('border', 12, collapse_sides=True),
         '### Type combinations (family size/line-height weight letter-spacing)', table('type', 24),
         '### Spacing (padding and margin, per side)', table('spacing', 30, ('light',)),
         '### Gap', table('gap', 14, ('light',)),
         '### Radius', table('radius', 22, ('light',)),
         '### Shadows', table('shadow', 12),
         '### Opacity', table('opacity', 10, ('light',)),
         '### Backdrop filters', table('backdrop', 6, ('light', 'dark')),
         '### z-index (value, position)', table('zindex', 12, ('light',)),
         '\n### Numeric fits (light inventories)\n',
         '| grid | share of spacing+gap samples on grid |', '|---|---:|']
for g in (2, 4, 6, 8, 10):
    parts.append(f"| {g} px | {100 * f[f'grid_{g}px_share']:.1f}% |")
parts.append('\nSpacing values by frequency: ' + ', '.join(f'{v:g} ({n})' for v, n in f['spacing_values'][:30]))
parts.append('\nRadius values by frequency: ' + ', '.join(f'{v:g} ({n})' for v, n in f['radius_values'][:22]))
parts.append('\nFont sizes by frequency: ' + ', '.join(f'{v:g} ({n})' for v, n in f['font_sizes']))
open(os.path.join(root, 'raw', 'scales-tables.md'), 'w').write('\n'.join(parts) + '\n')
print('wrote raw/scales-tables.md')
