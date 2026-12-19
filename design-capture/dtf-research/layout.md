# Layout

Measured from `getBoundingClientRect` and computed styles of the layout containers on every captured page and viewport (raw/layout/<page>--<viewport>.json, light theme; scripts/layout.py renders the table). All twelve pages share the same shell: every page measured identical column geometry at a given width, so one table covers them. Scroll behaviour comes from the motion runs (motion/motion.md), which sampled the positions of the header, tab bar and floating pill every 40 ms while scrolling.

## Shell per viewport (home feed; identical on the other pages)

| Viewport | Columns | Column widths (px) | Gutters (px) | Max width | Side offset (px) | Grid template | Header | Bottom tab bar |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1920 | 3 (left nav, main, right rail) | 220 / 640 / 320 | 50 / 50 | 1280px | 320 | 220px 640px 320px | 60 px sticky z10 | hidden |
| 1440 | 3 (left nav, main, right rail) | 220 / 640 / 320 | 50 / 50 | 1280px | 80 | 220px 640px 320px | 60 px sticky z10 | hidden |
| 1280 | 3 (left nav, main, right rail) | 220 / 640 / 320 | 50 / 50 | 1280px | 0 | 220px 640px 320px | 60 px sticky z10 | hidden |
| 1024 | 2 (left nav, main) | 220 / 640 | 24 | 884px | 70 | 220px 640px | 60 px sticky z10 | hidden |
| 768 | 1 (main) | 640 | - | 640px | 64 | 640px | 102 px sticky z10 (42 px promo strip + 60 px bar) | 728×50 floating at y=940, fixed, 20 px side padding, z2 |
| 390 | 1 (main) | 390 | - | 640px | 0 | 390px | 102 px fixed z10 | 358×50 floating at y=786, fixed, 16 px side padding, z2 |
| 360 | 1 (main) | 360 | - | 640px | 0 | 360px | 102 px fixed z10 | 328×50 floating at y=786, fixed, 16 px side padding, z2 |

Reading the table: the content column is always exactly 640 px wide when there is room for it, and it never grows. The page frame is 1280 px (220 + 50 + 640 + 50 + 320) and is centred, so on wide screens the extra width goes to the margins (320 px each side at 1920). At 1024 the right rail disappears and the two remaining columns sit 24 px apart, centred. Below 925 px the left navigation disappears into the tab bar and the 640 px column is centred (64 px margins at 768). On phones the column becomes the full width and cards lose their radius and side margins: they run edge to edge, stacked with 8 px of page colour between them, with 16 px inner side padding for text and 16 px insets for media.

## Breakpoints

The stylesheet's width queries cluster at five points (counts are rules): 640 px (`min-width:640px`, 69 rules: card radius, modal scale-in instead of slide-up, wider paddings), 925 px (`min-width:925px` 29 and `max-width:924px` 11: left aside shown, tab bar hidden), 1025 px (`max-width:1024px` 33 and `min-width:1025px` 11: desktop header and hover-heavy layouts) and 1240 px (`min-width:1240px`, 10: right rail shown). A few one-off queries sit at 340, 360, 399, 600, 988, 1365, 1366 and 1384 px. Input-type queries matter as much as width: `(hover:hover)` gates 148 rules, so no hover style ever applies on touch screens, and one rule targets `(hover:none) and (pointer:coarse)`.

## Fixed and sticky elements

| Element | Position | Where | z-index | Notes |
|---|---|---|---|---|
| Header | sticky, top 0 (1920 to 768); fixed at 390 and 360 | full width; contents aligned to the 1280 frame | 10 | never hides on scroll (tracked at 390 and 1440) |
| Left navigation | sticky, top 60 | 220 px column, 940 px tall at 1000 px viewport height | auto | scrolls internally with an overlay scrollbar; a 32 px "scroll next" strip sits at its right edge |
| Right rail | static | scrolls with the page | auto | |
| Bottom tab bar | fixed; bar bottom 8 px above the viewport edge at 390, 10 px at 768 | below 925 px only | 2 | floating glass pill; stays put on scroll |
| Floating action pill (articles) | pinned to the bottom of the viewport by its container (10 px above the tab bar on phones) | centred on the content column | auto | present from load; does not react to scroll |
| Scroll-to-top button | fixed, top 0 bottom 0 | a 52 px wide full-height strip at the left screen edge | 8 | fades in after scrolling (180 ms); the whole strip is the click target |
| Cookie banner | fixed, bottom left (desktop) or bottom centre, full width minus 16 px margins (phones) | | 2 | |
| Modal overlay | fixed, inset 0 | | 11 (`--layout-z-modal-overlay: calc(10 + 1)`) | padding 60 16 16 |

## Diagrams

1440 px (desktop, three columns):

```
|<-80->|<-------------------------- 1280 frame --------------------------->|<-80->|
+-------------------------------------------------------------------------------------+
| header 60 px, sticky, #D9F0FF   [logo 90] [promo link]          [search][write][in] |
+------+--------------+----+-----------------------------+----+--------------+------+
|      | left nav 220 | 50 |  main 640                   | 50 | right rail   |      |
|      | sticky top60 |    |  [feed sort row 30]         |    | 320          |      |
|      | items 202x48 |    |  +-----------------------+  |    | +----------+ |      |
|      | gap 4        |    |  | card island, r 28.656 |  |    | | widget   | |      |
|      |              |    |  | top corners only      |  |    | | 300 wide | |      |
|      |              |    |  +-----------------------+  |    | +----------+ |      |
|      |              |    |  8 px gap between islands   |    | 16 px gap    |      |
+------+--------------+----+-----------------------------+----+--------------+------+
page background #F2F2F2 (dark #161617); islands #FFFFFF (dark #232324)
```

390 px (phone):

```
+--------------------------------------+
| promo strip 42 px #E8F6FF             |  fixed header, 102 px in total
| bar 60 px: [<]      DTF               |
+--------------------------------------+
| tabs navbar 56: Популярное  Свежее [=]|  white, 1 px #E5E5E5 bottom line
+--------------------------------------+
| card, full bleed, no radius           |
| 16 px text padding, media inset 16    |
+--------------------------------------+   8 px page colour between cards
| card ...                              |
|                                       |
|  +--------------------------------+  |
|  | glass tab bar 358x50, r 50      |  |  fixed, 8 px from bottom, blur 17 px
|  +--------------------------------+  |
+--------------------------------------+
```

## Scroll behaviour

Neither bar reacts to scroll direction. At 390 px the header stays at top 0 and the tab bar at y = 786 through a 900 px scroll down, 400 px up and 600 px down again; at 1440 px the sticky header stays at top 0 and only the feed content moves. On article pages at 390 px the document scrolls inside the app container rather than the window (window.scrollY stayed 0 while the content moved), which matters if WTrain copies scroll-linked effects. Infinite scroll appends the next page of cards with no entrance animation; skeleton cards pulse while it loads.

## For WTrain

The shell translates directly: a centred 640 px reading column, a 220 px navigation column that collapses into a bottom tab bar below about 925 px, and an optional 320 px side rail from about 1240 px. WTrain's spec already asks for 48 px targets and a visible focus ring, which the tab bar (59.7×50 items) meets and dtf's 28 px counters do not; keep the floating glass bar but give its items labels or accessible names.
