"""Aggregate raw/inventory/*.json into frequency-sorted inventories (per theme) and grid fits.
Writes raw/scales-data.json and prints a summary. Usage: python3 -I scales.py <research_dir>"""
import sys, os, json, re, collections
root = sys.argv[1]; inv_dir = os.path.join(root, 'raw', 'inventory')
agg = {t: collections.defaultdict(lambda: collections.defaultdict(lambda: {'n': 0, 'ex': set(), 'pages': set()})) for t in ('light', 'dark')}
files = sorted(f for f in os.listdir(inv_dir) if f.endswith('.json'))
for f in files:
    d = json.load(open(os.path.join(inv_dir, f))); t = d['theme']; page = f.split('--')[0]
    for bucket, vals in d['inv'].items():
        for k, v in vals.items():
            e = agg[t][bucket][k]; e['n'] += v['n']; e['ex'].update(v['ex']); e['pages'].add(page)
def rgb(s):
    m = re.search(r'rgba?\(([\d.]+),\s*([\d.]+),\s*([\d.]+)(?:,\s*([\d.]+))?\)', s)
    return tuple(float(x) for x in m.groups()[:3]) + ((float(m.group(4)) if m.group(4) else 1.0),) if m else None
def hexa(c): r, g, b, a = c; return '#%02X%02X%02X' % (round(r), round(g), round(b)) + ('' if a == 1 else ' @%.2f' % a)
def lum(c):
    def ch(v): v /= 255; return v / 12.92 if v <= 0.03928 else ((v + 0.055) / 1.055) ** 2.4
    return 0.2126 * ch(c[0]) + 0.7152 * ch(c[1]) + 0.0722 * ch(c[2])
def over(fg, bg):  # composite fg with alpha over opaque bg
    a = fg[3]; return tuple(fg[i] * a + bg[i] * (1 - a) for i in range(3)) + (1.0,)
def contrast(a, b): la, lb = lum(a), lum(b); return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
out = {'files': len(files), 'themes': {}}
for t in ('light', 'dark'):
    T = {}
    for bucket, vals in agg[t].items():
        T[bucket] = sorted(({'value': k, 'n': v['n'], 'examples': sorted(v['ex'])[:4], 'pages': sorted(v['pages'])} for k, v in vals.items()), key=lambda x: -x['n'])
    out['themes'][t] = T
# numeric scale fits
def px_values(entries, rx=r'(-?[\d.]+)px'):
    c = collections.Counter()
    for e in entries:
        for m in re.findall(rx, e['value']): c[float(m)] += e['n']
    return c
fits = {}
for t in ('light',):
    sp = collections.Counter()
    for e in out['themes'][t].get('spacing', []):
        v = float(re.search(r'(-?[\d.]+)px', e['value']).group(1)); sp[abs(v)] += e['n']
    for e in out['themes'][t].get('gap', []):
        m = re.search(r'([\d.]+)px', e['value']);
        if m: sp[float(m.group(1))] += e['n']
    tot = sum(sp.values())
    fits['spacing_values'] = sorted(([v, n] for v, n in sp.items()), key=lambda x: -x[1])
    for g in (2, 4, 6, 8, 10):
        on = sum(n for v, n in sp.items() if abs(v / g - round(v / g)) < 1e-6)
        fits[f'grid_{g}px_share'] = round(on / tot, 3) if tot else None
    rad = px_values(out['themes'][t].get('radius', []))
    fits['radius_values'] = sorted(([v, n] for v, n in rad.items()), key=lambda x: -x[1])
    fs = collections.Counter()
    for e in out['themes'][t].get('type', []):
        m = re.search(r' ([\d.]+)px/', e['value']); fs[float(m.group(1))] += e['n']
    fits['font_sizes'] = sorted(([v, n] for v, n in fs.items()), key=lambda x: -x[1])
out['fits'] = fits
# contrast of main text colors over the two main surfaces per theme
surf = {'light': {'background (gray-96)': (242, 242, 242, 1), 'content (gray-100)': (255, 255, 255, 1)}, 'dark': {'background (gray-20)': (22, 22, 23, 1), 'content (gray-26)': (35, 35, 36, 1)}}
con = {}
for t in ('light', 'dark'):
    rows = []
    for e in out['themes'][t].get('color', [])[:25]:
        c = rgb(e['value'].replace('text ', ''))
        if not c: continue
        row = {'color': hexa(c), 'raw': e['value'], 'n': e['n']}
        for sn, s in surf[t].items(): row[sn] = round(contrast(over(c, s), s), 2)
        rows.append(row)
    con[t] = rows
out['contrast'] = con
json.dump(out, open(os.path.join(root, 'raw', 'scales-data.json'), 'w'), indent=1, ensure_ascii=False)
print('files', len(files))
for k, v in fits.items(): print(k, v if not isinstance(v, list) else v[:24])
for t in ('light', 'dark'):
    print('==', t)
    for b in ('color', 'background', 'type', 'radius', 'shadow', 'border'):
        print(' --', b); [print('   ', e['n'], e['value'][:110], e['examples'][:2]) for e in out['themes'][t].get(b, [])[:14]]
    print(' -- contrast'); [print('   ', r) for r in con[t][:12]]
