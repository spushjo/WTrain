"""design-tokens.json (W3C DTCG). Light value in $value, both modes in $extensions.modes, and
$extensions.source naming where each value was measured. Usage: python3 -I gen_tokens.py <research_dir>"""
import sys, os, json, re
root = sys.argv[1]
raw = json.load(open(os.path.join(root, 'tokens-raw.json')))
L, D = raw['resolved_on_root']['light'], raw['resolved_on_root']['dark']
SRC_CSS = 'assets/index-*.css custom property {p}, resolved with getComputedStyle(:root) on / at 1440 px, colorScheme {m}'
def hexn(v):
    v = v.strip()
    m = re.fullmatch(r'#([0-9a-fA-F]{3})', v)
    if m: return '#' + ''.join(c * 2 for c in m.group(1)).upper()
    return v.upper() if re.fullmatch(r'#[0-9a-fA-F]{6}', v) else v
def ctok(p, desc):
    return {'$type': 'color', '$value': hexn(L[p]), '$description': desc, '$extensions': {'modes': {'light': hexn(L[p]), 'dark': hexn(D.get(p, L[p]))}, 'source': SRC_CSS.format(p=p, m='light/dark')}}
def shadow_obj(css):
    out = []
    for part in re.split(r',(?![^(]*\))', css):
        part = part.strip(); inset = 'inset' in part; part = part.replace('inset', '').strip()
        col = re.search(r'(rgba?\([^)]*\)|#[0-9A-Fa-f]{3,8}|var\([^)]*\))', part); c = col.group(1) if col else '#000000'
        nums = re.findall(r'(-?[\d.]+)(px)?', part.replace(c, ''))
        n = [x[0] + 'px' if x[0] not in ('0',) else '0px' for x in nums] + ['0px'] * 4
        o = {'color': c, 'offsetX': n[0], 'offsetY': n[1], 'blur': n[2], 'spread': n[3]}
        if inset: o['inset'] = True
        out.append(o)
    return out

def plain(t, v, src, desc=''):
    o = {'$type': t, '$value': v, '$extensions': {'source': src}}
    if desc: o['$description'] = desc
    return o
def cssd(p): return plain('dimension', L[p].strip(), SRC_CSS.format(p=p, m='light'))

color = {
  'background': {
    'page': ctok('--theme-color-background', 'Page background behind the islands (gray-96 light, gray-20 dark).'),
    'surface': ctok('--theme-color-background-content', 'Islands: feed cards, widgets, settings panel, popovers in light.'),
    'surface-secondary': ctok('--theme-color-background-secondary', 'Secondary surface (inputs area, audio, quiet panels).'),
    'highlight': ctok('--theme-color-background-highlight', 'Highlighted row background.'),
    'selected': ctok('--theme-color-background-selected', 'Selected row/option background.'),
    'selected-hover': ctok('--theme-color-background-selected-hover', 'Selected row hover.'),
    'warning': ctok('--theme-color-background-warning', 'Warning panel background.'),
    'header-brand': ctok('--theme-color-brand-header', 'Header bar background in the classic theme (pale blue light, near-black dark).'),
    'media': ctok('--theme-color-media-background', 'Placeholder behind media before load.'),
    'popover': ctok('--theme-color-popover-background', 'Popovers, dropdowns, search dropdown.'),
    'field': ctok('--theme-color-field-background', 'Text field background (filled field style).'),
    'stub': ctok('--theme-color-stub-fill', 'Stub/placeholder fill.'),
  },
  'text': {
    'primary': ctok('--theme-color-text-primary', 'Body text, titles, nav labels. Pure black in light.'),
    'secondary': ctok('--theme-color-text-secondary', 'Meta text, group headings, captions.'),
    'tertiary': ctok('--theme-color-text-tertiary', 'Least prominent text (scroll-next button, counters).'),
    'on-accent': ctok('--theme-color-on-fill', 'Text on accent fills (primary button).'),
  },
  'accent': {
    'default': ctok('--theme-color-accent', 'Single accent: links, primary button, active nav icon, focus shadow of fields.'),
    'hover': ctok('--theme-color-accent-strong', 'Primary button hover (measured on header "Войти").'),
    'pressed': ctok('--theme-color-accent-strongest', 'Primary button pressed (measured on header "Войти").'),
    'subtle': ctok('--theme-color-accent-subtle', 'Field border on hover.'),
    'subtlest': ctok('--theme-color-accent-subtlest', 'Field focus ring (3 px spread shadow).'),
    'tint': ctok('--theme-color-accent-tint', '10 % accent tint.'),
    'brand': ctok('--theme-color-brand-primary', 'Brand blue (logo/brand surfaces).'),
  },
  'status': {
    'positive': ctok('--theme-color-positive', 'Positive rating, success.'),
    'positive-subtle': ctok('--theme-color-positive-subtle', 'Positive wash.'),
    'negative': ctok('--theme-color-negative', 'Negative rating, errors.'),
    'negative-subtle': ctok('--theme-color-negative-subtle', 'Error wash.'),
    'rating': ctok('--theme-color-rating', 'Rating/star yellow.'),
  },
  'border': {
    'default': ctok('--theme-color-border', 'Hairlines: comment branches, link cards, navbar bottom inset.'),
    'over-background': ctok('--theme-color-border-over-background', 'Border of elements sitting on the page background.'),
    'media': ctok('--theme-color-media-border', 'Hairline around media (andropov-media--bordered).'),
    'field': ctok('--theme-color-field-border', 'Text field border at rest (3 % black).'),
    'field-focus': ctok('--theme-color-field-border-focus', 'Text field border on focus (accent).'),
  },
  'button': {
    'minimal': ctok('--theme-color-button-minimal', 'Minimal (grey pill) button: chips "Кратко", "Подписаться", reaction pills, cookie OK.'),
    'minimal-hover': ctok('--theme-color-button-minimal-hover', 'Minimal button hover.'),
    'minimal-pressed': ctok('--theme-color-button-minimal-pressed', 'Minimal button pressed.'),
    'secondary': ctok('--theme-color-button-secondary', 'Secondary (white, shadowed) button: header "Написать".'),
    'transparent-hover': ctok('--theme-color-button-transparent-hover', 'Transparent button hover.'),
    'transparent-pressed': ctok('--theme-color-button-transparent-pressed', 'Transparent button pressed.'),
    'glass': ctok('--theme-color-button-glass', 'Buttons over media.'),
  },
  'glass': {
    'floating': ctok('--theme-color-floating-glass', 'Floating action pill and mobile tab bar background (with backdrop blur).'),
    'floating-border': ctok('--theme-color-floating-glass-border', 'Hairline of floating glass surfaces.'),
  },
  'skeleton': {'$type': 'color', '$value': '#E5E5E5', '$description': 'Skeleton bars (gray-92 light).', '$extensions': {'modes': {'light': '#E5E5E5', 'dark': '#353436'}, 'source': 'getComputedStyle(.skeleton-bar).backgroundColor on / right rail, raw/inventory/home-popular--1440--*.json'}},
  'focus': {'$type': 'color', '$value': '#101010', '$description': 'dtf ships no focus style: this is Chromium\'s default outline colour (auto 1px). WTrain must define its own.', '$extensions': {'modes': {'light': '#101010', 'dark': '#EEEEEE'}, 'source': 'getComputedStyle(:focus-visible element).outlineColor after Tab, raw/components/*--{light,dark}.json'}},
}
gray = {k[2:]: plain('color', hexn(v), SRC_CSS.format(p=k, m='light')) for k, v in L.items() if re.fullmatch(r'--gray-\d+', k)}
layout = {k: cssd('--layout-' + k) for k in ['max-width-three-columns', 'left-aside-width', 'max-content-width', 'right-aside-width', 'left-aside-offset', 'right-aside-offset', 'header-height-default', 'header-height-large', 'tabbar-height', 'content-offset-x', 'island-gap-y', 'content-gap-default', 'content-gap-media', 'content-gap-header', 'modal-view-width', 'settings-input-max-width', 'border-radius']}
zindex = {k.replace('--layout-z-index-', '').replace('--layout-z-', ''): plain('number', L[k].strip(), SRC_CSS.format(p=k, m='light')) for k in L if k.startswith('--layout-z')}
shadow = {
  'button-secondary': plain('shadow', L['--theme-shadow-button-secondary'].strip(), SRC_CSS.format(p='--theme-shadow-button-secondary', m='light')),
  'button-secondary-hover': plain('shadow', L['--theme-shadow-button-secondary-hover'].strip(), SRC_CSS.format(p='--theme-shadow-button-secondary-hover', m='light')),
  'button-secondary-pressed': plain('shadow', L['--theme-shadow-button-secondary-pressed'].strip(), SRC_CSS.format(p='--theme-shadow-button-secondary-pressed', m='light')),
  'floating': plain('shadow', L['--theme-shadow-floating'].strip(), SRC_CSS.format(p='--theme-shadow-floating', m='light'), 'Popovers, floating surfaces.'),
  'field-focus': plain('shadow', L['--theme-shadow-field'].strip(), SRC_CSS.format(p='--theme-shadow-field', m='light'), '3 px accent-subtlest ring around a focused field.'),
}
for k in list(shadow):
    lv = shadow[k]['$value']; dv = D.get('--theme-shadow-' + k, lv).strip()
    shadow[k]['$value'] = shadow_obj(lv); shadow[k]['$extensions']['css'] = {'light': lv, 'dark': dv}; shadow[k]['$extensions']['modes'] = {'light': shadow_obj(lv), 'dark': shadow_obj(dv)}
    continue
    shadow[k]['$extensions']['modes'] = {'light': L[('--theme-shadow-' + k) if k != 'floating' else '--theme-shadow-floating'].strip() if ('--theme-shadow-' + k) in L else shadow[k]['$value'], 'dark': D.get('--theme-shadow-' + k, shadow[k]['$value']).strip()}
tokens = {'$description': 'dtf.ru design language, classic theme, as measured logged out on 2026-12-19. Light value in $value; both modes in $extensions.modes. Every token names its source in $extensions.source.', 'color': color, 'gray': gray, 'layout': layout, 'z-index': zindex, 'shadow': shadow}
extra = os.path.join(root, 'raw', 'tokens-measured.json')  # filled from component/scale analysis
if os.path.exists(extra): tokens.update(json.load(open(extra)))
json.dump(tokens, open(os.path.join(root, 'design-tokens.json'), 'w'), indent=1, ensure_ascii=False)
def count(o): return sum(count(v) for k, v in o.items() if isinstance(v, dict) and not k.startswith('$')) if '$value' not in o else 1
print('tokens', count(tokens))
