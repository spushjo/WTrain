# Settings radio list

Measured on /settings/appearance at 1440 px. Contact sheet: [_sheets/settings-radio.png](_sheets/settings-radio.png). Cropped states: [settings-radio/](settings-radio/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/settings-radio*.json.

Radios in a white island (bottom corners 28.656 px): section label 17/26 w500 with 8 px below; each option a 32 px row, control 18×18 round with a 1 px 3% black border on #F2F2F2, caption 16/24 with 26 px left padding. Checked: accent fill #0B5DD7 with a white dot. Hover: white fill, #B3D1FF border and a 3 px #E6EFFD ring; transitions 100 ms linear on background, border and shadow. Changing the colour scheme here works logged out and switches the page theme instantly.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done |  |
| hover | done | control ring |
| focus-visible | done | focus lands on the hidden input; the visible control shows no custom ring |
| pressed | done |  |
| selected | done | checked radio |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | blocked | this component has no loading state of its own |

## Measurements (generated)


### Measurements: `settings-radio` (/settings/appearance at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| navbarTitle | 1 | 103.42×26 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 500 |  | transition all |
| wrapper | 1 | 640×563.09 |  |  |  |  | 0px 0px 28.656px 28.656px | #FFFFFF / #232324 | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| section | 2 | 600×154, 600×345.09 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| label | 2 | 129.91×26, 160.5×26 |  | 0px 0px 8px 0px |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 500 |  | transition all |
| radio | 3 | 108.16×32 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | position relative; cursor pointer; transition all |
| control | 3 | 18×18 |  |  |  | 1px solid #000000/0.03, 1px solid #0B5DD7 | 100% | #F2F2F2, #0B5DD7 / #1C1C1C, #418AF4 | #000000 / #C9CCCF | 17px/26px 400 |  | position absolute; cursor pointer; transition background-color 0.1s linear, border-color 0.1s linear, box-shadow 0.1s linear |
| caption | 3 | 108.16×32, 81.84×32, 87.77×32 | 4px 0px 4px 26px |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 16px/24px 400 |  | cursor pointer; transition all |
| checked | 1 | 18×18 |  |  |  | 1px solid #0B5DD7 | 100% | #0B5DD7 / #418AF4 | #000000 / #C9CCCF | 17px/26px 400 |  | position absolute; cursor pointer; transition background-color linear, border-color linear, box-shadow 0.1s linear |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| radio-unchecked | hover | div.radio__control: backgroundColor #F2F2F2 → #FFFFFF, borderTopColor #000000/0.03 → #B3D1FF, borderBottomColor #000000/0.03 → #B3D1FF, boxShadow none → #E6EFFD 0px 0px 0px 3px | borderTopColor → #334E64, borderBottomColor → #334E64, boxShadow → #FFFFFF/0.06 0px 0px 0px 3px |
| radio-unchecked | pressed | div.radio__control: backgroundColor #F2F2F2 → #FFFFFF, borderTopColor #000000/0.03 → #B3D1FF, borderBottomColor #000000/0.03 → #B3D1FF, boxShadow none → #E6EFFD 0px 0px 0px 3px | borderTopColor → #334E64, borderBottomColor → #334E64, boxShadow → #FFFFFF/0.06 0px 0px 0px 3px |
| radio-input | focus-visible (Tab from previous focusable, :focus-visible=true) | input.radio__input: outlineOffset 0px → 2px | outlineOffset → 2px |

Other recorded states (raw values in the JSON): `selected`

Crops: [default--dark--1.webp](settings-radio/default--dark--1.webp), [default--dark--radio-input.webp](settings-radio/default--dark--radio-input.webp), [default--dark--radio-unchecked.webp](settings-radio/default--dark--radio-unchecked.webp), [default--light--1.webp](settings-radio/default--light--1.webp), [default--light--radio-input.webp](settings-radio/default--light--radio-input.webp), [default--light--radio-unchecked.webp](settings-radio/default--light--radio-unchecked.webp), [focus-visible--dark--radio-input.webp](settings-radio/focus-visible--dark--radio-input.webp), [focus-visible--light--radio-input.webp](settings-radio/focus-visible--light--radio-input.webp), [hover--dark--radio-unchecked.webp](settings-radio/hover--dark--radio-unchecked.webp), [hover--light--radio-unchecked.webp](settings-radio/hover--light--radio-unchecked.webp), [pressed--dark--radio-unchecked.webp](settings-radio/pressed--dark--radio-unchecked.webp), [pressed--light--radio-unchecked.webp](settings-radio/pressed--light--radio-unchecked.webp), [selected--dark--1.webp](settings-radio/selected--dark--1.webp), [selected--light--1.webp](settings-radio/selected--light--1.webp)

