"""Build the per-viewport layout table from raw/layout/*.json (light). Prints markdown rows.
Usage: python3 -I layout.py <research_dir> [page]"""
import sys, os, json
root = sys.argv[1]; page = sys.argv[2] if len(sys.argv) > 2 else 'home-popular'
rows = []
for vp in (1920, 1440, 1280, 1024, 768, 390, 360):
    f = os.path.join(root, 'raw', 'layout', f'{page}--{vp}.json')
    if not os.path.exists(f): rows.append(f'| {vp} | (not captured yet) |'); continue
    d = json.load(open(f))
    def box(k):
        b = d.get(k); return b if b and b.get('w') else None
    L, al, v, ar, h, tb, tbi = box('layout'), box('asideLeft'), box('view'), box('asideRight'), box('header'), d.get('tabbar'), box('tabbarInner')
    cols = [n for n, b in (('left nav', al), ('main', v), ('right rail', ar)) if b]
    gut = []
    if al and v: gut.append(round(v['x'] - (al['x'] + al['w']), 1))
    if v and ar: gut.append(round(ar['x'] - (v['x'] + v['w']), 1))
    side = round(L['x'], 1) if L else None
    rows.append('| {vp} | {n} ({cols}) | {widths} | {gut} | {maxw} | {side} | {grid} | header {hh} px {hp}{hz} | {tab} |'.format(
        vp=vp, n=len(cols), cols=', '.join(cols), widths=' / '.join(str(round(b['w'], 1)) for b in (al, v, ar) if b),
        gut=' / '.join(map(str, gut)) or '-', maxw=L['maxW'] if L else '-', side=side, grid=L['gridCols'] if L else '-',
        hh=h['h'] if h else '-', hp=h['position'] if h else '', hz=(' z' + h['z']) if h else '',
        tab=(f"{tbi['w']}x{tbi['h']} at y={round(tbi['y'],1)} ({tb['position']}, pad {tb['padL']}/{tb['padR']}, z{tb['z']})" if tbi else 'hidden')))
print('| Viewport | Columns | Column widths (px) | Gutters (px) | Max width | Side offset (px) | Grid template | Header | Bottom tab bar |')
print('| --- | --- | --- | --- | --- | --- | --- | --- | --- |')
print('\n'.join(rows))
