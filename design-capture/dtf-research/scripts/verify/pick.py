"""Pick 15 claims from the research pack at random, reproducibly, for independent re-measurement.

Usage (from the pack root):
    python3 -I scripts/verify/pick.py                 # seed = current Unix time
    python3 -I scripts/verify/pick.py --seed 1766170000 --exclude ID1,ID2   # reproduce / redraw

Candidates:
  * design-tokens.json: tokens with a concrete value whose $extensions.source names a CSS custom property
    resolved with getComputedStyle(:root), or a getComputedStyle(<selector>) on a page element. One claim per
    theme given in $extensions.modes (light only when no modes are given).
  * components/*.md, "Measurements (generated)" tables measured at 1440 or 390 px: one claim per row and field
    for Size (single value only), Padding, Radius, Background light/dark, Text colour light/dark and Font.
    Empty and "transparent" cells are skipped. Tables of overlay-only components (no page root) are skipped.

Selection: candidates are shuffled with random.Random(seed); a first pass walks the shuffled list and takes
claims that fill an unmet quota (>=4 colours, >=4 sizes/spacings/radii, >=3 typography, >=1 dark, >=1 light,
>=1 at 390 px, >=1 at 1440 px), a second pass fills up to 15. At most 2 claims per token group or table and
one claim per (table, part). Claims listed in --exclude are skipped (redraws) and the next in order is used.
Writes scripts/verify/picks.json and prints the picks.
"""
import argparse
import json
import os
import random
import re
import time

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), '..', '..'))
N = 15
OVERLAY_ONLY = {'modal', 'toast', 'dropdown', 'dropdown@comments', 'tooltip-popover'}


def token_claims():
    out = []
    d = json.load(open(os.path.join(ROOT, 'design-tokens.json')))

    def walk(o, path):
        if not isinstance(o, dict):
            return
        if '$value' in o:
            ext = o.get('$extensions', {})
            src = ext.get('source', '')
            typ = o.get('$type')
            m = re.search(r'custom property (--[\w-]+), resolved with getComputedStyle\(:root\)', src)
            e = re.search(r'getComputedStyle\((\.[\w-]+)[^)]*\)\.(\w+)', src)
            if m:
                how = {'kind': 'cssvar', 'var': m.group(1), 'url': '/'}
            elif e:
                how = {'kind': 'element', 'selector': e.group(1), 'prop': e.group(2), 'url': '/'}
            else:
                return
            if typ not in ('color', 'dimension', 'shadow'):
                return
            cat = 'colour' if typ == 'color' else ('size' if typ == 'dimension' else 'other')
            vp = 390 if '390 px' in src or '.tabbar' in src else 1440
            modes = ext.get('modes') or {'light': o['$value']}
            group = path.split('/')[0]
            for theme, val in modes.items():
                if isinstance(val, (dict, list)):
                    val = json.dumps(val)
                out.append({'id': f'token:{path}:{theme}', 'source': 'design-tokens.json', 'location': path + (f' ($extensions.modes.{theme})' if ext.get('modes') else ' ($value)'),
                            'group': 'token:' + group, 'element_key': f'token:{path}', 'category': cat, 'theme': theme, 'viewport': vp,
                            'field': 'value', 'value': val, 'how': how, 'pack_source': src})

    for k, v in d.items():
        if not k.startswith('$'):
            walk_children(v, k, walk)
    return out


def walk_children(o, path, walk):
    if isinstance(o, dict) and '$value' in o:
        walk(o, path)
        return
    if isinstance(o, dict):
        for k, v in o.items():
            if not k.startswith('$'):
                walk_children(v, path + '/' + k, walk)


def component_claims():
    out = []
    cdir = os.path.join(ROOT, 'components')
    for fn in sorted(os.listdir(cdir)):
        if not fn.endswith('.md'):
            continue
        text = open(os.path.join(cdir, fn), encoding='utf-8').read()
        if '## Measurements (generated)' not in text:
            continue
        text = text.split('## Measurements (generated)', 1)[1]
        for block in re.split(r'^### ', text, flags=re.M)[1:]:
            h = re.match(r'Measurements: `([^`]+)` \((\S+) at (\d+) px', block)
            if not h:
                continue
            table, url, vp = h.group(1), h.group(2), int(h.group(3))
            if vp not in (1440, 390) or table in OVERLAY_ONLY:
                continue
            lines = [l for l in block.splitlines() if l.startswith('|')]
            if not lines or not lines[0].startswith('| Part'):
                continue
            hdr = [c.strip() for c in lines[0].strip('|').split('|')]
            for line in lines[2:]:
                if line.startswith('| Target'):
                    break
                cells = [c.strip() for c in line.strip('|').split('|')]
                if len(cells) != len(hdr):
                    continue
                row = dict(zip(hdr, cells))
                part = row['Part']

                def add(field, val, cat, theme='light'):
                    if not val or val == 'transparent':
                        return
                    out.append({'id': f'comp:{table}:{part}:{field}', 'source': f'components/{fn}', 'location': f'table `{table}`, row `{part}`, column {field}',
                                'group': 'table:' + table, 'element_key': f'{table}:{part}', 'category': cat, 'theme': theme, 'viewport': vp,
                                'field': field, 'value': val, 'how': {'kind': 'part', 'table': table, 'part': part, 'url': url}})
                size = row.get('Size (px)', '')
                if size and ',' not in size:
                    add('Size (px)', size, 'size')
                add('Padding', row.get('Padding', ''), 'size')
                add('Radius', row.get('Radius', ''), 'size')
                for col, cat in (('Background (light / dark)', 'colour'), ('Text colour (light / dark)', 'colour')):
                    v = row.get(col, '')
                    if ' / ' in v:
                        lt, dk = v.split(' / ', 1)
                        add(col.split(' (')[0] + ' light', lt, cat, 'light')
                        add(col.split(' (')[0] + ' dark', dk, cat, 'dark')
                add('Font', row.get('Font size/line weight', ''), 'typography')
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--seed', type=int, default=None)
    ap.add_argument('--exclude', default='', help='comma-separated claim ids to redraw')
    a = ap.parse_args()
    seed = a.seed if a.seed is not None else int(time.time())
    exclude = {x for x in a.exclude.split(',') if x}
    cands = token_claims() + component_claims()
    cands.sort(key=lambda c: c['id'])
    rng = random.Random(seed)
    order = cands[:]
    rng.shuffle(order)

    picked, per_group, keys = [], {}, set()
    need = {'colour': 4, 'size': 4, 'typography': 3}
    flags = {'dark': 1, 'light': 1, 390: 1, 1440: 1}

    def ok(c):
        return c['id'] not in exclude and per_group.get(c['group'], 0) < 2 and c['element_key'] not in keys

    def take(c):
        picked.append(c)
        per_group[c['group']] = per_group.get(c['group'], 0) + 1
        keys.add(c['element_key'])
        if c['category'] in need:
            need[c['category']] -= 1
        flags[c['theme']] = flags.get(c['theme'], 0) - 1
        flags[c['viewport']] = flags.get(c['viewport'], 0) - 1

    for c in order:  # pass 1: fill quotas
        if len(picked) >= N:
            break
        useful = need.get(c['category'], 0) > 0 or flags.get(c['theme'], 0) > 0 or flags.get(c['viewport'], 0) > 0
        if useful and ok(c):
            take(c)
    for c in order:  # pass 2: fill to N
        if len(picked) >= N:
            break
        if c not in picked and ok(c):
            take(c)
    rank = {c['id']: i for i, c in enumerate(order)}
    picked.sort(key=lambda c: rank[c['id']])
    for i, c in enumerate(picked, 1):
        c['n'] = i
    res = {'seed': seed, 'generated': time.strftime('%Y-%m-%d %H:%M:%S UTC', time.gmtime()), 'candidates': len(cands),
           'excluded_redraws': sorted(exclude), 'picks': picked}
    json.dump(res, open(os.path.join(os.path.dirname(os.path.abspath(__file__)), 'picks.json'), 'w'), indent=1, ensure_ascii=False)
    print(f'seed {seed}; {len(cands)} candidates; picked {len(picked)}' + (f'; redrawn: {sorted(exclude)}' if exclude else ''))
    for c in picked:
        print(f"{c['n']:2d}. [{c['category']}, {c['theme']}, {c['viewport']}] {c['id']} = {c['value']}  ({c['how']['url']})")


if __name__ == '__main__':
    main()
