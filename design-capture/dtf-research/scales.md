# Scales

Source: frequency inventories of every visible element on all 168 page captures (each capture sampled once; raw/inventory/*.json), aggregated by scripts/scales.py into raw/scales-data.json and rendered by scripts/gen_scales.py. Counts are element samples, so a value used by every feed card counts many times; read them as "how much of the screen uses this", not "how many rules declare it". Colour values are computed colours (hex), with alpha written as `@0.xx`.

## Colour

Text colour is extremely disciplined: only five computed text colours appear across all pages in each theme. In light: #000000 for primary text (54% of text samples), #595959 for secondary text and meta (38%), accent #0B5DD7 for links and active states (5%), #FFFFFF on primary buttons (1.3%) and green #30B03D for positive ratings (0.6%). Dark mirrors it with #C9CCCF, #969C9D, #418AF4, #FFFFFF and #33A03E. A tertiary grey #808080 (dark #969C9D) exists as a token and is used for small controls such as the scroll strips.

Backgrounds are a short neutral ramp plus the accent. Light: page #F2F2F2, surfaces #FFFFFF, pressed and skeleton fill #E5E5E5, minimal buttons #F2F2F2 → hover #E5E5E5 → pressed #DBDBDB, header #D9F0FF (a very light brand tint), accent #0B5DD7 for primary buttons. Dark: page #161617, surface #232324, raised buttons #2C2C2D and #333333, header #26282B, skeleton #353436, accent #418AF4. The greys are named by HSL lightness in the stylesheet (`--gray-96` = #F2F2F2, `--gray-26` = #232324), and the dark theme is a slightly cool near-black rather than pure black.

The accent family (light / dark): accent #0B5DD7 / #418AF4, accent-strong (hover) #2664BF / #598FDE, accent-strongest (pressed) #2A6DD1, accent-subtle #B3D1FF, accent-subtlest #E6EFFD (focus ring fill), brand #1793E6 (editorial tick, quote bar) and the tab bar's active #19A3FF. Borders and separators: #E5E5E5 hairlines (dark #353436) and 3% black borders on inputs.

## Contrast (WCAG 2.x ratios)

| Pair | Ratio | Passes |
|---|---:|---|
| #000000 text on #F2F2F2 page / #FFFFFF surface | 18.76 / 21.0 | AA, AAA |
| #595959 secondary on #F2F2F2 / #FFFFFF | 6.26 / 7.0 | AA (AAA on white only) |
| #0B5DD7 link on #F2F2F2 / #FFFFFF | 5.27 / 5.9 | AA |
| #FFFFFF on #0B5DD7 primary button (hover #2664BF) | 5.9 (5.74) | AA |
| #808080 tertiary on #FFFFFF / #F2F2F2 | 3.95 / 3.53 | large text and UI only |
| #30B03D rating on #FFFFFF / #F2F2F2 | 2.84 / 2.53 | fails AA for text |
| #19A3FF active tab icon on white glass | 2.72 | fails 3:1 for UI components |
| #1793E6 brand tick and quote bar on #FFFFFF | 3.31 | passes 3:1 for graphics |
| #E5E5E5 hairline on #FFFFFF | 1.26 | decorative only |
| #C9CCCF text on #161617 / #232324 (dark) | 11.21 / 9.74 | AA, AAA |
| #969C9D secondary on #161617 / #232324 | 6.49 / 5.64 | AA |
| #418AF4 link on #161617 / #232324 | 5.31 / 4.61 | AA |
| #FFFFFF on #418AF4 dark primary button | 3.41 | fails AA for 17 px w500 text (needs 4.5) |
| #33A03E rating on #232324 | 4.66 | AA |

WTrain should keep dtf's main text pairs (they are excellent) and fix the three failures: positive-rating green on light surfaces, the light-blue active tab icon, and white text on the dark-theme primary button.

## Typography

One family, Roboto, at three weights (400, 500, 700); no letter-spacing anywhere (every sample is `normal`). Twenty-one size/line-height/weight combinations appear, but six carry 92% of all text: 15/22 w500 (names, labels, 33%), 17/26 w400 (body and navigation, 22%), 15/22 w400 (tabs, secondary body, 17%), 13/18 w400 (meta, 12%), 20/26 w500 (card and article titles, 4%) and 13/13 w500 (small buttons, 4%). Then 18/24 w500 (h2), 13/18 w500 (compact names), 15/19 w400 (compact comments), 17/17 w500 and 15/15 w500 (button labels with line-height equal to size) and 22/30 w500 (modal title). Quotes use 22/30 w400 (measured separately in components/article-typography.md; too rare to show in the page inventories).

Inferred scale: sizes 13, 15, 17, 20 (plus 18 and 22 for headings and quotes) with line heights 18, 22, 26, 26 (24 and 30). The steps are +2 px from 13 to 17 then +3 (20), a compact scale for a dense feed; line heights are on a 2 px grid and roughly 1.3–1.5× the size. Outliers: 10/14 (rank change badge), 16/24 (radio captions, h3), 17/19.55 and 15/17.25 (UA default `normal` line height on buttons and tabs where dtf did not set one).

## Spacing

| Fit | Share of spacing and gap samples on the grid |
|---|---:|
| 2 px | 93.7% |
| 4 px | 70.9% |
| 8 px | 24.7% |
| 6 px | 16.5% |
| 10 px | 21.4% |

Most frequent values: 4, 8, 20, 12, 2, 10, 16, 6, 1, 35, 14, 31, 24, 18. Two readings fit the data, and the evidence favours the first.

The first reading is a 4 px base grid with half steps (confidence medium-high). 70.9% of spacing samples fall on 4 px multiples, and the large structural values are all on it: 20 px card padding, 12 px gaps between a title and the next block, 8 px between islands, 16 px widget padding and phone side padding, 24 px media insets and radii, 48 px nav items, 60 px header. The off-grid 29% is dominated by 2 px (icon and counter gaps), 10 px (nav item and logo padding, button side padding), 6 px (pill padding) and 35 px (the right padding of text blocks), which read as deliberate half-steps and one-off optical corrections rather than a different system.

The second reading is a 2 px grid (93.7% fit, confidence low as a design intent). It explains almost everything only because it is so fine; nearly every designer-chosen integer below 40 is even. It is not useful as a constraint.

An 8 px grid does not fit (25%): 20 and 12 are among the most common values. For WTrain: a 4 px base with the steps 2, 4, 8, 12, 16, 20, 24, 32, 48 matches dtf's rhythm.

## Radius

Radius values cluster into four families. Pills and circles: 30 (reaction pills), 50% and 100% (avatars, icon buttons), 100 px, and button radii equal to their height (28 for size s, 34 for m, 42 for l, 48 and 50 for xl and the tab bar). Islands: 24 px declared, rendered as 28.656 px through `corner-shape: superellipse(1.3)` with `--smooth-corners-scale: 1.194` where supported (cards, widgets, popovers, modals); cards round only their top corners in the feed. Media: 10 px (images and video), 12 px (bordered media, theme preview, skeleton blocks). Small: 4 px (video slider), 2 px (quote bar), 3, 6, 8, 9 px one-offs. The cookie banner (25) and field wrappers (21 and 24) follow the "radius = half the height" rule.

Inferred scale: 2, 4, 10, 12, 24 (smoothed), full. WTrain can adopt "half the height" for every pill-shaped control and 24 px smoothed corners for surfaces.

## Shadows and elevation

dtf is almost flat. Islands have no shadow; separation comes from the page colour between them. Seen shadows, by role: hairlines drawn as box-shadows (`0 -1px 0 0` header line in the header colour; `inset 0 -1px 0 0 #E5E5E5` under navbars; `0 0 0 1px #E5E5E5` around bordered cards); secondary buttons `0 0 2px rgba(0,0,0,.04), 0 1px 2px rgba(0,0,0,.1), inset 0 -1px 0 rgba(0,0,0,.06)`, lifting on hover; popovers and toasts `0 4px 20px rgba(0,0,0,.08), 0 0 1px rgba(0,0,0,.16)` (dark: `0 4px 20px rgba(103,103,103,.32), 0 0 0 1px #363636`); the cookie banner `0 0 25px rgba(0,0,0,.1)`; glass surfaces (tab bar, floating pill) with three inset hairlines; focus rings on fields `0 0 0 3px #E6EFFD`; and 3 px rings in the surface colour around avatars that overlap a cover. So there are three elevation levels: flat (islands), raised (secondary buttons) and floating (popovers, toasts, banner, glass bars).

## Other

Opacity is used for state, not decoration: .72 for hover and pressed on icons and links, .5 for disabled buttons, 0 to hide the nav chevron and media thumbnails until loaded. Backdrop blur appears in three values: 15 px (modal overlay), 17 px (tab bar and floating pill), 20 px (small translucent close buttons). The z-index ladder is short: 1 (in-card layers), 2 (tab bar, cookie banner, write button), 8 (scroll-to-top), 10 (header), 11 (modal overlay).

## Frequency tables (generated)

Source: 168 page inventories in raw/inventory (every visible element sampled once per capture; counts are element samples, not unique elements). Regenerate with `python3 -I scripts/scales.py . && python3 -I scripts/gen_scales.py .`.

### Colours (text)

#### color (light), 5 distinct values, 13388 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `text #000000` | 7247 | 54.1% | 12 | `a.author__name` |
| `text #595959` | 5141 | 38.4% | 12 | `a.tabs__tab` |
| `text #0B5DD7` | 744 | 5.6% | 12 | `a.` |
| `text #FFFFFF` | 177 | 1.3% | 12 | `button.button.button--size-l` |
| `text #30B03D` | 79 | 0.6% | 12 | `div.subsite-rating.subsite-rating--positive` |

#### color (dark), 5 distinct values, 13104 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `text #C9CCCF` | 7087 | 54.1% | 12 | `a.author__name` |
| `text #969C9D` | 5004 | 38.2% | 12 | `a.tabs__tab` |
| `text #418AF4` | 717 | 5.5% | 12 | `a.` |
| `text #FFFFFF` | 217 | 1.7% | 12 | `button.button.button--size-l` |
| `text #33A03E` | 79 | 0.6% | 12 | `div.subsite-rating.subsite-rating--positive` |
### Backgrounds

#### background (light), 32 distinct values, 7945 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `#F2F2F2` | 4090 | 51.5% | 12 | `button.button.button--size-m` |
| `#FFFFFF` | 1329 | 16.7% | 12 | `a._1jPJHnAB` |
| `#E5E5E5` | 1264 | 15.9% | 12 | `div.ryLANP8-` |
| `#595959` | 253 | 3.2% | 12 | `div.dot-loader__item` |
| `#AFAFAF` | 200 | 2.5% | 1 | `span.sU8Av-ek` |
| `#0B5DD7` | 173 | 2.2% | 12 | `button.button.button--size-l` |
| `#D9F0FF` | 98 | 1.2% | 12 | `div._5KCvTuTZ` |
| `#FFFFFF @0.50` | 66 | 0.8% | 12 | `button.button.button--size-xl` |
| `#FFFFFF @0.30` | 61 | 0.8% | 5 | `div.andropov-video-player-slider__track` |
| `#F5F5F5` | 56 | 0.7% | 5 | `div._5KCvTuTZ` |
| `linear-gradient(to right, #30B03D 0px, #6AEA77 10%, #30B03D 20%)` | 51 | 0.6% | 12 | `span.HxI9YlyL` |
| `#000000` | 41 | 0.5% | 6 | `video.` |
| `#E8F6FF` | 36 | 0.5% | 12 | `div.header__distribution` |
| `linear-gradient(to top, #FFFFFF, #000000 @0.00)` | 36 | 0.5% | 12 | `div.bar.bar--bottom` |
| `linear-gradient(0deg, #000000 @0.90 15%, #000000 @0.00)` | 34 | 0.4% | 5 | `div.andropov-video-player__panel` |
| `#FFFFFF @0.40` | 29 | 0.4% | 5 | `div.andropov-video-player-slider__bar.andropov-video-player-` |
| `#FDEFA0` | 22 | 0.3% | 4 | `div.reaction-item` |
| `#ECD2F1` | 14 | 0.2% | 1 | `div.ryLANP8-` |
| `#000000 @0.50` | 8 | 0.1% | 2 | `div.modal-overlay.modal-overlay--fit-cover` |
| `radial-gradient(50% 100% at 0% 0%, #009AFF @0.18, #009AFF @0.00), radial-gradient(39.68% 100% at 100% 0%, #C400FF @0.18, rgba(196, 0,` | 7 | 0.1% | 1 | `div._2Ihm2HEX` |

12 rarer values omitted; full list in raw/scales-data.json.

#### background (dark), 41 distinct values, 7845 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `#333333` | 3961 | 50.5% | 12 | `button.button.button--size-m` |
| `#353436` | 1291 | 16.5% | 12 | `div.ryLANP8-` |
| `#232324` | 1113 | 14.2% | 12 | `a._1jPJHnAB` |
| `#969C9D` | 225 | 2.9% | 12 | `div.dot-loader__item` |
| `#5C5E5F` | 200 | 2.5% | 1 | `span.sU8Av-ek` |
| `#418AF4` | 173 | 2.2% | 12 | `button.button.button--size-l` |
| `#FFFFFF` | 123 | 1.6% | 12 | `button.banner-close.banner-close--1` |
| `#26282B` | 98 | 1.2% | 12 | `div._5KCvTuTZ` |
| `#2C2C2D` | 90 | 1.1% | 12 | `button.button.button--size-l` |
| `#3B3B3B @0.26` | 65 | 0.8% | 12 | `button.button.button--size-xl` |
| `#FFFFFF @0.30` | 62 | 0.8% | 5 | `div.andropov-video-player-slider__track` |
| `linear-gradient(to right, #33A03E 0px, #6AEA77 10%, #33A03E 20%)` | 51 | 0.7% | 12 | `span.HxI9YlyL` |
| `#000000` | 48 | 0.6% | 7 | `div.vHogbxbv` |
| `#313335` | 36 | 0.5% | 12 | `div.header__distribution` |
| `linear-gradient(to top, #232324, #000000 @0.00)` | 36 | 0.5% | 12 | `div.bar.bar--bottom` |
| `linear-gradient(0deg, #000000 @0.90 15%, #000000 @0.00)` | 34 | 0.4% | 5 | `div.andropov-video-player__panel` |
| `#FFFFFF @0.40` | 27 | 0.3% | 5 | `div.andropov-video-player-slider__bar.andropov-video-player-` |
| `#1C1C1C` | 21 | 0.3% | 3 | `div.radio__control` |
| `#433A09` | 20 | 0.3% | 3 | `div.reaction-item` |
| `#121212` | 14 | 0.2% | 1 | `div._5KCvTuTZ` |

21 rarer values omitted; full list in raw/scales-data.json.
### Borders

#### border (light), 7 distinct values, 1947 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `1px solid #FFFFFF (bottom/left/right/top)` | 1340 | 68.8% | 10 | `a.author__avatar-sticker` |
| `1px solid #E5E5E5 (bottom/left/right/top)` | 248 | 12.7% | 3 | `a.andropov-link` |
| `1px solid #000000 @0.03 (bottom/left/right/top)` | 216 | 11.1% | 4 | `div.comments-form.comments-form--collapsed` |
| `1px solid #000000 @0.00 (left)` | 63 | 3.2% | 1 | `div.comment-branch.comment-branch--interactable` |
| `1px solid #0B5DD7 (bottom/left/right/top)` | 56 | 2.9% | 3 | `div.radio__control` |
| `4px solid #000000 @0.30 (bottom/left/right)` | 18 | 0.9% | 4 | `div.spinner.spinner--default` |
| `4px solid #FFFFFF (top)` | 6 | 0.3% | 4 | `div.spinner.spinner--default` |

#### border (dark), 8 distinct values, 1901 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `1px solid #232324 (bottom/left/right/top)` | 1300 | 68.4% | 10 | `a.author__avatar-sticker` |
| `1px solid #353436 (bottom/left/right/top)` | 227 | 11.9% | 3 | `a.andropov-link` |
| `1px solid #000000 @0.03 (bottom/left/right/top)` | 216 | 11.4% | 4 | `div.comments-form.comments-form--collapsed` |
| `1px solid #418AF4 (bottom/left/right/top)` | 56 | 2.9% | 3 | `div.radio__control` |
| `1px solid #000000 @0.00 (left)` | 54 | 2.8% | 1 | `div.comment-branch.comment-branch--interactable` |
| `4px solid #000000 @0.30 (bottom/left/right)` | 24 | 1.3% | 5 | `div.spinner.spinner--default` |
| `1px solid #363636 (bottom/left/right/top)` | 16 | 0.8% | 1 | `label.field__wrapper` |
| `4px solid #FFFFFF (top)` | 8 | 0.4% | 5 | `div.spinner.spinner--default` |
### Type combinations (family size/line-height weight letter-spacing)

#### type (light), 21 distinct values, 13388 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `Roboto 15px/22px w500 lsnormal` | 4483 | 33.5% | 12 | `a.author__name` |
| `Roboto 17px/26px w400 lsnormal` | 2911 | 21.7% | 12 | `a.` |
| `Roboto 15px/22px w400 lsnormal` | 2338 | 17.5% | 12 | `a.tabs__tab` |
| `Roboto 13px/18px w400 lsnormal` | 1562 | 11.7% | 12 | `a.` |
| `Roboto 20px/26px w500 lsnormal` | 557 | 4.2% | 11 | `a.` |
| `Roboto 13px/13px w500 lsnormal` | 528 | 3.9% | 11 | `button.button.button--size-s` |
| `Roboto 18px/24px w500 lsnormal` | 194 | 1.4% | 4 | `div._0U9bhRna` |
| `Roboto 13px/18px w500 lsnormal` | 170 | 1.3% | 12 | `a.author__name` |
| `Roboto 15px/19px w400 lsnormal` | 166 | 1.2% | 7 | `div.content-comment__text` |
| `Roboto 17px/17px w500 lsnormal` | 103 | 0.8% | 12 | `button.button.button--size-l` |
| `Roboto 15px/15px w500 lsnormal` | 98 | 0.7% | 12 | `button.button.button--size-m` |
| `Roboto 13px/16px w400 lsnormal` | 90 | 0.7% | 12 | `span.HxI9YlyL` |
| `Roboto 17px/26px w500 lsnormal` | 54 | 0.4% | 5 | `div.discovery-list__title` |
| `Roboto 17px/19.55px w400 lsnormal` | 35 | 0.3% | 1 | `div.K0bZe5rs` |
| `Roboto 15px/17.25px w400 lsnormal` | 32 | 0.2% | 5 | `button.tabs__tab` |
| `Roboto 10px/14px w400 lsnormal` | 21 | 0.2% | 1 | `span.subsite-rank__change.subsite-rank__change--positive` |
| `Roboto 16px/24px w400 lsnormal` | 21 | 0.2% | 1 | `div.radio__caption` |
| `Roboto 16px/24px w700 lsnormal` | 7 | 0.1% | 1 | `span.` |
| `Roboto 13px/17.94px w400 lsnormal` | 7 | 0.1% | 1 | `span._9vtwmli2` |
| `Roboto 17px/26px w700 lsnormal` | 7 | 0.1% | 1 | `b.` |
| `Roboto 22px/30px w500 lsnormal` | 4 | 0.0% | 1 | `div.auth-page-layout__title` |

#### type (dark), 21 distinct values, 13104 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `Roboto 15px/22px w500 lsnormal` | 4365 | 33.3% | 12 | `a.author__name` |
| `Roboto 17px/26px w400 lsnormal` | 2859 | 21.8% | 12 | `a.` |
| `Roboto 15px/22px w400 lsnormal` | 2282 | 17.4% | 12 | `a.tabs__tab` |
| `Roboto 13px/18px w400 lsnormal` | 1521 | 11.6% | 12 | `a.` |
| `Roboto 20px/26px w500 lsnormal` | 540 | 4.1% | 11 | `a.` |
| `Roboto 13px/13px w500 lsnormal` | 532 | 4.1% | 11 | `button.button.button--size-s` |
| `Roboto 18px/24px w500 lsnormal` | 194 | 1.5% | 4 | `div._0U9bhRna` |
| `Roboto 13px/18px w500 lsnormal` | 174 | 1.3% | 12 | `a.author__name` |
| `Roboto 15px/19px w400 lsnormal` | 158 | 1.2% | 7 | `div.content-comment__text` |
| `Roboto 17px/17px w500 lsnormal` | 103 | 0.8% | 12 | `button.button.button--size-l` |
| `Roboto 15px/15px w500 lsnormal` | 98 | 0.7% | 12 | `button.button.button--size-m` |
| `Roboto 13px/16px w400 lsnormal` | 90 | 0.7% | 12 | `span.HxI9YlyL` |
| `Roboto 17px/26px w500 lsnormal` | 54 | 0.4% | 5 | `div.discovery-list__title` |
| `Roboto 17px/19.55px w400 lsnormal` | 35 | 0.3% | 1 | `div.K0bZe5rs` |
| `Roboto 15px/17.25px w400 lsnormal` | 32 | 0.2% | 5 | `button.tabs__tab` |
| `Roboto 10px/14px w400 lsnormal` | 21 | 0.2% | 1 | `span.subsite-rank__change.subsite-rank__change--positive` |
| `Roboto 16px/24px w400 lsnormal` | 21 | 0.2% | 1 | `div.radio__caption` |
| `Roboto 16px/24px w700 lsnormal` | 7 | 0.1% | 1 | `span.` |
| `Roboto 13px/17.94px w400 lsnormal` | 7 | 0.1% | 1 | `span._9vtwmli2` |
| `Roboto 17px/26px w700 lsnormal` | 7 | 0.1% | 1 | `b.` |
| `Roboto 22px/30px w500 lsnormal` | 4 | 0.0% | 1 | `div.auth-page-layout__title` |
### Spacing (padding and margin, per side)

#### spacing (light), 342 distinct values, 43473 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `padding 20px` | 7103 | 16.3% | 12 | `a.header__logo` |
| `padding 8px` | 6207 | 14.3% | 12 | `a._1jPJHnAB` |
| `margin 12px` | 3824 | 8.8% | 12 | `div.JniOJG1z` |
| `padding 16px` | 3298 | 7.6% | 12 | `a.header__logo` |
| `padding 12px` | 3092 | 7.1% | 12 | `a._1jPJHnAB` |
| `padding 10px` | 2552 | 5.9% | 12 | `a.header__logo` |
| `padding 4px` | 1849 | 4.3% | 12 | `a.sidebar-apps-promo__store` |
| `margin 20px` | 1714 | 3.9% | 12 | `button.banner-close.banner-close--1` |
| `padding 6px` | 1467 | 3.4% | 12 | `a.context-list-option.context-list-option--with-art` |
| `margin 10px` | 1315 | 3.0% | 12 | `div.andropov-media.andropov-media--rounded` |
| `margin 4px` | 1192 | 2.7% | 12 | `button.MaoZbL6q` |
| `padding 35px` | 1133 | 2.6% | 12 | `div.block-text` |
| `margin 8px` | 1058 | 2.4% | 12 | `a.news-widget__title` |
| `padding 1px` | 796 | 1.8% | 11 | `button.button.button--size-s` |
| `margin 6px` | 767 | 1.8% | 10 | `a.app-source-icon` |
| `padding 14px` | 734 | 1.7% | 12 | `button.button.button--size-m` |
| `padding 2px` | 592 | 1.4% | 10 | `div.content-modified` |
| `margin -4px` | 557 | 1.3% | 10 | `a.comments-counter.content-footer__item` |
| `margin 2px` | 481 | 1.1% | 12 | `div.skeleton-bar` |
| `padding 31px` | 370 | 0.9% | 10 | `div.block-text` |
| `margin 16px` | 244 | 0.6% | 7 | `a.comment-action` |
| `margin 5px` | 236 | 0.5% | 12 | `div.comment-reactions-preview` |
| `margin 1px` | 189 | 0.4% | 12 | `span.h6EBfzHf` |
| `padding 24px` | 183 | 0.4% | 7 | `div._2Ihm2HEX` |
| `padding 18px` | 178 | 0.4% | 6 | `div.skeleton-content` |
| `margin -2px` | 158 | 0.4% | 12 | `div.andropov-link__hostname` |
| `margin -20px` | 142 | 0.3% | 12 | `div.scroll-with-arrows.recommendations-header__scroll` |
| `margin -1px` | 98 | 0.2% | 2 | `div.andropov-link__title` |
| `margin 22px` | 88 | 0.2% | 6 | `div.skeleton-content__header` |
| `margin 28px` | 79 | 0.2% | 9 | `div.sidebar-apps-promo` |

312 rarer values omitted; full list in raw/scales-data.json.
### Gap

#### gap (light), 14 distinct values, 24866 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `4px` | 10460 | 42.1% | 12 | `button.MaoZbL6q` |
| `8px` | 5541 | 22.3% | 12 | `button.b3kUJqmM` |
| `2px` | 5282 | 21.2% | 12 | `button.content-footer-button.content-footer-button--default` |
| `12px` | 1497 | 6.0% | 12 | `div.auth-page-layout__header` |
| `max(10px, min(14.2857% - 37.1429px, 20px))` | 938 | 3.8% | 9 | `div.content-footer` |
| `10px` | 594 | 2.4% | 12 | `a.context-list-option.context-list-option--with-art` |
| `1px` | 130 | 0.5% | 10 | `div.content-list` |
| `16px` | 117 | 0.5% | 10 | `a.user-card` |
| `6px` | 114 | 0.5% | 9 | `div.fNHkK5W-` |
| `7px` | 70 | 0.3% | 1 | `div.vHogbxbv` |
| `26px` | 48 | 0.2% | 12 | `div.RfG81WK4` |
| `24px` | 29 | 0.1% | 2 | `div.-wCE9pcP` |
| `20px` | 25 | 0.1% | 2 | `div.XOlxLs5F` |
| `32px` | 21 | 0.1% | 2 | `div.discovery__subsites` |
### Radius

#### radius (light), 27 distinct values, 21508 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `30px` | 6718 | 31.2% | 9 | `div.reaction-item` |
| `50%` | 3511 | 16.3% | 12 | `a.author__avatar-sticker` |
| `100%` | 2834 | 13.2% | 12 | `button.icon-button` |
| `4px` | 2803 | 13.0% | 12 | `div.andropov-video-player-slider__bar.andropov-video-player-` |
| `10px` | 1331 | 6.2% | 11 | `div.andropov-media.andropov-media--rounded` |
| `24px` | 1193 | 5.5% | 12 | `a._1jPJHnAB` |
| `100px` | 1024 | 4.8% | 12 | `div.comment-reactions-preview` |
| `28px` | 681 | 3.2% | 11 | `button.button.button--size-s` |
| `28.656px` | 206 | 1.0% | 12 | `a.andropov-link` |
| `2px` | 200 | 0.9% | 1 | `span.sU8Av-ek` |
| `42px` | 165 | 0.8% | 12 | `button.button.button--size-l` |
| `34px` | 135 | 0.6% | 12 | `button.button.button--size-m` |
| `12px` | 131 | 0.6% | 12 | `div.andropov-media.andropov-media--bordered` |
| `25px` | 84 | 0.4% | 12 | `div.cookie-consent-banner` |
| `0px 8px` | 70 | 0.3% | 1 | `div.comment-branch__arc` |
| `3px` | 70 | 0.3% | 1 | `div.ryLANP8-` |
| `9px` | 68 | 0.3% | 12 | `div.skeleton-bar` |
| `50px` | 66 | 0.3% | 12 | `button.button.button--size-xl` |
| `28.656px 0px` | 65 | 0.3% | 11 | `div._2Ihm2HEX` |
| `6px` | 47 | 0.2% | 2 | `div.I2yTeMqc` |
| `6px 0px` | 35 | 0.2% | 1 | `div.vHogbxbv` |
| `21px` | 24 | 0.1% | 3 | `label.field__wrapper` |

5 rarer values omitted; full list in raw/scales-data.json.
### Shadows

#### shadow (light), 12 distinct values, 893 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `#000000 @0.00 0px -1px 0px 0px` | 443 | 49.6% | 9 | `div.content.content--short` |
| `#D9F0FF 0px -1px 0px 0px` | 84 | 9.4% | 12 | `div.header` |
| `#000000 @0.10 0px 0px 25px 0px` | 84 | 9.4% | 12 | `div.cookie-consent-banner` |
| `#DADADA @0.31 0px 0px 0px 1px inset, #FFFFFF @0.10 1px 1px 0px 0px inset, #FFFFFF @0.10 -1px -1px 0px 0px inset` | 66 | 7.4% | 12 | `button.button.button--size-xl` |
| `#F8F8F8 0px 0px 0px 1px inset` | 61 | 6.8% | 12 | `button.banner-close.banner-close--1` |
| `#E5E5E5 0px -1px 0px 0px inset` | 56 | 6.3% | 10 | `div.navbar` |
| `#000000 @0.04 0px 0px 2px 0px, #000000 @0.10 0px 1px 2px 0px, #000000 @0.06 0px -1px 0px 0px inset` | 48 | 5.4% | 12 | `button.button.button--size-l` |
| `#E5E5E5 0px 0px 0px 1px` | 21 | 2.4% | 2 | `div.content.content--short` |
| `#FFFFFF 0px 0px 0px 3px` | 14 | 1.6% | 2 | `div.subsite-avatar.subsite-card__avatar` |
| `#E6EFFD 0px 0px 0px 3px` | 7 | 0.8% | 2 | `label.field__wrapper` |
| `#E5E5E5 0px 0px 0px 1px inset` | 5 | 0.6% | 1 | `div.entry-steam-pay-widget` |
| `#000000 @0.08 0px 4px 20px 0px, #000000 @0.16 0px 0px 1px 0px` | 4 | 0.4% | 1 | `div.modal-toggle-surface` |

#### shadow (dark), 12 distinct values, 884 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `#000000 @0.00 0px -1px 0px 0px` | 435 | 49.2% | 9 | `div.content.content--short` |
| `#26282B 0px -1px 0px 0px` | 84 | 9.5% | 12 | `div.header` |
| `#FFFFFF @0.07 0px 0px 25px 0px` | 84 | 9.5% | 12 | `div.cookie-consent-banner` |
| `#FFFFFF @0.01 0px 0px 0px 1px inset, #FFFFFF @0.10 1px 1px 0px 0px inset, #FFFFFF @0.10 -1px -1px 0px 0px inset` | 65 | 7.4% | 12 | `button.button.button--size-xl` |
| `#F8F8F8 0px 0px 0px 1px inset` | 61 | 6.9% | 12 | `button.banner-close.banner-close--1` |
| `#353436 0px -1px 0px 0px inset` | 56 | 6.3% | 10 | `div.navbar` |
| `#FFFFFF @0.02 0px 0px 0px 1px inset, #000000 @0.14 0px 1px 3px 0px` | 48 | 5.4% | 12 | `button.button.button--size-l` |
| `#353436 0px 0px 0px 1px` | 21 | 2.4% | 2 | `div.content.content--short` |
| `#232324 0px 0px 0px 3px` | 14 | 1.6% | 2 | `div.subsite-avatar.subsite-card__avatar` |
| `#FFFFFF @0.06 0px 0px 0px 3px` | 7 | 0.8% | 2 | `label.field__wrapper` |
| `#353436 0px 0px 0px 1px inset` | 5 | 0.6% | 1 | `div.entry-steam-pay-widget` |
| `#676767 @0.32 0px 4px 20px 0px, #363636 0px 0px 0px 1px` | 4 | 0.5% | 1 | `div.modal-toggle-surface` |
### Opacity

#### opacity (light), 149 distinct values, 2399 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `0` | 2061 | 85.9% | 12 | `div.andropov-media__thumbnail` |
| `0.8` | 79 | 3.3% | 11 | `div.dot-loader__item` |
| `0.2` | 34 | 1.4% | 1 | `div.reaction-item__image` |
| `0.796792` | 7 | 0.3% | 5 | `div.dot-loader__item` |
| `0.790084` | 6 | 0.3% | 6 | `div.dot-loader__item` |
| `0.799746` | 6 | 0.3% | 5 | `div.dot-loader__item` |
| `0.796764` | 5 | 0.2% | 5 | `div.dot-loader__item` |
| `0.5` | 4 | 0.2% | 1 | `button.button.button--size-xl` |
| `0.623367` | 3 | 0.1% | 3 | `div.dot-loader__item` |
| `0.294613` | 3 | 0.1% | 1 | `div.andropov-media__thumbnail` |

139 rarer values omitted; full list in raw/scales-data.json.
### Backdrop filters

#### backdrop (light), 3 distinct values, 135 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `blur(17px)` | 66 | 48.9% | 12 | `button.button.button--size-xl` |
| `blur(20px)` | 65 | 48.1% | 12 | `button.banner-close.banner-close--1` |
| `blur(15px)` | 4 | 3.0% | 1 | `div.modal-overlay.modal-overlay--fit-cover` |

#### backdrop (dark), 3 distinct values, 134 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `blur(20px)` | 65 | 48.5% | 12 | `button.banner-close.banner-close--1` |
| `blur(17px)` | 65 | 48.5% | 12 | `button.button.button--size-xl` |
| `blur(15px)` | 4 | 3.0% | 1 | `div.modal-overlay.modal-overlay--fit-cover` |
### z-index (value, position)

#### zindex (light), 12 distinct values, 3514 samples

| value | samples | share | pages | example element |
|---|---:|---:|---:|---|
| `1 relative` | 3043 | 86.6% | 11 | `a.user-card` |
| `2 fixed` | 129 | 3.7% | 12 | `a.write-button` |
| `1 absolute` | 123 | 3.5% | 12 | `button.banner-close.banner-close--1` |
| `0 relative` | 71 | 2.0% | 12 | `div.andropov-video-player` |
| `10 sticky` | 60 | 1.7% | 12 | `div.bar` |
| `10 fixed` | 24 | 0.7% | 12 | `div.bar` |
| `0 absolute` | 21 | 0.6% | 2 | `a.content__link` |
| `4 relative` | 14 | 0.4% | 2 | `div.subsite-card__header` |
| `3 relative` | 14 | 0.4% | 2 | `div.subsite-avatar.subsite-card__avatar` |
| `11 fixed` | 8 | 0.2% | 2 | `div.modal-overlay.modal-overlay--fit-cover` |
| `11 relative` | 4 | 0.1% | 1 | `div.quick-search__container` |
| `8 fixed` | 3 | 0.1% | 1 | `div.scroll-to-top` |

### Numeric fits (light inventories)

| grid | share of spacing+gap samples on grid |
|---|---:|
| 2 px | 93.7% |
| 4 px | 70.9% |
| 6 px | 16.5% |
| 8 px | 24.7% |
| 10 px | 21.4% |

Spacing values by frequency: 4 (14058), 8 (12840), 20 (8984), 12 (8413), 2 (6513), 10 (5435), 16 (3671), 6 (2348), 1 (1213), 35 (1133), 14 (802), 31 (370), 5 (236), 24 (221), 18 (220), 22 (88), 28 (79), 7 (70), 26 (69), 309.547 (64), 322.453 (48), 34.2344 (48), 70 (46), 80 (46), 320 (46), 3 (42), 295.953 (36), 50 (36), 32 (35), 11 (34)

Radius values by frequency: 30 (6718), 4 (2803), 10 (1331), 24 (1193), 100 (1024), 28 (681), 28.656 (282), 2 (200), 0 (181), 42 (165), 34 (135), 12 (131), 25 (84), 6 (82), 8 (73), 3 (70), 9 (68), 50 (66), 21 (24), 18 (18), 48 (12), 16 (3)

Font sizes by frequency: 15 (7117), 17 (3110), 13 (2357), 20 (557), 18 (194), 16 (28), 10 (21), 22 (4)
