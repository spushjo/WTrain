"""Measured (non-custom-property) tokens merged into design-tokens.json by gen_tokens.py:
typography, spacing, radius, sizes, motion, blur, opacity, numeric z-index, and a few measured colours.
Every token names its evidence in $extensions.source. Usage: python3 -I gen_tokens_measured.py <research_dir>"""
import sys, os, json
root = sys.argv[1]
INV = 'raw/scales-data.json (frequency inventory of all 168 page captures, scripts/scales.py)'
def t(type_, value, src, desc=None, modes=None):
    o = {'$type': type_, '$value': value}
    if desc: o['$description'] = desc
    o['$extensions'] = {'source': src}
    if modes: o['$extensions']['modes'] = modes
    return o
def typo(size, lh, w, src, desc):
    return t('typography', {'fontFamily': '{font.family.base}', 'fontSize': f'{size}px', 'lineHeight': f'{lh}px', 'fontWeight': w, 'letterSpacing': '0px'}, src, desc)

out = {
 'font': {
  'family': {'base': t('fontFamily', ['Roboto', 'system-ui', '-apple-system', 'Segoe UI', 'Ubuntu', 'Cantarell', 'Noto Sans', 'sans-serif'], 'getComputedStyle(body).fontFamily on every page; @font-face list in tokens-raw.json', 'Only family in use. Roboto is served from Google Fonts; WTrain should self-host its own choice.')},
  'weight': {'regular': t('fontWeight', 400, INV), 'medium': t('fontWeight', 500, INV, 'Names, titles, buttons.'), 'bold': t('fontWeight', 700, INV, 'Inline bold and h3 only.')},
 },
 'typography': {
  'title': typo(20, 26, 500, INV + '; components/post-card.md (title part)', 'Feed card and article title (dtf does not enlarge the article title).'),
  'heading': typo(18, 24, 500, INV + '; components/article-typography.md', 'Article h2.'),
  'heading-small': typo(16, 24, 700, 'raw/components/article-typography@extra--light.json (h3.block-header)', 'h3 such as "Статьи по теме".'),
  'quote': typo(22, 30, 400, 'raw/components/article-typography@extra--light.json (blockquote.block-quote--text-big)', 'Pull quote; 4 px brand bar on the left.'),
  'body': typo(17, 26, 400, INV + ' (22% of text samples)', 'Body text, navigation labels, lead.'),
  'body-strong': typo(17, 26, 500, INV, 'Show-more buttons, settings labels.'),
  'label': typo(15, 22, 500, INV + ' (33% of text samples)', 'Author names, widget titles, counts in pills.'),
  'body-small': typo(15, 22, 400, INV + ' (17%)', 'Tabs, counters, widget comment text.'),
  'comment-compact': typo(15, 19, 400, INV, 'Pinned comment preview.'),
  'meta': typo(13, 18, 400, INV + ' (12%)', 'Time, topic, secondary meta line.'),
  'meta-strong': typo(13, 18, 500, INV, 'Compact names in widgets.'),
  'button-s': typo(13, 13, 500, INV + '; button--size-s', 'Small chip buttons, 28 px tall.'),
  'button-m': typo(15, 15, 500, INV + '; button--size-m', 'Medium buttons, 34 px tall.'),
  'button-l': typo(17, 17, 500, INV + '; button--size-l', 'Large buttons, 42 px tall (header).'),
  'dialog-title': typo(22, 30, 500, 'raw/components/modal--light.json (auth-page-layout__title)', 'Sign-in modal title.'),
 },
 'space': {f'{v}': t('dimension', f'{v}px', INV + f'; value {v} px', d) for v, d in [
  (2, 'Icon to count, tight gaps.'), (4, 'Between nav items and list rows; most frequent gap.'), (6, 'Pill side padding (floating pill).'),
  (8, 'Between islands; reaction pill padding; second most frequent.'), (10, 'Nav item right padding, logo padding.'), (12, 'Nav item left padding, below titles, icon to label.'),
  (16, 'Widget padding, phone side padding, between widgets.'), (20, 'Card padding (author line, title, footer).'), (24, 'Media inset per side (592 = 640 - 2 x 24), half nav item height.'), (35, 'Extra right padding of text blocks in cards and articles.')]},
 'radius': {
  'xs': t('dimension', '2px', 'raw/components/article-typography@extra--light.json (quote bar)'),
  'sm': t('dimension', '4px', INV, 'Video slider bars.'),
  'media': t('dimension', '10px', INV + '; .andropov-media--rounded', 'Images and video in cards.'),
  'md': t('dimension', '12px', INV + '; skeleton blocks, theme preview', 'Bordered media, previews.'),
  'island': t('dimension', '24px', 'tokens-raw.json --layout-border-radius', 'Cards, widgets, popovers, modals. Rendered as 28.656px where `corner-shape: superellipse(1.3)` is supported (--smooth-corners-scale 1.194).', None),
  'island-rendered': t('dimension', '28.656px', 'getComputedStyle(.content).borderTopLeftRadius on / (Chromium with corner-shape support)', 'What Chromium actually paints for island corners.'),
  'pill': t('dimension', '9999px', INV + ' (30px reaction pills, 42px l buttons, 50px tab bar: radius = height)', 'Every pill control uses radius equal to its height.'),
  'round': t('dimension', '50%', INV, 'Avatars, icon buttons.'),
 },
 'size': {
  'header': t('dimension', '60px', 'raw/layout/*--1440.json header height', 'Desktop header; 102px on phones (42 promo strip + 60).'),
  'nav-item': t('dimension', '48px', 'components/nav-item.md', 'Left navigation item height (202 wide).'),
  'tabbar': t('dimension', '50px', 'components/mobile-tabbar.md', 'Floating tab bar height; items 59.7 x 50.'),
  'navbar': t('dimension', '56px', 'components/mobile-tabs.md', 'Tab strip height.'),
  'button-s': t('dimension', '28px', INV + '; button--size-s'), 'button-m': t('dimension', '34px', INV + '; button--size-m'),
  'button-l': t('dimension', '42px', 'components/header.md'), 'button-xl': t('dimension', '48px', 'components/modal.md (300 x 48 sign-in buttons)'),
  'icon-button': t('dimension', '32px', 'components/mobile-tabs.md (sort icon button)'),
  'field': t('dimension', '48px', 'components/modal.md and search.md (field 48-50 px, radius 24)'),
  'reaction-pill': t('dimension', '30px', 'components/post-card.md'),
  'avatar-lg': t('dimension', '90px', 'components/avatar-badge.md (profile)'), 'avatar-md': t('dimension', '40px', 'components/post-card.md'),
  'avatar-sm': t('dimension', '36px', 'components/comments.md'), 'avatar-xs': t('dimension', '28px', 'components/nav-item.md (topic avatars)'),
  'icon-sm': t('dimension', '16px', 'icons.md'), 'icon-md': t('dimension', '20px', 'icons.md'), 'icon-lg': t('dimension', '24px', 'icons.md'), 'icon-tabbar': t('dimension', '28px', 'icons.md'),
  'column-main': t('dimension', '640px', 'layout.md'), 'column-nav': t('dimension', '220px', 'layout.md'), 'column-rail': t('dimension', '320px', 'layout.md'), 'frame': t('dimension', '1280px', 'layout.md'),
 },
 'duration': {
  'instant': t('duration', '0ms', 'stylesheet walk: no transition on .button, nav items, links, counters; motion/clips/hover-*.webm', 'Hover and pressed colour, opacity and shadow changes.'),
  'fast': t('duration', '100ms', 'motion/motion.md: 43 transition declarations; field focus, radios', 'Field focus, radio, image fade.'),
  'base': t('duration', '150ms', 'motion/motion.md: 36 declarations; modal-enter, popover close, reveal'),
  'popover': t('duration', '180ms', 'getAnimations(): modal-toggle-enter on .popover__surface'),
  'overlay': t('duration', '200ms', 'getAnimations(): underlay-in; --modal-transition-duration'),
  'playful': t('duration', '300ms', '--tabbar-bounce-animation in .tabbar scope'),
  'pulse': t('duration', '1000ms', 'skeleton-loading 1s linear alternate infinite'),
 },
 'easing': {
  'standard': t('cubicBezier', [0.25, 0.1, 0.25, 1], 'CSS `ease` on modal-enter, underlay-in, revealContentFooter'),
  'emphasized-out': t('cubicBezier', [0.22, 1, 0.36, 1], '--modal-toggle-ease (popovers, nav group collapse)'),
  'overshoot': t('cubicBezier', [0.34, 1.56, 0.64, 1], '.tabbar__icon transform transition'),
  'linear': t('cubicBezier', [0, 0, 1, 1], '40 linear declarations (colour and opacity fades)'),
  'lightbox': t('cubicBezier', [0.4, 0, 0.22, 1], 'getAnimations(): PhotoSwipe zoom'),
 },
 'opacity': {
  'hover': t('number', 0.72, 'components/*.md: icon buttons, links, chips on hover and pressed'),
  'disabled': t('number', 0.5, 'components/modal.md (primary button disabled)'),
 },
 'blur': {
  'overlay': t('dimension', '15px', 'getComputedStyle(.modal-overlay).backdropFilter'),
  'glass': t('dimension', '17px', 'getComputedStyle(.tabbar, .content-footer--floating).backdropFilter'),
  'control': t('dimension', '20px', 'getComputedStyle(.modal-window__close).backdropFilter'),
 },
 'z-index': {k: t('number', v, src) for k, v, src in [
  ('feed', 1, 'tokens-raw.json --layout-z-feed'), ('feed-sorting', 2, 'tokens-raw.json --layout-z-feed-sorting = calc(1 + 1)'), ('navbar', 2, 'tokens-raw.json --layout-z-navbar'),
  ('floating-player', 2, 'tokens-raw.json --layout-z-floating-player = calc(calc(1 + 2) - 1)'), ('floating-updates', 3, 'tokens-raw.json --layout-z-floating-updates = calc(1 + 2)'),
  ('tabbar', 2, 'raw/layout/*--390.json (.tabbar z-index)'), ('scroll-to-top', 8, 'raw/layout/*.json (.scroll-to-top z-index)'),
  ('header', 10, 'tokens-raw.json --layout-z-header'), ('modal-overlay', 11, 'tokens-raw.json --layout-z-modal-overlay = calc(10 + 1)'), ('alerts', 12, 'tokens-raw.json --layout-z-alerts = calc(10 + 2)')]},
 'color-measured': {
  'tabbar-active': t('color', '#19A3FF', 'getComputedStyle(.tabbar__item--active).color at 390 px', 'Active tab bar icon (fails 3:1 on white glass, 2.72:1).', {'light': '#19A3FF', 'dark': '#19A3FF'}),
  'reaction-hover': t('color', '#E9E9E9', 'components/post-card.md hover diff on .reaction-item', None, {'light': '#E9E9E9', 'dark': '#2C2C2D'}),
  'field-rest': t('color', '#F5F5F5', 'components/modal.md (label.field__wrapper at rest)', 'Filled text field background at rest.', {'light': '#F5F5F5'}),
  'focus-ring-field': t('color', '#E6EFFD', 'components/modal.md (3 px box-shadow on focused field)', None, {'light': '#E6EFFD', 'dark': 'rgba(255, 255, 255, .06)'}),
  'promo-strip': t('color', '#E8F6FF', 'components/header.md (390 px promo strip)', None, {'light': '#E8F6FF', 'dark': '#313335'}),
 },
}
json.dump(out, open(os.path.join(root, 'raw', 'tokens-measured.json'), 'w'), indent=1, ensure_ascii=False)
print('measured groups', list(out))
