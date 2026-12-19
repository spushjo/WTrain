# Feed tabs and date selector

Measured on / (date selector), /games (sort), /ravensd (profile tabs), 1440 and 390 px. Contact sheet: [_sheets/feed-tabs.png](_sheets/feed-tabs.png). Cropped states: [feed-tabs/](feed-tabs/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/feed-tabs*.json.

On desktop the home feed has no tab strip; the feed sort lives in a small text dropdown at the top of the feed column ("За неделю" style date selector): 15/22 text with a 16 px chevron 4 px to its right, in a 600×30 row with 20 px side margins. Clicking opens a popover list (see dropdown.md).

Tab strips appear on topic and profile pages and on mobile: a 56 px navbar (white surface, top corners 28.656 px on desktop, 1 px #E5E5E5 inset bottom line) holding tabs 15/22 w400. Inactive tabs are secondary #595959, the active tab is primary #000 and carries a 3 px accent (#0B5DD7) underline at the bottom of the bar (pixel-measured at 2x). The colour change is the only tab transition in the stylesheet (color .15s). A 32 px round icon button (sort/filter) sits at the right end.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | date selector, topic sort, profile tabs |
| hover | done | date selector and sort; profile tabs show no hover change |
| focus-visible | done | Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style |
| pressed | done | date selector, sort |
| selected | done | active tab: primary colour + 3 px accent underline |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | blocked | switching tabs replaces the feed with skeleton cards; covered in skeleton-loader.md |

## Measurements (generated)


### Measurements: `feed-tabs` (/ at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| sorting | 1 | 600×30 |  | 0px 20px 4px 20px |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| dateLabel | 1 | 98.69×30 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition all |
| chevron | 1 | 16×16 |  | 0px 0px 0px 4px |  |  |  | transparent / transparent | #595959 / #969C9D | 15px/22px 400 |  | position relative; cursor pointer; transition all |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| date-selector | hover | button.dropdown__label: opacity 1 → 0.72 | opacity → 0.72 |
| date-selector | focus-visible (Tab from previous focusable, :focus-visible=true) | button.dropdown__label: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px |
| date-selector | pressed | button.dropdown__label: opacity 1 → 0.72 | opacity → 0.72 |

### Measurements: `feed-tabs@profile` (/ravensd at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| tab | 2 | 45.97×56, 97.86×56 |  |  |  |  |  | transparent / transparent | #000000, #595959 / #C9CCCF, #969C9D | 15px/22px 400 |  | cursor pointer; transition color 0.15s |
| activeTab | 1 | 45.97×56 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition color 0.15s |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| profile-tab | hover | no computed change | no computed change |
| profile-tab | focus-visible (Tab from previous focusable, :focus-visible=true) | a.tabs__tab: outlineStyle none → auto, outlineColor #595959 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |
| profile-tab | pressed | no computed change | no computed change |

Other recorded states (raw values in the JSON): `selected`

### Measurements: `feed-tabs@topic` (/games at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| navbar | 1 | 640×56 | 0px 20px |  |  |  | 28.656px 28.656px 0px 0px | #FFFFFF / #232324 | #000000 / #C9CCCF | 17px/26px 400 | #E5E5E5 0px -1px 0px 0px inset | transition all |
| tab | 1 | 45.97×56 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition color 0.15s |
| activeTab | 1 | 45.97×56 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition color 0.15s |
| iconButton | 1 | 32×32 | 4px |  |  |  | 100% | transparent / transparent | #595959 / #969C9D | 17px/19.55px 400 |  | position relative; cursor pointer; transition all |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| topic-sort | hover | button.icon-button: backgroundColor transparent → #F2F2F2 | backgroundColor → #333333 |
| topic-sort | focus-visible (Tab from previous focusable, :focus-visible=true) | button.icon-button: outlineStyle none → auto, outlineColor #595959 → #101010, outlineWidth 3px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px |
| topic-sort | pressed | button.icon-button: backgroundColor transparent → #F2F2F2 | backgroundColor → #333333 |

Other recorded states (raw values in the JSON): `selected`

Targets not found in this capture: topic-tab

Crops: [default--dark--1.webp](feed-tabs/default--dark--1.webp), [default--dark--date-selector.webp](feed-tabs/default--dark--date-selector.webp), [default--dark--profile-1.webp](feed-tabs/default--dark--profile-1.webp), [default--dark--profile-profile-tab.webp](feed-tabs/default--dark--profile-profile-tab.webp), [default--dark--topic-1.webp](feed-tabs/default--dark--topic-1.webp), [default--dark--topic-2.webp](feed-tabs/default--dark--topic-2.webp), [default--dark--topic-topic-sort.webp](feed-tabs/default--dark--topic-topic-sort.webp), [default--light--1.webp](feed-tabs/default--light--1.webp), [default--light--date-selector.webp](feed-tabs/default--light--date-selector.webp), [default--light--profile-1.webp](feed-tabs/default--light--profile-1.webp), [default--light--profile-profile-tab.webp](feed-tabs/default--light--profile-profile-tab.webp), [default--light--topic-1.webp](feed-tabs/default--light--topic-1.webp), [default--light--topic-2.webp](feed-tabs/default--light--topic-2.webp), [default--light--topic-topic-sort.webp](feed-tabs/default--light--topic-topic-sort.webp), [focus-visible--dark--date-selector.webp](feed-tabs/focus-visible--dark--date-selector.webp), [focus-visible--dark--profile-profile-tab.webp](feed-tabs/focus-visible--dark--profile-profile-tab.webp), [focus-visible--dark--topic-topic-sort.webp](feed-tabs/focus-visible--dark--topic-topic-sort.webp), [focus-visible--light--date-selector.webp](feed-tabs/focus-visible--light--date-selector.webp), [focus-visible--light--profile-profile-tab.webp](feed-tabs/focus-visible--light--profile-profile-tab.webp), [focus-visible--light--topic-topic-sort.webp](feed-tabs/focus-visible--light--topic-topic-sort.webp), [hover--dark--date-selector.webp](feed-tabs/hover--dark--date-selector.webp), [hover--dark--profile-profile-tab.webp](feed-tabs/hover--dark--profile-profile-tab.webp), [hover--dark--topic-topic-sort.webp](feed-tabs/hover--dark--topic-topic-sort.webp), [hover--light--date-selector.webp](feed-tabs/hover--light--date-selector.webp), [hover--light--profile-profile-tab.webp](feed-tabs/hover--light--profile-profile-tab.webp), [hover--light--topic-topic-sort.webp](feed-tabs/hover--light--topic-topic-sort.webp), [pressed--dark--date-selector.webp](feed-tabs/pressed--dark--date-selector.webp), [pressed--dark--profile-profile-tab.webp](feed-tabs/pressed--dark--profile-profile-tab.webp), [pressed--dark--topic-topic-sort.webp](feed-tabs/pressed--dark--topic-topic-sort.webp), [pressed--light--date-selector.webp](feed-tabs/pressed--light--date-selector.webp), [pressed--light--profile-profile-tab.webp](feed-tabs/pressed--light--profile-profile-tab.webp), [pressed--light--topic-topic-sort.webp](feed-tabs/pressed--light--topic-topic-sort.webp), [selected--dark--profile-1.webp](feed-tabs/selected--dark--profile-1.webp), [selected--dark--topic-1.webp](feed-tabs/selected--dark--topic-1.webp), [selected--light--profile-1.webp](feed-tabs/selected--light--profile-1.webp), [selected--light--topic-1.webp](feed-tabs/selected--light--topic-1.webp)

