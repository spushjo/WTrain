"""Extract state rules (:hover, :active, :focus, :focus-visible, :disabled, [disabled], --active/--selected/--checked/
--disabled/--loading/--pressed modifiers) per BEM block from the captured stylesheets.
Usage: python3 -I css_states.py <css_dir> <out_json>"""
import sys, os, re, json, collections
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
css_dir, out = sys.argv[1], sys.argv[2]
from css_walk import blocks, strip_comments, decls  # noqa: E402  (css_walk runs on import; guarded below)
STATE = re.compile(r':hover|:active|:focus-visible|:focus(?!-)|:focus-within|:disabled|\[disabled\]|--(active|selected|checked|disabled|loading|pressed|focused|open|opened|expanded|current)\b')
res = collections.defaultdict(list)
for f in sorted(os.listdir(css_dir)):
    if not f.endswith('.css'): continue
    t = strip_comments(open(os.path.join(css_dir, f), encoding='utf-8', errors='replace').read())
    for ctx, sel, body in blocks(t):
        if sel.startswith('@'): continue
        for one in re.split(r',(?![^(]*\))', sel):
            if not STATE.search(one): continue
            m = re.search(r'\.([a-z][a-z0-9]*(?:-[a-z0-9]+)*)(?:__|--|[\s:.\[>]|$)', one)
            block = m.group(1) if m else '(other)'
            res[block].append({'media': ' & '.join(ctx), 'selector': re.sub(r'\s+', ' ', one.strip())[:200], 'decls': re.sub(r'\s+', ' ', body.strip())[:300]})
json.dump(res, open(out, 'w'), indent=1, ensure_ascii=False)
print('blocks', len(res), 'rules', sum(len(v) for v in res.values()))
for b in ['button', 'news-widget', 'content-title', 'content', 'reaction-item', 'content-footer-button', 'link-button', 'tabbar', 'tabs', 'radio', 'field', 'context-list-option', 'author', 'comment-action', 'icon-button', 'block-text', 'dropdown', 'cookie-consent-banner', 'quick-search-button', 'distribution']:
    for r in res.get(b, [])[:8]: print(f"{b:22} {r['media'][:28]:28} {r['selector'][:70]:70} {r['decls'][:100]}")
