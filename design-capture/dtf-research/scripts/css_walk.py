"""Walk captured dtf stylesheets: custom properties per scope, @font-face (names/weights only),
@media breakpoints, transitions and @keyframes. Usage: python3 -I css_walk.py <css_dir> <out_dir>"""
import re, sys, json, os, collections


def strip_comments(t): return re.sub(r'/\*.*?\*/', '', t, flags=re.S)

def blocks(text, ctx=()):
    """Yield (context_tuple, selector, body) recursively through at-rules."""
    i, n = 0, len(text)
    while i < n:
        j = text.find('{', i)
        if j < 0: return
        head = text[i:j].strip()
        depth, k = 1, j + 1
        while k < n and depth:
            if text[k] == '{': depth += 1
            elif text[k] == '}': depth -= 1
            k += 1
        body = text[j + 1:k - 1]
        if head.startswith('@media') or head.startswith('@supports') or head.startswith('@layer') or head.startswith('@container'):
            yield from blocks(body, ctx + (head,))
        elif head.startswith('@keyframes') or head.startswith('@-webkit-keyframes'):
            yield (ctx, head, body)
        else:
            if '{' in body:  # nested CSS
                inner = re.sub(r'[^{}]*\{[^{}]*\}', '', body)
                yield (ctx, head, inner)
                for c2, s2, b2 in blocks(body, ctx):
                    yield (c2, head + ' >> ' + s2, b2)
            else:
                yield (ctx, head, body)
        i = k

def decls(body):
    out = []
    for d in re.split(r';(?![^(]*\))', body):
        if ':' in d:
            p, v = d.split(':', 1); out.append((p.strip(), v.strip()))
    return out


if __name__ == '__main__':
    css_dir, out_dir = sys.argv[1], sys.argv[2]
    files = sorted(f for f in os.listdir(css_dir) if f.endswith('.css'))
    props = collections.defaultdict(dict)  # scope -> {prop: value}
    fontfaces, medias, transitions, keyframes, anims = set(), collections.Counter(), [], {}, []
    prop_usage = collections.Counter()
    for f in files:
        t = strip_comments(open(os.path.join(css_dir, f), encoding='utf-8', errors='replace').read())
        for m in re.finditer(r'@media([^{]+)\{', t): medias[re.sub(r'\s+', ' ', m.group(1).strip())] += 1
        for m in re.finditer(r'var\((--[\w-]+)', t): prop_usage[m.group(1)] += 1
        for ctx, sel, body in blocks(t):
            sel = re.sub(r'\s+', ' ', sel)
            if sel.startswith('@font-face'):
                d = dict(decls(body)); fontfaces.add((d.get('font-family', '').strip('\'"'), d.get('font-weight', ''), d.get('font-style', 'normal'), f))
                continue
            if sel.startswith('@keyframes') or sel.startswith('@-webkit-keyframes'):
                keyframes[sel.split()[1]] = re.sub(r'\s+', ' ', body.strip())[:600]; continue
            scope = (' @ '.join(ctx) + ' :: ' if ctx else '') + sel
            for p, v in decls(body):
                if p.startswith('--'): props[scope][p] = v
                if p in ('transition', 'transition-property', 'transition-duration', 'transition-timing-function', 'transition-delay'):
                    transitions.append({'selector': scope[:200], 'prop': p, 'value': v, 'file': f})
                if p in ('animation', 'animation-name', 'animation-duration', 'animation-timing-function'):
                    anims.append({'selector': scope[:200], 'prop': p, 'value': v, 'file': f})

    os.makedirs(out_dir, exist_ok=True)
    json.dump({'custom_properties_by_scope': props, 'var_usage_counts': prop_usage.most_common()}, open(os.path.join(out_dir, 'css-props.json'), 'w'), indent=1, ensure_ascii=False)
    json.dump({'font_faces': sorted(fontfaces), 'media': medias.most_common()}, open(os.path.join(out_dir, 'css-fonts-media.json'), 'w'), indent=1, ensure_ascii=False)
    json.dump({'transitions': transitions, 'animations': anims, 'keyframes': keyframes}, open(os.path.join(out_dir, 'css-motion.json'), 'w'), indent=1, ensure_ascii=False)
    print('files', files)
    print('scopes with custom props', len(props), 'total props', sum(len(v) for v in props.values()))
    for s, v in sorted(props.items(), key=lambda x: -len(x[1]))[:25]: print(f'{len(v):4d}  {s[:150]}')
    print('fontfaces', len(fontfaces), sorted({(a, b, c) for a, b, c, _ in fontfaces})[:40])
    print('media', medias.most_common(40))
    print('transitions', len(transitions), 'anims', len(anims), 'keyframes', len(keyframes))
