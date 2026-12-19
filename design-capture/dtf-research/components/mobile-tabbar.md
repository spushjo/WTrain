# Mobile bottom tab bar

Measured on / at 390 px (touch emulation). Contact sheet: [_sheets/mobile-tabbar.png](_sheets/mobile-tabbar.png). Cropped states: [mobile-tabbar/](mobile-tabbar/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/mobile-tabbar*.json.

A floating glass bar: the wrapper is 390×66 with padding 8 16, the bar 358×50 radius 50, background rgba(255,255,255,.5) (dark rgba(59,59,59,.26)) with `backdrop-filter: blur(17px)` and inset hairlines. Six items 59.7×50, icons 28 px (one 24 px), no labels. Active item: icon colour #19A3FF. Press: the whole bar bounces (300 ms), the icon pops (300 ms) and a ripple runs (450 ms). The bar stays fixed while scrolling.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done |  |
| hover | blocked | touch device: hover styles are gated by (hover:hover) and never apply |
| focus-visible | done | Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style |
| pressed | done | bounce + ripple |
| selected | done | active item #19A3FF |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | blocked | this component has no loading state of its own |

## Measurements (generated)


### Measurements: `mobile-tabbar` (/ at 390 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| bar | 1 | 390×66 | 8px 16px |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | zIndex 2; position fixed; transition transform 0.25s cubic-bezier(0.27, 1.01, 0.53, 1.01) |
| tabbar | 1 | 358×50 |  |  |  |  | 50px | #FFFFFF/0.5 / #3B3B3B/0.26 | #000000 / #FFFFFF | 17px/26px 400 | #DADADA/0.31 0px 0px 0px 1px inset, #FFFFFF/0.1 1px 1px 0px 0px inset,… | backdropFilter blur(17px); transition all |
| item | 6 | 59.66×50, 59.67×50 |  |  |  |  |  | transparent / transparent | #19A3FF, #000000 / #19A3FF, #FFFFFF | 17px/26px 500 |  | position relative; cursor pointer; transition all |
| icon | 6 | 24×24, 28×28 |  |  |  |  |  | transparent / transparent | #19A3FF, #000000 / #19A3FF, #FFFFFF | 17px/26px 500 |  | cursor pointer; transition transform 0.3s cubic-bezier(0.34, 1.56, 0.64, 1) |
| active | 1 | 59.66×50 |  |  |  |  |  | transparent / transparent | #19A3FF / #19A3FF | 17px/26px 500 |  | position relative; cursor pointer; transition all |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| item | hover | n/a: touch device: no hover | |
| item | focus-visible (Tab from previous focusable, :focus-visible=true) | a.tabbar__item: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |
| item | pressed | svg.icon: w 28 → 34.2, h 28 → 34.2, transform none → matrix(1.17998, 0, 0, 1.17998, 0, 0); use: w 20.6 → 25.2, h 20.6 → 25.2 | w → 34.2, h → 34.2, transform → matrix(1.18002, 0, 0, 1.18002, 0, 0); w → 25.2, h → 25.2 |

Other recorded states (raw values in the JSON): `selected`

Crops: [default--dark--1.webp](mobile-tabbar/default--dark--1.webp), [default--dark--item.webp](mobile-tabbar/default--dark--item.webp), [default--light--1.webp](mobile-tabbar/default--light--1.webp), [default--light--item.webp](mobile-tabbar/default--light--item.webp), [focus-visible--dark--item.webp](mobile-tabbar/focus-visible--dark--item.webp), [focus-visible--light--item.webp](mobile-tabbar/focus-visible--light--item.webp), [pressed--dark--item.webp](mobile-tabbar/pressed--dark--item.webp), [pressed--light--item.webp](mobile-tabbar/pressed--light--item.webp), [selected--dark--1.webp](mobile-tabbar/selected--dark--1.webp), [selected--light--1.webp](mobile-tabbar/selected--light--1.webp)

