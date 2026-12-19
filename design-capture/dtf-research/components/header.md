# Header and header buttons

Measured on / at 1440 px and 390 px, light and dark. Contact sheet: [_sheets/header.png](_sheets/header.png). Cropped states: [header/](header/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/header*.json.

The desktop header is a 60 px sticky bar (z-index 10) across the full width, painted in the header colour (#D9F0FF light, #26282B dark), with its contents aligned to the same 1280 px frame as the page grid (80 px side offset at 1440). From left: the logo link (90×60, 10 px side padding), a promo "distribution" link with a 24 px emoji and 15/22 text, then on the right an icon-only search button (40×40, 24 px icon), a secondary "Написать" (write) button and a primary "Войти" (sign in) button. Both text buttons are size l: 42 px tall, fully rounded (radius 42), label 17/17 w500, 24 px leading icon on the write button. Secondary is white (#FFFFFF; #2C2C2D dark) with a soft shadow; primary is accent #0B5DD7 (#418AF4 dark) with white text.

At 390 px the header grows to 102 px: a 42 px promo strip (#E8F6FF light, #313335 dark, 16 px side padding) above a 60 px bar with the centred logo (102×60, 16 px padding). The header buttons move to the bottom tab bar.

Hover is instant (no transition): the search icon and the promo link drop to opacity .72, the secondary button lifts its shadow, the primary button darkens to accent-strong #2664BF (dark #598FDE). Pressed uses accent-strongest #2A6DD1 for primary and a flatter inset shadow for secondary. Note in the tab walk that each header text button is a link wrapping a button, so keyboard users hit two tab stops per control (see accessibility.md).

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | desktop and 390 px, both themes |
| hover | done | search, write, sign-in, promo link |
| focus-visible | done | Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style |
| pressed | done | all four targets |
| selected | blocked | the header has no selected or active state for logged-out visitors |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | blocked | buttons support `.button--loading` (spinner via ::after, 500 ms spin) but nothing in the header triggers it logged out; rule recorded in raw/css-states.json |

## Measurements (generated)


### Measurements: `header` (/ at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| bar | 1 | 1440×60 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | zIndex 10; position sticky; transition all |
| header | 1 | 1440×60 |  |  |  |  |  | #D9F0FF / #26282B | #000000 / #C9CCCF | 17px/26px 400 | #D9F0FF 0px -1px 0px 0px | transition all |
| layout | 1 | 1280×60 |  | 0px 80px | 0px |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| logo | 1 | 90×60 | 0px 10px |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | cursor pointer; transition all |
| distribution | 1 | 281.75×60 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | cursor pointer; transition all |
| distributionText | 1 | 247.75×22 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition all |
| searchButton | 1 | 40×40 |  |  |  |  |  | transparent / transparent | #000000 / #FFFFFF | 17px/19.55px 400 |  | cursor pointer; transition all |
| writeButton | 1 | 136.39×42 | 0px 16px 0px 0px |  |  |  | 42px | #FFFFFF / #2C2C2D | #000000 / #C9CCCF | 17px/17px 500 | #000000/0.04 0px 0px 2px 0px, #000000/0.1 0px 1px 2px 0px, #000000/0.0… | cursor pointer; transition all |
| loginButton | 1 | 80.27×42 | 0px 16px |  |  |  | 42px | #0B5DD7 / #418AF4 | #FFFFFF / #FFFFFF | 17px/17px 500 |  | cursor pointer; transition all |
| buttonIcon | 2 | 24×24 |  | 0px 8px 0px 12px |  |  |  | transparent / transparent | #000000 / #FFFFFF, #C9CCCF | 17px/19.55px 400, 17px/17px 500 |  | cursor pointer; transition all |
| buttons | 3 | 136.39×42, 40×40, 80.27×42 | 0px 16px 0px 0px, 0px 16px |  |  |  | 42px | transparent, #FFFFFF, #0B5DD7 / transparent, #2C2C2D, #418AF4 | #000000, #FFFFFF / #FFFFFF, #C9CCCF | 17px/19.55px 400, 17px/17px 500 | #000000/0.04 0px 0px 2px 0px, #000000/0.1 0px 1px 2px 0px, #000000/0.0… | cursor pointer; transition all |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| search-button | hover | button.quick-search-button: opacity 1 → 0.72 | opacity → 0.72 |
| search-button | focus-visible (Tab from previous focusable, :focus-visible=true) | button.quick-search-button: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px |
| search-button | pressed | button.quick-search-button: opacity 1 → 0.72 | opacity → 0.72 |
| write-button | hover | button.button: boxShadow #000000/0.04 0px 0px 2px 0px, #000000/0.1 0px 1px … → #000000/0.09 0px 2px 4px 0px, #000000/0.06 0px -1p… | boxShadow → #FFFFFF/0.05 0px 0px 0px 1px inset, #000000/0.22 0… |
| write-button | focus-visible (Tab from previous focusable, :focus-visible=true) | button.button: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px |
| write-button | pressed | button.button: boxShadow #000000/0.04 0px 0px 2px 0px, #000000/0.1 0px 1px … → #000000/0.05 0px 0px 2px 0px, #000000/0.06 0px -1p… | boxShadow → #FFFFFF/0.1 0px 0px 0px 1px inset, #000000/0.29 0p… |
| login-button | hover | button.button: backgroundColor #0B5DD7 → #2664BF | backgroundColor → #598FDE |
| login-button | focus-visible (Tab from previous focusable, :focus-visible=true) | button.button: outlineStyle none → auto, outlineColor #FFFFFF → #101010, outlineWidth 3px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px |
| login-button | pressed | button.button: backgroundColor #0B5DD7 → #2A6DD1 | backgroundColor → #3367B5 |
| distribution-link | hover | a.distribution__link: opacity 1 → 0.72 | opacity → 0.72 |
| distribution-link | focus-visible (Tab from previous focusable, :focus-visible=true) | a.distribution__link: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |
| distribution-link | pressed | a.distribution__link: opacity 1 → 0.72 | opacity → 0.72 |

### Measurements: `header@390` (/ at 390 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| bar | 1 | 390×102 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | zIndex 10; position fixed; transition all |
| distributionStrip | 1 | 390×42 | 0px 16px |  |  |  |  | #E8F6FF / #313335 | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| layout | 1 | 390×60 |  |  | 0px |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| logo | 1 | 102×60 | 0px 16px |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | cursor pointer; transition all |
| buttons | 0 | not visible (`.header button`) | | | | | | | | | | |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| m390-logo | focus-visible (Tab from previous focusable, :focus-visible=true) | a.header__logo: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |
| m390-logo | pressed | no computed change | no computed change |

Crops: [default--dark--1.webp](header/default--dark--1.webp), [default--dark--distribution-link.webp](header/default--dark--distribution-link.webp), [default--dark--login-button.webp](header/default--dark--login-button.webp), [default--dark--m390-1.webp](header/default--dark--m390-1.webp), [default--dark--m390-m390-logo.webp](header/default--dark--m390-m390-logo.webp), [default--dark--search-button.webp](header/default--dark--search-button.webp), [default--dark--write-button.webp](header/default--dark--write-button.webp), [default--light--1.webp](header/default--light--1.webp), [default--light--distribution-link.webp](header/default--light--distribution-link.webp), [default--light--login-button.webp](header/default--light--login-button.webp), [default--light--m390-1.webp](header/default--light--m390-1.webp), [default--light--m390-m390-logo.webp](header/default--light--m390-m390-logo.webp), [default--light--search-button.webp](header/default--light--search-button.webp), [default--light--write-button.webp](header/default--light--write-button.webp), [focus-visible--dark--distribution-link.webp](header/focus-visible--dark--distribution-link.webp), [focus-visible--dark--login-button.webp](header/focus-visible--dark--login-button.webp), [focus-visible--dark--m390-m390-logo.webp](header/focus-visible--dark--m390-m390-logo.webp), [focus-visible--dark--search-button.webp](header/focus-visible--dark--search-button.webp), [focus-visible--dark--write-button.webp](header/focus-visible--dark--write-button.webp), [focus-visible--light--distribution-link.webp](header/focus-visible--light--distribution-link.webp), [focus-visible--light--login-button.webp](header/focus-visible--light--login-button.webp), [focus-visible--light--m390-m390-logo.webp](header/focus-visible--light--m390-m390-logo.webp), [focus-visible--light--search-button.webp](header/focus-visible--light--search-button.webp), [focus-visible--light--write-button.webp](header/focus-visible--light--write-button.webp), [hover--dark--distribution-link.webp](header/hover--dark--distribution-link.webp), [hover--dark--login-button.webp](header/hover--dark--login-button.webp), [hover--dark--search-button.webp](header/hover--dark--search-button.webp), [hover--dark--write-button.webp](header/hover--dark--write-button.webp), [hover--light--distribution-link.webp](header/hover--light--distribution-link.webp), [hover--light--login-button.webp](header/hover--light--login-button.webp), [hover--light--search-button.webp](header/hover--light--search-button.webp), [hover--light--write-button.webp](header/hover--light--write-button.webp), [pressed--dark--distribution-link.webp](header/pressed--dark--distribution-link.webp), [pressed--dark--login-button.webp](header/pressed--dark--login-button.webp), [pressed--dark--m390-m390-logo.webp](header/pressed--dark--m390-m390-logo.webp), [pressed--dark--search-button.webp](header/pressed--dark--search-button.webp), [pressed--dark--write-button.webp](header/pressed--dark--write-button.webp), [pressed--light--distribution-link.webp](header/pressed--light--distribution-link.webp), [pressed--light--login-button.webp](header/pressed--light--login-button.webp), [pressed--light--m390-m390-logo.webp](header/pressed--light--m390-m390-logo.webp), [pressed--light--search-button.webp](header/pressed--light--search-button.webp), [pressed--light--write-button.webp](header/pressed--light--write-button.webp)

