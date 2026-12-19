"""motion catalogue rows from raw/motion/*.json (getAnimations samples) + stylesheet transition/keyframe inventory.
Writes raw/motion-catalogue.md (included into motion/motion.md). Usage: python3 -I gen_motion.py <research_dir> <css_motion_json>"""
import sys, os, json, re, collections, glob
root, cssm = sys.argv[1], sys.argv[2]
TRIG = {'hover-nav': 'pointer enters nav item', 'hover-button': 'pointer enters header button', 'hover-card': 'pointer over post card parts', 'show-more-post': 'click "Показать полностью"', 'show-more-headlines': 'click "Показать ещё"', 'nav-group-collapse': 'click group heading', 'dropdown-open-close': 'click date selector, then Esc', 'signin-modal-open-close': 'click "Войти", then Esc', 'search-open': 'click search, type, Esc', 'image-lightbox': 'click feed image, then Esc', 'header-scroll': 'wheel down 900 px, up 400 px', 'bottombar-scroll': 'wheel down 1200 px, up 500 px (390 px)', 'infinite-scroll': 'wheel to feed end', 'action-pill-appear': 'wheel down 1600 px on article, back up', 'theme-switch': 'click colour-scheme radios', 'tabbar-press': 'touch-press a tab bar item', 'theme-tile-select': 'pointer enters theme tile'}
lines = ['| Element | Trigger | Properties | Duration | Easing | Delay | Iterations | Clip |', '| --- | --- | --- | --- | --- | --- | --- | --- |']
for f in sorted(glob.glob(os.path.join(root, 'raw', 'motion', '*.json'))):
    r = json.load(open(f)); key = r['key']; clip = f'clips/{key}.webm'
    seen = collections.OrderedDict()
    for a in r.get('samples', []):
        # ambient animations that run on every page regardless of the action (skeleton pulse, loaders,
        # overlay scrollbar, promo shine, media fade-in while lazy images load) are listed once in motion.md instead
        if re.search(r'skeleton|dot-loader|os-scrollbar|HxI9YlyL|animated-image|spinner|andropov-video|^img\.|^video\.', a['target'] or '') or re.search(r'skeleton-loading|loader-pulse|_0qEj0pw2', a['name'] or ''): continue
        props = a['name'] or ','.join(sorted({k for kf in a.get('keyframes', []) for k in kf if k not in ('offset', 'easing')}))
        if a['type'] == 'CSSAnimation': props = f"@keyframes {a['name']}: " + ','.join(sorted({k for kf in a.get('keyframes', []) for k in kf if k not in ('offset', 'easing')}))
        k = (a['target'] or '?', props, a['duration'], a['easing'], a['delay'], a.get('iterations'))
        seen.setdefault(k, 0); seen[k] += 1
    if not seen: lines.append(f"| (no CSS animation or transition observed) | {TRIG.get(key.split('@')[0], key)} | {'scroll-linked or JS-driven' if 'scroll' in key else '-'} | - | - | - | - | [{key}.webm]({clip}) |")
    for (tg, props, dur, eas, dl, it), n in list(seen.items())[:14]:
        lines.append(f"| `{tg[:60]}` | {TRIG.get(key.split('@')[0], key)}{' @' + key.split('@')[1] if '@' in key else ''} | {props[:70]} | {dur} ms | `{eas}` | {dl} ms | {it if it != 1 else 1} | [{key}.webm]({clip}) |")
    if r.get('error'): lines.append(f"| capture error: {r['error'][:80]} | {key} | | | | | | |")
m = json.load(open(cssm))
dur = collections.Counter(); ease = collections.Counter(); prop = collections.Counter()
for t in m['transitions']:
    for part in re.split(r',(?![^(]*\))', t['value']):
        ds = re.findall(r'(\d*\.?\d+m?s)', part); es = re.findall(r'(cubic-bezier\([^)]*\)|ease-in-out|ease-out|ease-in|linear|\bease\b|steps\([^)]*\))', part)
        if t['prop'] == 'transition':
            w = part.strip().split(); prop[w[0] if w else '?'] += 1
            if ds: dur[ds[0]] += 1
            ease[es[0] if es else 'ease (default)'] += 1
        elif t['prop'] == 'transition-duration': [dur.update([d]) for d in ds]
        elif t['prop'] == 'transition-timing-function': [ease.update([e]) for e in es]
out = ['\n'.join(lines), '\n### Stylesheet inventory\n', f"{len(m['transitions'])} transition declarations, {len(m['animations'])} animation declarations and {len(m['keyframes'])} @keyframes rules in the captured CSS.\n",
       '| Transition duration | Declarations |', '| --- | --- |'] + [f'| {d} | {n} |' for d, n in dur.most_common()] + ['', '| Easing | Declarations |', '| --- | --- |'] + [f'| `{e}` | {n} |' for e, n in ease.most_common()] + ['', '| Transitioned property | Declarations |', '| --- | --- |'] + [f'| {p} | {n} |' for p, n in prop.most_common(20)]
out += ['', '| @keyframes | Keyframes (abridged) |', '| --- | --- |'] + [f"| `{k}` | `{v[:160].replace('|', '/')}` |" for k, v in m['keyframes'].items() if not k.startswith('cinema-branding')]
out += ['', '| Selector | Animation declaration |', '| --- | --- |'] + [f"| `{a['selector'][:90].replace('|', '/')}` | `{a['prop']}: {a['value'][:90]}` |" for a in m['animations'] if 'cinema' not in a['selector']]
out += ['', '| Selector | Transition declaration |', '| --- | --- |'] + [f"| `{t['selector'][:90].replace('|', '/')}` | `{t['prop']}: {t['value'][:110]}` |" for t in m['transitions']]
open(os.path.join(root, 'raw', 'motion-catalogue.md'), 'w').write('\n'.join(out) + '\n')
print('rows', len(lines) - 2)
