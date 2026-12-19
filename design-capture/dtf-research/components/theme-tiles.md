# Theme preview tiles

Measured on /settings/appearance at 1440 px. Contact sheet: [_sheets/theme-tiles.png](_sheets/theme-tiles.png). Cropped states: [theme-tiles/](theme-tiles/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/theme-tiles*.json.

Five preview tiles (classic, contrast, gta, games, dtf) in a row with 8 px gaps: each 194.7×143.5, a 116 px preview with radius 12 drawing a miniature header, island and accent bar in that theme's colours, and a 17 px label below. Unselected tiles have a 1 px light border and a secondary label; the selected tile has an accent border of about 1.5 px (pixel-measured) and a primary label. Hover and press show no change.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | five tiles |
| hover | done | no change measured |
| focus-visible | done | Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style |
| pressed | done | no change measured |
| selected | done | accent border, primary label |
| disabled | blocked | premium themes are marked with a gem icon but stay clickable |
| loading | blocked | this component has no loading state of its own |

## Measurements (generated)


### Measurements: `theme-tiles` (/settings/appearance at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| tile | 5 | 194.66×143.55, 194.67×143.55 |  |  | 8px |  |  | transparent / transparent | #000000 / #FFFFFF | 17px/19.55px 400 |  | cursor pointer; transition all |
| preview | 5 | 194.66×116, 194.67×116 |  |  |  |  | 12px | #F2F2F2, #F5F5F5, #F8E6FF, #EDF2F7, #F4FAFF / #161617, #121212, #180D2B, #191427, #1B1C1D | #000000 / #FFFFFF | 17px/19.55px 400 |  | position relative; cursor pointer; transition all |
| previewInner | 5 | 174.66×116, 174.67×116, 194.66×36 | 0px 0px 0px 12px, 12px 12px 0px 12px | 20px 0px 0px 20px | 7px |  | 6px 0px 0px 0px | #D9F0FF, #FFFFFF, #F5F5F5, transparent / #26282B, #232324, #121212, #000000, transparent | #000000 / #C9CCCF, #FFFFFF | 17px/19.55px 400 |  | cursor pointer; transition all |
| label | 5 | 194.66×19.55, 194.67×19.55 |  |  |  |  |  | transparent / transparent | #000000, #595959 / #C9CCCF, #969C9D | 17px/19.55px 400 |  | cursor pointer; transition all |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| tile | hover | no computed change | no computed change |
| tile | focus-visible (Tab from previous focusable, :focus-visible=true) | button.b3kUJqmM: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px |
| tile | pressed | no computed change | no computed change |

Other recorded states (raw values in the JSON): `selected`

Crops: [default--dark--1.webp](theme-tiles/default--dark--1.webp), [default--dark--2.webp](theme-tiles/default--dark--2.webp), [default--dark--3.webp](theme-tiles/default--dark--3.webp), [default--dark--4.webp](theme-tiles/default--dark--4.webp), [default--dark--5.webp](theme-tiles/default--dark--5.webp), [default--dark--tile.webp](theme-tiles/default--dark--tile.webp), [default--light--1.webp](theme-tiles/default--light--1.webp), [default--light--2.webp](theme-tiles/default--light--2.webp), [default--light--3.webp](theme-tiles/default--light--3.webp), [default--light--4.webp](theme-tiles/default--light--4.webp), [default--light--5.webp](theme-tiles/default--light--5.webp), [default--light--tile.webp](theme-tiles/default--light--tile.webp), [focus-visible--dark--tile.webp](theme-tiles/focus-visible--dark--tile.webp), [focus-visible--light--tile.webp](theme-tiles/focus-visible--light--tile.webp), [hover--dark--tile.webp](theme-tiles/hover--dark--tile.webp), [hover--light--tile.webp](theme-tiles/hover--light--tile.webp), [pressed--dark--tile.webp](theme-tiles/pressed--dark--tile.webp), [pressed--light--tile.webp](theme-tiles/pressed--light--tile.webp), [selected--dark--1.webp](theme-tiles/selected--dark--1.webp), [selected--light--1.webp](theme-tiles/selected--light--1.webp)

