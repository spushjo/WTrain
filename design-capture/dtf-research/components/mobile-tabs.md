# Mobile feed tabs

Measured on / at 390 px and /games at 360 px. Contact sheet: [_sheets/mobile-tabs.png](_sheets/mobile-tabs.png). Cropped states: [mobile-tabs/](mobile-tabs/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/mobile-tabs*.json.

A 56 px white navbar with 16 px side padding and a 1 px #E5E5E5 bottom line holds "Популярное" / "Свежее" tabs (15/22, secondary when inactive, primary plus a 3 px accent underline when active) and a 32 px round sort icon button at the right. At 360 px topic tabs scroll horizontally.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | 390 and 360 |
| hover | blocked | touch device: hover gated by (hover:hover) |
| focus-visible | done | Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style |
| pressed | done | no visible change |
| selected | done | active tab |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | blocked | switching tabs shows skeleton cards, see skeleton-loader.md |

## Measurements (generated)


### Measurements: `mobile-tabs` (/ at 390 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| navbar | 1 | 390×56 | 0px 16px |  |  |  |  | #FFFFFF / #232324 | #000000 / #C9CCCF | 17px/26px 400 | #E5E5E5 0px -1px 0px 0px inset | transition all |
| tabs | 1 | 154.77×56 |  |  | 16px |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | position relative; transition all |
| tab | 2 | 53.56×56, 85.2×56 |  |  |  |  |  | transparent / transparent | #000000, #595959 / #C9CCCF, #969C9D | 15px/22px 400 |  | cursor pointer; transition color 0.15s |
| active | 1 | 85.2×56 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition color 0.15s |
| iconButton | 1 | 32×32 | 4px |  |  |  | 100% | transparent / transparent | #595959 / #969C9D | 17px/19.55px 400 |  | position relative; cursor pointer; transition all |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| tab | focus-visible (Tab from previous focusable, :focus-visible=true) | a.tabs__tab: outlineStyle none → auto, outlineColor #595959 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |
| tab | pressed | no computed change | no computed change |
| sort | focus-visible (Tab from previous focusable, :focus-visible=true) | button.icon-button: outlineStyle none → auto, outlineColor #595959 → #101010, outlineWidth 3px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px |
| sort | pressed | no computed change | no computed change |

Other recorded states (raw values in the JSON): `selected`

### Measurements: `mobile-tabs@360` (/games at 360 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| navbar | 1 | 360×56 | 0px 16px |  |  |  |  | #FFFFFF / #232324 | #000000 / #C9CCCF | 17px/26px 400 | #E5E5E5 0px -1px 0px 0px inset | transition all |
| tab | 1 | 45.97×56 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition color 0.15s |
| active | 1 | 45.97×56 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition color 0.15s |

Crops: [default--dark--1.webp](mobile-tabs/default--dark--1.webp), [default--dark--m360-1.webp](mobile-tabs/default--dark--m360-1.webp), [default--dark--sort.webp](mobile-tabs/default--dark--sort.webp), [default--dark--tab.webp](mobile-tabs/default--dark--tab.webp), [default--light--1.webp](mobile-tabs/default--light--1.webp), [default--light--m360-1.webp](mobile-tabs/default--light--m360-1.webp), [default--light--sort.webp](mobile-tabs/default--light--sort.webp), [default--light--tab.webp](mobile-tabs/default--light--tab.webp), [focus-visible--dark--sort.webp](mobile-tabs/focus-visible--dark--sort.webp), [focus-visible--dark--tab.webp](mobile-tabs/focus-visible--dark--tab.webp), [focus-visible--light--sort.webp](mobile-tabs/focus-visible--light--sort.webp), [focus-visible--light--tab.webp](mobile-tabs/focus-visible--light--tab.webp), [pressed--dark--sort.webp](mobile-tabs/pressed--dark--sort.webp), [pressed--dark--tab.webp](mobile-tabs/pressed--dark--tab.webp), [pressed--light--sort.webp](mobile-tabs/pressed--light--sort.webp), [pressed--light--tab.webp](mobile-tabs/pressed--light--tab.webp), [selected--dark--1.webp](mobile-tabs/selected--dark--1.webp), [selected--light--1.webp](mobile-tabs/selected--light--1.webp)

