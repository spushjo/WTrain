# Cookie banner

Measured on / at 1440 and 390 px. Contact sheet: [_sheets/cookie-banner.png](_sheets/cookie-banner.png). Cropped states: [cookie-banner/](cookie-banner/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/cookie-banner*.json.

A small floating card bottom-left (bottom centre and 358 px wide at 390): 246×50, radius 25, white surface with `0 0 25px rgba(0,0,0,.1)`, padding 8 8 8 16, text 13/18 with an accent "куки" link, and an "OK" minimal button (34 px tall, radius 34, #F2F2F2, 15/15 w500). Clicking OK only stores consent locally; we closed it in every capture.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | 1440 and 390 |
| hover | done | button and link |
| focus-visible | done | Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style |
| pressed | done |  |
| selected | blocked | not applicable |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | blocked | this component has no loading state of its own |

## Measurements (generated)


### Measurements: `cookie-banner` (/ at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| banner | 1 | 246×50 | 8px 8px 8px 16px |  | 8px |  | 25px | #FFFFFF / #232324 | #000000 / #C9CCCF | 17px/26px 400 | #000000/0.1 0px 0px 25px 0px | zIndex 2; position fixed; transition all |
| text | 1 | 131.95×18 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 13px/18px 400 |  | transition all |
| link | 1 | 27.72×15 |  |  |  |  |  | transparent / transparent | #0B5DD7 / #418AF4 | 13px/18px 400 |  | cursor pointer; transition all |
| button | 1 | 47.81×34 | 0px 14px | 0px 0px 0px 34.2344px |  |  | 34px | #F2F2F2 / #333333 | #000000 / #C9CCCF | 15px/15px 500 |  | cursor pointer; transition all |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| ok-button | hover | button.button: backgroundColor #F2F2F2 → #E5E5E5 | backgroundColor → #2C2C2D |
| ok-button | focus-visible (Tab from previous focusable, :focus-visible=true) | button.button: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px |
| ok-button | pressed | button.button: backgroundColor #F2F2F2 → #DBDBDB | backgroundColor → #2C2C2D |
| link | hover | a: color #0B5DD7 → #2664BF | color → #598FDE |
| link | focus-visible (Tab from previous focusable, :focus-visible=true) | a: outlineStyle none → auto, outlineColor #0B5DD7 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |

### Measurements: `cookie-banner@390` (/ at 390 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| banner | 1 | 358×50 | 8px 8px 8px 16px |  | 8px |  | 25px | #FFFFFF / #232324 | #000000 / #C9CCCF | 17px/26px 400 | #000000/0.1 0px 0px 25px 0px | zIndex 2; position fixed; transition all |
| button | 1 | 47.81×34 | 0px 14px | 0px 0px 0px 146.234px |  |  | 34px | #F2F2F2 / #333333 | #000000 / #C9CCCF | 15px/15px 500 |  | cursor pointer; transition all |

Crops: [default--dark--1.webp](cookie-banner/default--dark--1.webp), [default--dark--link.webp](cookie-banner/default--dark--link.webp), [default--dark--m390-1.webp](cookie-banner/default--dark--m390-1.webp), [default--dark--ok-button.webp](cookie-banner/default--dark--ok-button.webp), [default--light--1.webp](cookie-banner/default--light--1.webp), [default--light--link.webp](cookie-banner/default--light--link.webp), [default--light--m390-1.webp](cookie-banner/default--light--m390-1.webp), [default--light--ok-button.webp](cookie-banner/default--light--ok-button.webp), [focus-visible--dark--link.webp](cookie-banner/focus-visible--dark--link.webp), [focus-visible--dark--ok-button.webp](cookie-banner/focus-visible--dark--ok-button.webp), [focus-visible--light--link.webp](cookie-banner/focus-visible--light--link.webp), [focus-visible--light--ok-button.webp](cookie-banner/focus-visible--light--ok-button.webp), [hover--dark--link.webp](cookie-banner/hover--dark--link.webp), [hover--dark--ok-button.webp](cookie-banner/hover--dark--ok-button.webp), [hover--light--link.webp](cookie-banner/hover--light--link.webp), [hover--light--ok-button.webp](cookie-banner/hover--light--ok-button.webp), [pressed--dark--ok-button.webp](cookie-banner/pressed--dark--ok-button.webp), [pressed--light--ok-button.webp](cookie-banner/pressed--light--ok-button.webp)

