"""Write components/<name>.md (hand-written anatomy + state coverage + generated measurement tables)
and set the component x state entries of research-state.json from the same coverage table.
Usage: python3 -I component_docs.py <research_dir>"""
import sys, os, json, glob
root = sys.argv[1]
D, B = 'done', 'blocked'
UA = 'Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style'
NODIS = 'no disabled variant exists for this component in the logged-out UI'
NOLOAD = 'this component has no loading state of its own'

C = {}
C['header'] = dict(title='Header and header buttons', where='/ at 1440 px and 390 px, light and dark', body='''
The desktop header is a 60 px sticky bar (z-index 10) across the full width, painted in the header colour (#D9F0FF light, #26282B dark), with its contents aligned to the same 1280 px frame as the page grid (80 px side offset at 1440). From left: the logo link (90×60, 10 px side padding), a promo "distribution" link with a 24 px emoji and 15/22 text, then on the right an icon-only search button (40×40, 24 px icon), a secondary "Написать" (write) button and a primary "Войти" (sign in) button. Both text buttons are size l: 42 px tall, fully rounded (radius 42), label 17/17 w500, 24 px leading icon on the write button. Secondary is white (#FFFFFF; #2C2C2D dark) with a soft shadow; primary is accent #0B5DD7 (#418AF4 dark) with white text.

At 390 px the header grows to 102 px: a 42 px promo strip (#E8F6FF light, #313335 dark, 16 px side padding) above a 60 px bar with the centred logo (102×60, 16 px padding). The header buttons move to the bottom tab bar.

Hover is instant (no transition): the search icon and the promo link drop to opacity .72, the secondary button lifts its shadow, the primary button darkens to accent-strong #2664BF (dark #598FDE). Pressed uses accent-strongest #2A6DD1 for primary and a flatter inset shadow for secondary. Note in the tab walk that each header text button is a link wrapping a button, so keyboard users hit two tab stops per control (see accessibility.md).''',
    states=dict(default=(D, 'desktop and 390 px, both themes'), hover=(D, 'search, write, sign-in, promo link'), **{'focus-visible': (D, UA)}, pressed=(D, 'all four targets'),
                selected=(B, 'the header has no selected or active state for logged-out visitors'), disabled=(B, NODIS),
                loading=(B, 'buttons support `.button--loading` (spinner via ::after, 500 ms spin) but nothing in the header triggers it logged out; rule recorded in raw/css-states.json')))
C['nav-item'] = dict(title='Left navigation item and group heading', where='/ at 1440 px', body='''
The left column is a 220 px sticky aside (top 60 px). Items are 202×48 pills: padding 0 10 0 12, radius 24, a 24 px icon with 12 px right margin, label 17/26 w400. Default background is transparent on the page colour; hover paints the content surface (#FFFFFF light, #232324 dark) instantly; the active item (current feed) keeps that surface and turns its icon accent #0B5DD7. Items in a group are 4 px apart (52 px pitch). Topic items replace the icon with a 28 px round avatar (10 px gap).

Group headings ("Сервисы", "Игры", "Темы", "DTF") are 202×22 buttons, 15/22 w400 in secondary text #595959, padding 0 6 0 12, 4 px below. A 16 px chevron is hidden (opacity 0) and fades in over 150 ms on hover or focus; clicking collapses the group (max-height, opacity, transform, 180 ms, `cubic-bezier(.22,1,.36,1)`). A "Показать все" (show all) item expands long lists. Pressing an item shows a ripple (currentColor at 7%, 450 ms ease-out).''',
    states=dict(default=(D, 'items, group headings, show-all'), hover=(D, 'surface pill, instant'), **{'focus-visible': (D, UA)}, pressed=(D, 'surface pill plus ripple'),
                selected=(D, 'active item: surface background + accent icon (`e2dEwfuq`)'), disabled=(B, NODIS), loading=(B, NOLOAD)))
C['feed-tabs'] = dict(title='Feed tabs and date selector', where='/ (date selector), /games (sort), /ravensd (profile tabs), 1440 and 390 px', body='''
On desktop the home feed has no tab strip; the feed sort lives in a small text dropdown at the top of the feed column ("За неделю" style date selector): 15/22 text with a 16 px chevron 4 px to its right, in a 600×30 row with 20 px side margins. Clicking opens a popover list (see dropdown.md).

Tab strips appear on topic and profile pages and on mobile: a 56 px navbar (white surface, top corners 28.656 px on desktop, 1 px #E5E5E5 inset bottom line) holding tabs 15/22 w400. Inactive tabs are secondary #595959, the active tab is primary #000 and carries a 3 px accent (#0B5DD7) underline at the bottom of the bar (pixel-measured at 2x). The colour change is the only tab transition in the stylesheet (color .15s). A 32 px round icon button (sort/filter) sits at the right end.''',
    states=dict(default=(D, 'date selector, topic sort, profile tabs'), hover=(D, 'date selector and sort; profile tabs show no hover change'), **{'focus-visible': (D, UA)}, pressed=(D, 'date selector, sort'),
                selected=(D, 'active tab: primary colour + 3 px accent underline'), disabled=(B, NODIS),
                loading=(B, 'switching tabs replaces the feed with skeleton cards; covered in skeleton-loader.md')))
C['headline-card'] = dict(title='Headline list card (news widget)', where='/ at 1440 px', body='''
A white island in the feed column (640 wide, 20 px padding, radius 28.656 px via superellipse corners) listing short news headlines. Each item is a 52 px block (12 px apart): the headline at 17/26 w400 wrapping to two lines, with a compact comment counter (16 px icon, 13/18 count) 8 px after the text. A "Показать ещё" (show more) text button, 17/26 w500, sits 16 px below the list and appends more items without animation.

Hover on headline links drops opacity to .72 (rule `.news-widget__title:hover`), instant. The counter turns accent on hover with a 10% accent circle behind the icon. While more items load the list shows the dot loader.''',
    states=dict(default=(D, ''), hover=(D, 'title opacity .72, counter accent'), **{'focus-visible': (D, UA)}, pressed=(D, ''),
                selected=(B, 'list items have no selected state'), disabled=(B, NODIS), loading=(D, 'dot loader while "show more" fetches (extra `loading` in the record)')))
C['post-card'] = dict(title='Post card and its parts', where='/ at 1440 px (10 targets, 29 parts)', body='''
The feed card is a white island 640 px wide; top corners 28.656 px (superellipse-scaled 24 px), cards stacked with 8 px gaps on the #F2F2F2 page. Anatomy from top:

The author line (72 px tall, padding 20 20 12 20): 40 px round avatar with an optional 22 px round "sticker" badge (1 px white ring) overlapping its corner, author name 15/22 w500, a second line of meta 13/18 in secondary (#595959) with the topic name and relative time, and on the right a small "Подписаться" (subscribe) chip button (size s: 28 px tall, radius 28, 13/13 w500, #F2F2F2 background).

The title, 20/26 w500, padding 0 20 12; an editorial tick (22 px, brand #1793E6) may follow. The lead, 17/26 w400, then media: images and video at 592 px wide (24 px inset each side) with radius 10. Long posts are clipped and end with a "Показать полностью" (read more) link in accent, 17/26.

The reaction row: emoji pills 30 px tall, radius 30, padding 0 8, background #F2F2F2 (#333333 dark), count 15/22 w500 secondary; a 30×30 "add reaction" pill with a 20 px plus. Reactions are divs, not buttons, so they are not keyboard-reachable. The footer (54 px, padding 0 20): counter buttons for comments, reposts, bookmarks and views (20 px icon, 15/22 count, 28 px tall). A pinned comment may follow (15/19 text, padding 0 20 12).

Hover, all instant: chips and links .72 opacity; footer counters turn accent with a 10% accent circle behind the icon; reaction pills darken from #F2F2F2 to #E9E9E9 (dark #2C2C2D); the subscribe chip goes #F2F2F2 → #E5E5E5 (pressed #DBDBDB); avatars brighten (filter brightness 1.1). The card itself, its title, media and pinned comment have no hover state.''',
    states=dict(default=(D, 'three cards, every part'), hover=(D, 'chips, author, read more, reactions, footer counters; card, title and media have none'), **{'focus-visible': (D, UA + '; reactions are not focusable')}, pressed=(D, ''),
                selected=(B, 'a chosen reaction or bookmark needs a logged-in vote, which the brief forbids; the CSS state for an active reaction is in raw/css-states.json'),
                disabled=(B, NODIS), loading=(D, 'loading card = skeleton card, see skeleton-loader.md')))
C['right-rail-widget'] = dict(title='Right-rail widget', where='/ at 1440 px', body='''
The right column is 320 px wide; widgets are white islands 300 px wide with 16 px padding and 28.656 px radius, separated by 16 px. The "popular comments" widget: a title row 15/22 w500, then comments each with a 36 px avatar, author 13/18 w500, the post title 13/18 w500 as a link, comment text 15/22 (3-line clamp, 35 px right padding), and a reaction preview pill (radius 100, 13/18 secondary). Ad slots render as skeleton bars (#E5E5E5, radius 12) because ad hosts were blocked.

Hover changes only the post link (opacity .72); the widget title and comment text show no hover or focus change and are not separate tab stops.''',
    states=dict(default=(D, ''), hover=(D, 'post link .72 opacity; other parts none'), **{'focus-visible': (D, 'probed title and comment text are not tab stops (no change on Tab); links inside use the UA ring')}, pressed=(D, 'no visible change'),
                selected=(B, 'no selected state'), disabled=(B, NODIS), loading=(D, 'ad slots stay as skeleton bars (ads blocked in this capture)')))
C['article-typography'] = dict(title='Article typography', where='long read, short news and five more articles at 1440 px', body='''
Articles reuse the feed card frame (640 px column, white island). Text blocks sit in 20 px side padding with an extra 35 px on the right for most text blocks. Measured scale:

| Element | Size / line height / weight | Other |
|---|---|---|
| Title (h1) | 20/26 w500 on cards; 20/26 w500 on the article page (dtf does not enlarge the article title) | padding 0 20 12 |
| Subheading (h2) | 18/24 w500 | |
| Small heading (h3, "Статьи по теме") | 16/24 w700 | |
| Body paragraph | 17/26 w400 | 20 px between blocks |
| Bold | 17/26 w700 | |
| Link | 17/26, accent #0B5DD7; hover accent-strong #2664BF | no underline |
| Quote (`block-quote--text-big`) | 22/30 w400 | 4 px vertical bar in brand #1793E6, radius 2, then text; author line 15/22 below |
| List item | 17/26 | margin 8 0 8 18, padding-left 3, default disc/decimal markers |
| Separator (`block-delimiter`) | "***" centred, 640×21.6 | generated by ::before |
| Media | 592 or 640 px wide, radius 10 | spoiler media blurs until clicked |
| Hashtags | 17/26 accent links ("#лонг") at the end | |

Figure captions did not appear in 13 sampled articles and there is no caption style in the stylesheet beyond the lightbox; dtf articles also have no table-of-contents block. Both are recorded in gaps.md.''',
    states=dict(default=(D, 'h1, h2, h3, body, bold, link, quote with author, list, separator, media, tags'), hover=(D, 'links: accent-strong; embeds: none'), **{'focus-visible': (D, UA)}, pressed=(D, ''),
                selected=(B, 'text has no selected state'), disabled=(B, NODIS), loading=(D, 'media show the skeleton pulse until loaded, see skeleton-loader.md')))
C['action-pill'] = dict(title='Sticky floating action pill', where='long read at 1440 and 390 px', body='''
On article pages a floating pill (`content-footer--floating`) holds the article's counters: 167×40 at 1440, radius 50, padding 0 6, frosted glass: background rgba(255,255,255,.5) (dark rgba(59,59,59,.26)) with `backdrop-filter: blur(17px)` and a two-layer inset hairline (#DADADA at 31% plus a white 1 px top-left highlight). Inside: 28 px counter buttons with 20 px icons and 15/22 counts. It is present from load and does not move with scrolling (tracked in motion). A separate scroll-to-top control fades in after scrolling (180 ms ease). On 390 px the pill sits 10 px above the bottom tab bar, centred. The scroll-to-top control is a 52 px wide, full-height fixed strip at the left screen edge.''',
    states=dict(default=(D, '1440 and 390 px'), hover=(D, 'counter buttons turn accent with 10% circle; scroll-to-top'), **{'focus-visible': (D, UA)}, pressed=(D, ''),
                selected=(B, 'a bookmarked state needs a logged-in action, which the brief forbids'), disabled=(B, NODIS), loading=(B, NOLOAD)))
C['comments'] = dict(title='Comments', where='/games/5475500-igry-s-zimney-atmosferoy with all threads expanded, 1440 px', body='''
Comments live in the article column (640 px). A 30 px header row holds the count and a sort dropdown (15/22). The reply box collapsed is a 640×57 field with a 1 px border at 3% black and the placeholder 17/26; focused it gains the class `comments-form--focused`, grows to show the toolbar (image, gif, mention, donation icon buttons, 20 px icons) and a primary send button. Focusing it does not force sign-in.

Each comment: 36 px avatar, author 15/22 w500 with the time 13/18 secondary, text 17/26 (8 px above, 4 px below, 35 px right padding), optional media radius 10, a reaction row like posts (10 px above and below, 8 px gaps), and a footer with "Ответить" (reply, 15/22 secondary, 16 px apart from the next action) and a dots menu. Nesting draws branch lines in a 26 px gutter per level; collapsed branches show "N ответов" expanders in accent 15/22. In dark the reply box gets a raised fill (#2C2C2D); in light it is transparent with only the 3% border. Hover on actions is instant (.72 opacity).''',
    states=dict(default=(D, 'thread, nesting, reply box'), hover=(D, 'reply action, expander, dots, author name'), **{'focus-visible': (D, UA)}, pressed=(D, ''),
                selected=(D, 'reply box focused state (`comments-form--focused`) recorded as replyFocused'), disabled=(B, 'the send button is hidden, not disabled, until text is entered; typing would be a draft we chose not to create'),
                loading=(B, 'thread expansion was instant from cache in our runs; no loader observed')))
C['avatar-badge'] = dict(title='Avatars and badges', where='/ and /ravensd at 1440 px', body='''
Avatars are round (radius 50%) at five sizes seen in context: 90 px on the profile header (3 px white ring, overlapping the cover by 32 px), 40 px on post cards, 36 px in comments and widgets, 28 px for topics in the nav, 18 px for "showcase" mini avatars. Badges: a 22 px round sticker with a 1 px white ring overlapping the avatar's corner, and the 22 px editorial tick in brand blue after titles. Hover on an avatar raises brightness to 1.1, instant.''',
    states=dict(default=(D, 'all sizes'), hover=(D, 'brightness 1.1; showcase popover'), **{'focus-visible': (D, UA)}, pressed=(D, ''),
                selected=(B, 'avatars have no selected state'), disabled=(B, NODIS), loading=(D, 'image placeholder #E5E5E5 circle with skeleton pulse')))
C['tooltip-popover'] = dict(title='Tooltips and popovers', where='/ at 1440 px', body='''
dtf has no small dark tooltips; hover and click both open the same white popover surface: radius 28.656 px (24 px smoothed), the floating shadow `0 4px 20px rgba(0,0,0,.08), 0 0 1px rgba(0,0,0,.16)`, entering with `modal-toggle-enter` (opacity 0 → 1, scale .96 → 1, 180 ms, `cubic-bezier(.22,1,.36,1)`) and leaving in 150 ms. Captured instances: showcase list, "edited" marker, reaction list, the add-reaction picker, share menu, topic card and author card. Menu rows are context-list options: 34 px tall, radius 18, hover #F2F2F2, pressed scale .98.''',
    states=dict(default=(D, 'seven popovers'), hover=(D, 'opening on hover (showcase, reactions, author) and row hover'), **{'focus-visible': (D, UA)}, pressed=(D, 'row press: scaleOption keyframes .98'),
                selected=(B, 'no selected rows in these popovers'), disabled=(B, NODIS), loading=(B, NOLOAD)))
C['dropdown'] = dict(title='Dropdown menus', where='/ (feed date selector) and comments sort, 1440 px', body='''
Dropdowns use the popover surface above with a context list: option rows 34 px tall, radius 18, padding-left 10, 15/22 text; the current option is marked with the #F2F2F2 row background (`context-list-option--selected`), the same colour as hover. Opening and closing animate as in tooltip-popover.md. Escape did not close the date dropdown in our runs (clicking outside did); arrow keys did not move a highlight (the `date-option-keyboard` record shows no change).''',
    states=dict(default=(D, 'date and comments-sort dropdowns'), hover=(D, 'option row #F2F2F2'), **{'focus-visible': (D, UA + ' on the trigger; options are not keyboard-navigable')}, pressed=(D, ''),
                selected=(D, 'current option: #F2F2F2 row background'), disabled=(B, NODIS), loading=(B, NOLOAD)))
C['modal'] = dict(title='Modals (sign-in)', where='/ at 1440 px, opened with "Войти" and closed again; nothing submitted', body='''
The sign-in modal: overlay rgba(0,0,0,.5) with `backdrop-filter: blur(15px)`; window 520 px wide, white, radius 28.656 px, centred. A 32×32 round close button top-right on a translucent fill (rgba(116,116,128,.08) with blur 20 px). The window is 562 px tall here, with a 72 px header row (padding 0 20) and content padding 4 20 20. Content: a 64 px logo, a 30 px tall title, an email field 300×50 (radius 24, #F5F5F5 fill with a 1 px 3% black border; focused: white fill, 1 px accent border and a 3 px #E6EFFD ring, 100 ms linear), a primary xl button 300×48 radius 48 (disabled at opacity .5 until the field is valid), and social sign-in buttons 300×48 in the minimal grey (#F2F2F2). Opening: underlay 200 ms fade, window 150 ms scale .9 → 1; below 640 px the window slides up from the bottom. Escape did not close it.''',
    states=dict(default=(D, 'open state, both themes'), hover=(D, 'field, social buttons, close'), **{'focus-visible': (D, 'field focus ring is custom (accent border + 3 px ring); buttons use the UA ring')}, pressed=(D, ''),
                selected=(B, 'no selected state'), disabled=(D, 'primary button disabled (opacity .5) while the field is empty'), loading=(B, 'loading appears only after submitting, which the brief forbids')))
C['toast'] = dict(title='Toasts', where='/ at 1440 px (share → copy link)', body='''
Copying a post link from the share popover shows a toast: 320×44, radius 22, padding-left 10, the same white popover surface and floating shadow (`0 4px 20px rgba(0,0,0,.08), 0 0 1px rgba(0,0,0,.16)`) with black text, entering through a `list-enter` transition, stacking in `.alerts-container`. It disappears after a few seconds (still visible at 4 s in our run, gone later). Copying a link is a local clipboard action, so it was the one toast we could trigger without writing anything.''',
    states=dict(default=(D, 'copy-link toast'), hover=(B, 'toast has no hover style'), **{'focus-visible': (B, 'toast is not focusable')}, pressed=(B, 'not interactive'),
                selected=(B, 'not applicable'), disabled=(B, 'not applicable'), loading=(B, 'not applicable')))
C['cookie-banner'] = dict(title='Cookie banner', where='/ at 1440 and 390 px', body='''
A small floating card bottom-left (bottom centre and 358 px wide at 390): 246×50, radius 25, white surface with `0 0 25px rgba(0,0,0,.1)`, padding 8 8 8 16, text 13/18 with an accent "куки" link, and an "OK" minimal button (34 px tall, radius 34, #F2F2F2, 15/15 w500). Clicking OK only stores consent locally; we closed it in every capture.''',
    states=dict(default=(D, '1440 and 390'), hover=(D, 'button and link'), **{'focus-visible': (D, UA)}, pressed=(D, ''),
                selected=(B, 'not applicable'), disabled=(B, NODIS), loading=(B, NOLOAD)))
C['settings-radio'] = dict(title='Settings radio list', where='/settings/appearance at 1440 px', body='''
Radios in a white island (bottom corners 28.656 px): section label 17/26 w500 with 8 px below; each option a 32 px row, control 18×18 round with a 1 px 3% black border on #F2F2F2, caption 16/24 with 26 px left padding. Checked: accent fill #0B5DD7 with a white dot. Hover: white fill, #B3D1FF border and a 3 px #E6EFFD ring; transitions 100 ms linear on background, border and shadow. Changing the colour scheme here works logged out and switches the page theme instantly.''',
    states=dict(default=(D, ''), hover=(D, 'control ring'), **{'focus-visible': (D, 'focus lands on the hidden input; the visible control shows no custom ring')}, pressed=(D, ''),
                selected=(D, 'checked radio'), disabled=(B, NODIS), loading=(B, NOLOAD)))
C['theme-tiles'] = dict(title='Theme preview tiles', where='/settings/appearance at 1440 px', body='''
Five preview tiles (classic, contrast, gta, games, dtf) in a row with 8 px gaps: each 194.7×143.5, a 116 px preview with radius 12 drawing a miniature header, island and accent bar in that theme's colours, and a 17 px label below. Unselected tiles have a 1 px light border and a secondary label; the selected tile has an accent border of about 1.5 px (pixel-measured) and a primary label. Hover and press show no change.''',
    states=dict(default=(D, 'five tiles'), hover=(D, 'no change measured'), **{'focus-visible': (D, UA)}, pressed=(D, 'no change measured'),
                selected=(D, 'accent border, primary label'), disabled=(B, 'premium themes are marked with a gem icon but stay clickable'), loading=(B, NOLOAD)))
C['search'] = dict(title='Search', where='/ at 1440 px: open, type "Elden Ring", Escape', body='''
The search button opens an overlay: underlay rgba(0,0,0,.5) fading in over 200 ms, and a 640×48 field (radius 24) at the top of the main column with a results popover below (640 wide, white, radius 28.656). Results are grouped in sections with 15/22 w500 headings; rows 34 px (topics, users) or 52 px (posts) with 36 px avatars; hover #F2F2F2 (#313131 dark). A spinner (500 ms linear) shows while results load. Arrow keys did not move a highlight; Escape closes.''',
    states=dict(default=(D, 'open empty'), hover=(D, 'result row'), **{'focus-visible': (D, 'field focused on open; result rows not keyboard-navigable')}, pressed=(D, ''),
                selected=(B, 'no highlighted result state'), disabled=(B, NODIS), loading=(D, 'spinner while results load')))
C['mobile-tabbar'] = dict(title='Mobile bottom tab bar', where='/ at 390 px (touch emulation)', body='''
A floating glass bar: the wrapper is 390×66 with padding 8 16, the bar 358×50 radius 50, background rgba(255,255,255,.5) (dark rgba(59,59,59,.26)) with `backdrop-filter: blur(17px)` and inset hairlines. Six items 59.7×50, icons 28 px (one 24 px), no labels. Active item: icon colour #19A3FF. Press: the whole bar bounces (300 ms), the icon pops (300 ms) and a ripple runs (450 ms). The bar stays fixed while scrolling.''',
    states=dict(default=(D, ''), hover=(B, 'touch device: hover styles are gated by (hover:hover) and never apply'), **{'focus-visible': (D, UA)}, pressed=(D, 'bounce + ripple'),
                selected=(D, 'active item #19A3FF'), disabled=(B, NODIS), loading=(B, NOLOAD)))
C['mobile-tabs'] = dict(title='Mobile feed tabs', where='/ at 390 px and /games at 360 px', body='''
A 56 px white navbar with 16 px side padding and a 1 px #E5E5E5 bottom line holds "Популярное" / "Свежее" tabs (15/22, secondary when inactive, primary plus a 3 px accent underline when active) and a 32 px round sort icon button at the right. At 360 px topic tabs scroll horizontally.''',
    states=dict(default=(D, '390 and 360'), hover=(B, 'touch device: hover gated by (hover:hover)'), **{'focus-visible': (D, UA)}, pressed=(D, 'no visible change'),
                selected=(D, 'active tab'), disabled=(B, NODIS), loading=(B, 'switching tabs shows skeleton cards, see skeleton-loader.md')))
C['skeleton-loader'] = dict(title='Skeletons and loaders', where='/ at 1440 px', body='''
Skeleton cards mirror the post card: a 640×248 white island (padding 18 20) with a 40 px circle and 10 px bars (radius 100, #E5E5E5 light, #353436 dark, 12 px apart), pulsing opacity 1 → .5 every second (linear, alternate, infinite) once the app is loaded (`.app-loaded .skeleton`). Unloaded images pulse the same way. The dot loader is three 4 px dots (4 px apart, secondary colour) pulsing .2 → .8. Spinners are a rotating ring (500 ms linear). The infinite-scroll list loader (`.content-list__loader`) was not visible in our runs because the next page arrived before it rendered.''',
    states=dict(default=(D, 'skeleton card, dot loader'), hover=(B, 'not interactive'), **{'focus-visible': (B, 'not focusable')}, pressed=(B, 'not interactive'),
                selected=(B, 'not applicable'), disabled=(B, 'not applicable'), loading=(D, 'pulse timing measured with getAnimations')))

STATES = ['default', 'hover', 'focus-visible', 'pressed', 'selected', 'disabled', 'loading']
state = json.load(open(os.path.join(root, 'research-state.json')))
for e in state['components']:
    st, note = C[e['component']]['states'][e['state']]
    e['status'], e['note'] = st, note
json.dump(state, open(os.path.join(root, 'research-state.json'), 'w'), indent=1, ensure_ascii=False)

for name, c in C.items():
    gen = open(os.path.join(root, 'raw', 'components-md', name + '.generated.md')).read()
    rows = '\n'.join(f"| {s} | {c['states'][s][0]} | {c['states'][s][1]} |" for s in STATES)
    sheet = f'_sheets/{name}.png'
    md = f"""# {c['title']}

Measured on {c['where']}. Contact sheet: [{sheet}]({sheet}). Cropped states: [{name}/]({name}/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/{name}*.json.
{c['body'].rstrip()}

## State coverage

| State | Status | Note |
|---|---|---|
{rows}

## Measurements (generated)

{gen.split(chr(10), 1)[1] if gen.startswith('<!--') else gen}
"""
    open(os.path.join(root, 'components', name + '.md'), 'w').write(md)
print('wrote', len(C), 'component docs; component states:',
      {s: sum(1 for e in state['components'] if e['status'] == s) for s in ('done', 'blocked', 'todo')})
