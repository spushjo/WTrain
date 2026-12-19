# Sticky floating action pill

Measured on long read at 1440 and 390 px. Contact sheet: [_sheets/action-pill.png](_sheets/action-pill.png). Cropped states: [action-pill/](action-pill/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/action-pill*.json.

On article pages a floating pill (`content-footer--floating`) holds the article's counters: 167×40 at 1440, radius 50, padding 0 6, frosted glass: background rgba(255,255,255,.5) (dark rgba(59,59,59,.26)) with `backdrop-filter: blur(17px)` and a two-layer inset hairline (#DADADA at 31% plus a white 1 px top-left highlight). Inside: 28 px counter buttons with 20 px icons and 15/22 counts. It is present from load and does not move with scrolling (tracked in motion). A separate scroll-to-top control fades in after scrolling (180 ms ease). On 390 px the pill sits 10 px above the bottom tab bar, centred. The scroll-to-top control is a 52 px wide, full-height fixed strip at the left screen edge.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | 1440 and 390 px |
| hover | done | counter buttons turn accent with 10% circle; scroll-to-top |
| focus-visible | done | Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style |
| pressed | done |  |
| selected | blocked | a bookmarked state needs a logged-in action, which the brief forbids |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | blocked | this component has no loading state of its own |

## Measurements (generated)


### Measurements: `action-pill` (/id573499/5480257-obzor-igr-luchshie-i-hudshie-iz-projdennyh-igr at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| pill | 1 | 166.59×40 | 0px 6px |  | 8px |  | 50px | #FFFFFF/0.5 / #3B3B3B/0.26 | #000000 / #FFFFFF | 17px/26px 400 | #DADADA/0.31 0px 0px 0px 1px inset, #FFFFFF/0.1 1px 1px 0px 0px inset,… | backdropFilter blur(17px); transition all |
| button | 3 | 28×28, 55.3×28 |  |  | 2px |  |  | transparent / transparent | #000000 / #FFFFFF | 15px/22px 400 |  | position relative; cursor pointer; transition all |
| icon | 3 | 28×28 |  |  |  |  | 100% | transparent / transparent | #000000 / #FFFFFF | 15px/22px 400 |  | position relative; cursor pointer; transition all |
| label | 2 | 25.3×22 |  |  |  |  |  | transparent / transparent | #000000 / #FFFFFF | 15px/22px 400 |  | cursor pointer; transition all |
| svg | 3 | 20×20 |  |  |  |  |  | transparent / transparent | #000000 / #FFFFFF | 15px/22px 400 |  | cursor pointer; transition all |
| scrollToTop | 1 | 52×1000 | 0px 0px 24px 0px |  |  |  |  | transparent / transparent | #808080 / #969C9D | 17px/26px 400 |  | zIndex 8; position fixed; cursor pointer; transition all |
| scrollNext | 1 | 32×932 | 8px 0px |  |  |  |  | transparent / transparent | #808080 / #969C9D | 17px/19.55px 400 |  | position fixed; cursor pointer; transition all |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| pill-button | hover | button.content-footer-button: w 55.3 → 0, h 28 → 0, color #000000 → , backgroundColor transparent → , backgroundImage none → , borderTopWidth 0px → , boxShadow none → , opacity 1 → , transform none → , outlineStyle none → , outlineColor #000000 → , outlineWidth 3px → , outlineOffset 0px → , textDecorationLine none → , fill #000000 → , stroke none → , filter none → , backdropFilter none → , scale none → , borderTopLeftRadius 0px → , paddingLeft 0px →  | w → 0, h → 0, color → , backgroundColor → , backgroundImage → , borderTopWidth → , boxShadow → , opacity → , transform → , outlineStyle → , outlineColor → , outlineWidth → , outlineOffset → , textDecorationLine → , fill → , stroke → , filter → , backdropFilter → , scale → , borderTopLeftRadius → , paddingLeft →  |
| pill-button | focus-visible (Tab from previous focusable, :focus-visible=false) | button.content-footer-button: w 55.3 → 0, h 28 → 0, color #000000 → , backgroundColor transparent → , backgroundImage none → , borderTopWidth 0px → , boxShadow none → , opacity 1 → , transform none → , outlineStyle none → , outlineColor #000000 → , outlineWidth 3px → , outlineOffset 0px → , textDecorationLine none → , fill #000000 → , stroke none → , filter none → , backdropFilter none → , scale none → , borderTopLeftRadius 0px → , paddingLeft 0px →  | w → 0, h → 0, color → , backgroundColor → , backgroundImage → , borderTopWidth → , boxShadow → , opacity → , transform → , outlineStyle → , outlineColor → , outlineWidth → , outlineOffset → , textDecorationLine → , fill → , stroke → , filter → , backdropFilter → , scale → , borderTopLeftRadius → , paddingLeft →  |
| pill-button | pressed | button.content-footer-button: w 55.3 → 0, h 28 → 0, color #000000 → , backgroundColor transparent → , backgroundImage none → , borderTopWidth 0px → , boxShadow none → , opacity 1 → , transform none → , outlineStyle none → , outlineColor #000000 → , outlineWidth 3px → , outlineOffset 0px → , textDecorationLine none → , fill #000000 → , stroke none → , filter none → , backdropFilter none → , scale none → , borderTopLeftRadius 0px → , paddingLeft 0px →  | w → 0, h → 0, color → , backgroundColor → , backgroundImage → , borderTopWidth → , boxShadow → , opacity → , transform → , outlineStyle → , outlineColor → , outlineWidth → , outlineOffset → , textDecorationLine → , fill → , stroke → , filter → , backdropFilter → , scale → , borderTopLeftRadius → , paddingLeft →  |
| scroll-to-top | hover | div.scroll-to-top: backgroundColor transparent → #E5E5E5 | backgroundColor → #2C2C2D |

Targets not found in this capture: pill-bookmark

### Measurements: `action-pill@390` (/id573499/5480257-obzor-igr-luchshie-i-hudshie-iz-projdennyh-igr at 390 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| pill | 1 | 166.59×40 | 0px 6px |  | 8px |  | 50px | #FFFFFF/0.5 / #3B3B3B/0.26 | #000000 / #FFFFFF | 17px/26px 400 | #DADADA/0.31 0px 0px 0px 1px inset, #FFFFFF/0.1 1px 1px 0px 0px inset,… | backdropFilter blur(17px); transition all |
| button | 3 | 28×28, 55.3×28 |  |  | 2px |  |  | transparent / transparent | #000000 / #FFFFFF | 15px/22px 400 |  | position relative; cursor pointer; transition all |
| tabbar | 1 | 358×50 |  |  |  |  | 50px | #FFFFFF/0.5 / #3B3B3B/0.26 | #000000 / #FFFFFF | 17px/26px 400 | #DADADA/0.31 0px 0px 0px 1px inset, #FFFFFF/0.1 1px 1px 0px 0px inset,… | backdropFilter blur(17px); transition all |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| m390-pill-button | focus-visible (Tab from previous focusable, :focus-visible=false) | button.content-footer-button: w 55.3 → 0, h 28 → 0, color #000000 → , backgroundColor transparent → , backgroundImage none → , borderTopWidth 0px → , boxShadow none → , opacity 1 → , transform none → , outlineStyle none → , outlineColor #000000 → , outlineWidth 3px → , outlineOffset 0px → , textDecorationLine none → , fill #000000 → , stroke none → , filter none → , backdropFilter none → , scale none → , borderTopLeftRadius 0px → , paddingLeft 0px →  | w → 0, h → 0, color → , backgroundColor → , backgroundImage → , borderTopWidth → , boxShadow → , opacity → , transform → , outlineStyle → , outlineColor → , outlineWidth → , outlineOffset → , textDecorationLine → , fill → , stroke → , filter → , backdropFilter → , scale → , borderTopLeftRadius → , paddingLeft →  |
| m390-pill-button | pressed | button.content-footer-button: w 55.3 → 0, h 28 → 0, color #000000 → , backgroundColor transparent → , backgroundImage none → , borderTopWidth 0px → , boxShadow none → , opacity 1 → , transform none → , outlineStyle none → , outlineColor #000000 → , outlineWidth 3px → , outlineOffset 0px → , textDecorationLine none → , fill #000000 → , stroke none → , filter none → , backdropFilter none → , scale none → , borderTopLeftRadius 0px → , paddingLeft 0px →  | w → 0, h → 0, color → , backgroundColor → , backgroundImage → , borderTopWidth → , boxShadow → , opacity → , transform → , outlineStyle → , outlineColor → , outlineWidth → , outlineOffset → , textDecorationLine → , fill → , stroke → , filter → , backdropFilter → , scale → , borderTopLeftRadius → , paddingLeft →  |

Crops: [default--dark--1.webp](action-pill/default--dark--1.webp), [default--dark--m390-1.webp](action-pill/default--dark--m390-1.webp), [default--dark--m390-m390-pill-button.webp](action-pill/default--dark--m390-m390-pill-button.webp), [default--dark--pill-button.webp](action-pill/default--dark--pill-button.webp), [default--dark--scroll-to-top.webp](action-pill/default--dark--scroll-to-top.webp), [default--light--1.webp](action-pill/default--light--1.webp), [default--light--m390-1.webp](action-pill/default--light--m390-1.webp), [default--light--m390-m390-pill-button.webp](action-pill/default--light--m390-m390-pill-button.webp), [default--light--pill-button.webp](action-pill/default--light--pill-button.webp), [default--light--scroll-to-top.webp](action-pill/default--light--scroll-to-top.webp), [hover--dark--scroll-to-top.webp](action-pill/hover--dark--scroll-to-top.webp), [hover--light--scroll-to-top.webp](action-pill/hover--light--scroll-to-top.webp)

