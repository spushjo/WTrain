# Headline list card (news widget)

Measured on / at 1440 px. Contact sheet: [_sheets/headline-card.png](_sheets/headline-card.png). Cropped states: [headline-card/](headline-card/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/headline-card*.json.

A white island in the feed column (640 wide, 20 px padding, radius 28.656 px via superellipse corners) listing short news headlines. Each item is a 52 px block (12 px apart): the headline at 17/26 w400 wrapping to two lines, with a compact comment counter (16 px icon, 13/18 count) 8 px after the text. A "Показать ещё" (show more) text button, 17/26 w500, sits 16 px below the list and appends more items without animation.

Hover on headline links drops opacity to .72 (rule `.news-widget__title:hover`), instant. The counter turns accent on hover with a 10% accent circle behind the icon. While more items load the list shows the dot loader.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done |  |
| hover | done | title opacity .72, counter accent |
| focus-visible | done | Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style |
| pressed | done |  |
| selected | blocked | list items have no selected state |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | done | dot loader while "show more" fetches (extra `loading` in the record) |

## Measurements (generated)


### Measurements: `headline-card` (/ at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| widget | 1 | 640×326 | 20px |  |  |  | 28.656px | #FFFFFF / #232324 | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| item | 3 | 600×52 |  | 0px 0px 12px 0px |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| title | 3 | 491.7×46, 574.48×46, 599.75×46 |  | 0px 8px 0px 0px |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | cursor pointer; transition all |
| counter | 3 | 38.63×22, 45.92×22 |  |  | 2px |  |  | transparent / transparent | #000000 / #C9CCCF | 13px/18px 400 |  | position relative; cursor pointer; transition all |
| counterIcon | 3 | 16×16 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 13px/18px 400 |  | cursor pointer; transition all |
| counterLabel | 3 | 14.63×18, 21.92×18 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 13px/18px 400 |  | cursor pointer; transition all |
| showMore | 1 | 137.02×26 |  | 16px 0px 0px 0px |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 500 |  | cursor pointer; transition all |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| title | hover | a.news-widget__title: opacity 1 → 0.72 | opacity → 0.72 |
| title | focus-visible (Tab from previous focusable, :focus-visible=true) | a.news-widget__title: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |
| title | pressed | a.news-widget__title: opacity 1 → 0.72 | opacity → 0.72 |
| counter | hover | button.content-footer-button: color #000000 → #0B5DD7; div.content-footer-button__icon: color #000000 → #0B5DD7, backgroundColor transparent → #0B5DD7/0.1; svg.icon: color #000000 → #0B5DD7, fill #000000 → #0B5DD7; use: color #000000 → #0B5DD7, fill #000000 → #0B5DD7; div.content-footer-button__label: color #000000 → #0B5DD7 | color → #418AF4; color → #418AF4, backgroundColor → #418AF4/0.1; color → #418AF4, fill → #418AF4; color → #418AF4, fill → #418AF4; color → #418AF4 |
| counter | focus-visible (Tab from previous focusable, :focus-visible=true) | a.comments-counter: outlineStyle none → auto, outlineColor #595959 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |
| counter | pressed | button.content-footer-button: color #000000 → #0B5DD7; div.content-footer-button__icon: color #000000 → #0B5DD7, backgroundColor transparent → #0B5DD7/0.1; svg.icon: color #000000 → #0B5DD7, fill #000000 → #0B5DD7; use: color #000000 → #0B5DD7, fill #000000 → #0B5DD7; div.content-footer-button__label: color #000000 → #0B5DD7 | color → #418AF4; color → #418AF4, backgroundColor → #418AF4/0.1; color → #418AF4, fill → #418AF4; color → #418AF4, fill → #418AF4; color → #418AF4 |
| show-more | hover | button.news-widget__show-more: opacity 1 → 0.72 | opacity → 0.72 |
| show-more | focus-visible (Tab from previous focusable, :focus-visible=true) | button.news-widget__show-more: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px |
| show-more | pressed | button.news-widget__show-more: opacity 1 → 0.72 | opacity → 0.72 |

Other recorded states (raw values in the JSON): `loading`

Crops: [default--dark--1.webp](headline-card/default--dark--1.webp), [default--dark--counter.webp](headline-card/default--dark--counter.webp), [default--dark--show-more.webp](headline-card/default--dark--show-more.webp), [default--dark--title.webp](headline-card/default--dark--title.webp), [default--light--1.webp](headline-card/default--light--1.webp), [default--light--counter.webp](headline-card/default--light--counter.webp), [default--light--show-more.webp](headline-card/default--light--show-more.webp), [default--light--title.webp](headline-card/default--light--title.webp), [expanded--dark--1.webp](headline-card/expanded--dark--1.webp), [expanded--light--1.webp](headline-card/expanded--light--1.webp), [focus-visible--dark--counter.webp](headline-card/focus-visible--dark--counter.webp), [focus-visible--dark--show-more.webp](headline-card/focus-visible--dark--show-more.webp), [focus-visible--dark--title.webp](headline-card/focus-visible--dark--title.webp), [focus-visible--light--counter.webp](headline-card/focus-visible--light--counter.webp), [focus-visible--light--show-more.webp](headline-card/focus-visible--light--show-more.webp), [focus-visible--light--title.webp](headline-card/focus-visible--light--title.webp), [hover--dark--counter.webp](headline-card/hover--dark--counter.webp), [hover--dark--show-more.webp](headline-card/hover--dark--show-more.webp), [hover--dark--title.webp](headline-card/hover--dark--title.webp), [hover--light--counter.webp](headline-card/hover--light--counter.webp), [hover--light--show-more.webp](headline-card/hover--light--show-more.webp), [hover--light--title.webp](headline-card/hover--light--title.webp), [loading--dark--1.webp](headline-card/loading--dark--1.webp), [loading--light--1.webp](headline-card/loading--light--1.webp), [pressed--dark--counter.webp](headline-card/pressed--dark--counter.webp), [pressed--dark--show-more.webp](headline-card/pressed--dark--show-more.webp), [pressed--dark--title.webp](headline-card/pressed--dark--title.webp), [pressed--light--counter.webp](headline-card/pressed--light--counter.webp), [pressed--light--show-more.webp](headline-card/pressed--light--show-more.webp), [pressed--light--title.webp](headline-card/pressed--light--title.webp)

