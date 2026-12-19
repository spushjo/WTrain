# Modals (sign-in)

Measured on / at 1440 px, opened with "Войти" and closed again; nothing submitted. Contact sheet: [_sheets/modal.png](_sheets/modal.png). Cropped states: [modal/](modal/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/modal*.json.

The sign-in modal: overlay rgba(0,0,0,.5) with `backdrop-filter: blur(15px)`; window 520 px wide, white, radius 28.656 px, centred. A 32×32 round close button top-right on a translucent fill (rgba(116,116,128,.08) with blur 20 px). The window is 562 px tall here, with a 72 px header row (padding 0 20) and content padding 4 20 20. Content: a 64 px logo, a 30 px tall title, an email field 300×50 (radius 24, #F5F5F5 fill with a 1 px 3% black border; focused: white fill, 1 px accent border and a 3 px #E6EFFD ring, 100 ms linear), a primary xl button 300×48 radius 48 (disabled at opacity .5 until the field is valid), and social sign-in buttons 300×48 in the minimal grey (#F2F2F2). Opening: underlay 200 ms fade, window 150 ms scale .9 → 1; below 640 px the window slides up from the bottom. Escape did not close it.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | open state, both themes |
| hover | done | field, social buttons, close |
| focus-visible | done | field focus ring is custom (accent border + 3 px ring); buttons use the UA ring |
| pressed | done |  |
| selected | blocked | no selected state |
| disabled | done | primary button disabled (opacity .5) while the field is empty |
| loading | blocked | loading appears only after submitting, which the brief forbids |

## Measurements (generated)


### Measurements: `modal` (/ at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| close | 1 | 32×32 |  |  |  |  |  | #747480/0.08 / #FFFFFF/0.15 | #000000 / #A6A6A6 | None/None None |  | backdropFilter blur(20px) |
| logo | 1 | 64×64 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | None/None None |  |  |
| title | 1 | 128.1×30 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | None/None None |  |  |
| field | 1 | 300×50 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | None/None None |  |  |
| input | 1 | 262×48 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | None/None None |  |  |
| primary | 1 | 300×48 |  |  |  |  |  | #0B5DD7 / #418AF4 | #FFFFFF / #FFFFFF | None/None None |  | opacity 0.5 |
| socials | 2 | 300×48 |  |  |  |  |  | #F2F2F2 / #333333 | #000000 / #C9CCCF | None/None None |  |  |

Other recorded states (raw values in the JSON): `open`, `primaryDisabled`, `inputFocused`, `inputBlurred`, `inputHover`, `socialHover`, `closeHover`, `escapeCloses`

Crops: [close-hover--dark--1.webp](modal/close-hover--dark--1.webp), [close-hover--light--1.webp](modal/close-hover--light--1.webp), [disabled--dark--1.webp](modal/disabled--dark--1.webp), [disabled--light--1.webp](modal/disabled--light--1.webp), [input-default--dark--1.webp](modal/input-default--dark--1.webp), [input-default--light--1.webp](modal/input-default--light--1.webp), [input-focus--dark--1.webp](modal/input-focus--dark--1.webp), [input-focus--light--1.webp](modal/input-focus--light--1.webp), [input-hover--dark--1.webp](modal/input-hover--dark--1.webp), [input-hover--light--1.webp](modal/input-hover--light--1.webp), [open--dark--viewport.webp](modal/open--dark--viewport.webp), [open--light--viewport.webp](modal/open--light--viewport.webp), [open-window--dark--1.webp](modal/open-window--dark--1.webp), [open-window--light--1.webp](modal/open-window--light--1.webp), [social-hover--dark--1.webp](modal/social-hover--dark--1.webp), [social-hover--light--1.webp](modal/social-hover--light--1.webp)

