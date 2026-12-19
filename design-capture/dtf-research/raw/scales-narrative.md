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
