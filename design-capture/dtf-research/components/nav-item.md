# Left navigation item and group heading

Measured on / at 1440 px. Contact sheet: [_sheets/nav-item.png](_sheets/nav-item.png). Cropped states: [nav-item/](nav-item/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/nav-item*.json.

The left column is a 220 px sticky aside (top 60 px). Items are 202×48 pills: padding 0 10 0 12, radius 24, a 24 px icon with 12 px right margin, label 17/26 w400. Default background is transparent on the page colour; hover paints the content surface (#FFFFFF light, #232324 dark) instantly; the active item (current feed) keeps that surface and turns its icon accent #0B5DD7. Items in a group are 4 px apart (52 px pitch). Topic items replace the icon with a 28 px round avatar (10 px gap).

Group headings ("Сервисы", "Игры", "Темы", "DTF") are 202×22 buttons, 15/22 w400 in secondary text #595959, padding 0 6 0 12, 4 px below. A 16 px chevron is hidden (opacity 0) and fades in over 150 ms on hover or focus; clicking collapses the group (max-height, opacity, transform, 180 ms, `cubic-bezier(.22,1,.36,1)`). A "Показать все" (show all) item expands long lists. Pressing an item shows a ripple (currentColor at 7%, 450 ms ease-out).

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | items, group headings, show-all |
| hover | done | surface pill, instant |
| focus-visible | done | Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style |
| pressed | done | surface pill plus ripple |
| selected | done | active item: surface background + accent icon (`e2dEwfuq`) |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | blocked | this component has no loading state of its own |

## Measurements (generated)


### Measurements: `nav-item` (/ at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| aside | 1 | 220×940 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | position sticky; transition all |
| item | 6 | 202×48 | 0px 10px 0px 12px |  |  |  | 24px | #FFFFFF, transparent / #232324, transparent | #000000 / #C9CCCF | 17px/26px 400 |  | position relative; cursor pointer; transition all |
| itemIcon | 6 | 24×24 |  | 0px 12px 0px 0px |  |  |  | transparent / transparent | #0B5DD7, #595959 / #418AF4, #969C9D | 17px/26px 400 |  | cursor pointer; transition all |
| itemLabel | 6 | 24×24, 60.69×26, 84.03×26 |  | 0px 12px 0px 0px |  |  |  | transparent / transparent | #000000, #595959 / #C9CCCF, #969C9D | 17px/26px 400 |  | cursor pointer; transition all |
| groupHeading | 4 | 202×22 | 0px 6px 0px 12px | 0px 0px 4px 0px | 4px |  |  | transparent / transparent | #595959 / #969C9D | 15px/22px 400 |  | cursor pointer; transition all |
| groupHeadingChevron | 6 | 16×16 |  | 1px 0px 0px 0px |  |  |  | transparent / transparent | #595959 / #969C9D | 15px/22px 400 |  | opacity 0; position relative; cursor pointer; transition opacity 0.15s |
| group | 5 | 202×130, 202×182, 202×308 |  |  | 4px normal |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| appsPromo | 1 | 202×172 | 0px 10px | 28px 0px 0px 0px |  |  |  | transparent / transparent | #595959 / #969C9D | 17px/26px 400 |  | transition all |
| scrollNext | 1 | 32×932 | 8px 0px |  |  |  |  | transparent / transparent | #808080 / #969C9D | 17px/19.55px 400 |  | position fixed; cursor pointer; transition all |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| item-new | hover | a._1jPJHnAB: backgroundColor transparent → #FFFFFF | backgroundColor → #232324 |
| item-new | focus-visible (Tab from previous focusable, :focus-visible=true) | a._1jPJHnAB: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |
| item-new | pressed | a._1jPJHnAB: backgroundColor transparent → #FFFFFF | backgroundColor → #232324 |
| item-topic | hover | a._1jPJHnAB: backgroundColor transparent → #FFFFFF | backgroundColor → #232324 |
| item-topic | focus-visible (Tab from previous focusable, :focus-visible=true) | a._1jPJHnAB: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |
| item-topic | pressed | a._1jPJHnAB: backgroundColor transparent → #FFFFFF | backgroundColor → #232324 |
| item-discovery | hover | a._1jPJHnAB: backgroundColor transparent → #FFFFFF | backgroundColor → #232324 |
| group-heading | hover | span.h6EBfzHf: opacity 0 → 1 | opacity → 1 |
| group-heading | focus-visible (Tab from previous focusable, :focus-visible=true) | button.MaoZbL6q: outlineStyle none → auto, outlineColor #595959 → #101010, outlineWidth 3px → 1px; span.h6EBfzHf: opacity 0 → 1 | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px; opacity → 1 |
| group-heading | pressed | span.h6EBfzHf: opacity 0 → 1 | opacity → 1 |
| show-all | hover | button._1jPJHnAB: backgroundColor transparent → #FFFFFF | backgroundColor → #232324 |
| show-all | focus-visible (Tab from previous focusable, :focus-visible=true) | button._1jPJHnAB: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px |
| show-all | pressed | button._1jPJHnAB: backgroundColor transparent → #FFFFFF | backgroundColor → #232324 |

Other recorded states (raw values in the JSON): `selected`

Crops: [default--dark--1.webp](nav-item/default--dark--1.webp), [default--dark--2.webp](nav-item/default--dark--2.webp), [default--dark--3.webp](nav-item/default--dark--3.webp), [default--dark--group-heading.webp](nav-item/default--dark--group-heading.webp), [default--dark--item-discovery.webp](nav-item/default--dark--item-discovery.webp), [default--dark--item-new.webp](nav-item/default--dark--item-new.webp), [default--dark--item-topic.webp](nav-item/default--dark--item-topic.webp), [default--dark--show-all.webp](nav-item/default--dark--show-all.webp), [default--light--1.webp](nav-item/default--light--1.webp), [default--light--2.webp](nav-item/default--light--2.webp), [default--light--3.webp](nav-item/default--light--3.webp), [default--light--group-heading.webp](nav-item/default--light--group-heading.webp), [default--light--item-discovery.webp](nav-item/default--light--item-discovery.webp), [default--light--item-new.webp](nav-item/default--light--item-new.webp), [default--light--item-topic.webp](nav-item/default--light--item-topic.webp), [default--light--show-all.webp](nav-item/default--light--show-all.webp), [focus-visible--dark--group-heading.webp](nav-item/focus-visible--dark--group-heading.webp), [focus-visible--dark--item-new.webp](nav-item/focus-visible--dark--item-new.webp), [focus-visible--dark--item-topic.webp](nav-item/focus-visible--dark--item-topic.webp), [focus-visible--dark--show-all.webp](nav-item/focus-visible--dark--show-all.webp), [focus-visible--light--group-heading.webp](nav-item/focus-visible--light--group-heading.webp), [focus-visible--light--item-new.webp](nav-item/focus-visible--light--item-new.webp), [focus-visible--light--item-topic.webp](nav-item/focus-visible--light--item-topic.webp), [focus-visible--light--show-all.webp](nav-item/focus-visible--light--show-all.webp), [hover--dark--group-heading.webp](nav-item/hover--dark--group-heading.webp), [hover--dark--item-discovery.webp](nav-item/hover--dark--item-discovery.webp), [hover--dark--item-new.webp](nav-item/hover--dark--item-new.webp), [hover--dark--item-topic.webp](nav-item/hover--dark--item-topic.webp), [hover--dark--show-all.webp](nav-item/hover--dark--show-all.webp), [hover--light--group-heading.webp](nav-item/hover--light--group-heading.webp), [hover--light--item-discovery.webp](nav-item/hover--light--item-discovery.webp), [hover--light--item-new.webp](nav-item/hover--light--item-new.webp), [hover--light--item-topic.webp](nav-item/hover--light--item-topic.webp), [hover--light--show-all.webp](nav-item/hover--light--show-all.webp), [pressed--dark--group-heading.webp](nav-item/pressed--dark--group-heading.webp), [pressed--dark--item-new.webp](nav-item/pressed--dark--item-new.webp), [pressed--dark--item-topic.webp](nav-item/pressed--dark--item-topic.webp), [pressed--dark--show-all.webp](nav-item/pressed--dark--show-all.webp), [pressed--light--group-heading.webp](nav-item/pressed--light--group-heading.webp), [pressed--light--item-new.webp](nav-item/pressed--light--item-new.webp), [pressed--light--item-topic.webp](nav-item/pressed--light--item-topic.webp), [pressed--light--show-all.webp](nav-item/pressed--light--show-all.webp), [selected--dark--1.webp](nav-item/selected--dark--1.webp), [selected--light--1.webp](nav-item/selected--light--1.webp)

