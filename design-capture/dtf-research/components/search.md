# Search

Measured on / at 1440 px: open, type "Elden Ring", Escape. Contact sheet: [_sheets/search.png](_sheets/search.png). Cropped states: [search/](search/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/search*.json.

The search button opens an overlay: underlay rgba(0,0,0,.5) fading in over 200 ms, and a 640×48 field (radius 24) at the top of the main column with a results popover below (640 wide, white, radius 28.656). Results are grouped in sections with 15/22 w500 headings; rows 34 px (topics, users) or 52 px (posts) with 36 px avatars; hover #F2F2F2 (#313131 dark). A spinner (500 ms linear) shows while results load. Arrow keys did not move a highlight; Escape closes.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | open empty |
| hover | done | result row |
| focus-visible | done | field focused on open; result rows not keyboard-navigable |
| pressed | done |  |
| selected | blocked | no highlighted result state |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | done | spinner while results load |

## Measurements (generated)


### Measurements: `search` (/ at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| section | 2 | 616×198, 616×34 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | None/None None |  |  |
| heading | 1 | 616×26 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | None/None None |  |  |
| title | 1 | 46.9×26 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | None/None None |  |  |
| list | 2 | 616×164, 616×34 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | None/None None |  |  |
| item | 3 | 616×34, 616×52 |  |  |  |  |  | #F2F2F2, transparent / #313131, transparent | #000000 / #C9CCCF | None/None None |  |  |
| field | 1 | 640×48 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | None/None None |  |  |
| input | 1 | 560×48 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | None/None None |  |  |
| popover | 1 | 640×288 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | None/None None |  |  |

Other recorded states (raw values in the JSON): `openEmpty`, `underlay`, `loading`, `results`, `itemHover`, `keyboard`, `closed`

Crops: [default--dark--1.webp](search/default--dark--1.webp), [default--light--1.webp](search/default--light--1.webp), [item-hover--dark--1.webp](search/item-hover--dark--1.webp), [item-hover--light--1.webp](search/item-hover--light--1.webp), [item-keyboard--dark--1.webp](search/item-keyboard--dark--1.webp), [item-keyboard--light--1.webp](search/item-keyboard--light--1.webp), [loading--dark--1.webp](search/loading--dark--1.webp), [loading--light--1.webp](search/loading--light--1.webp), [open-empty--dark--1.webp](search/open-empty--dark--1.webp), [open-empty--light--1.webp](search/open-empty--light--1.webp), [results--dark--1.webp](search/results--dark--1.webp), [results--light--1.webp](search/results--light--1.webp)

