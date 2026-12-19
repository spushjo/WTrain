# Avatars and badges

Measured on / and /ravensd at 1440 px. Contact sheet: [_sheets/avatar-badge.png](_sheets/avatar-badge.png). Cropped states: [avatar-badge/](avatar-badge/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/avatar-badge*.json.

Avatars are round (radius 50%) at five sizes seen in context: 90 px on the profile header (3 px white ring, overlapping the cover by 32 px), 40 px on post cards, 36 px in comments and widgets, 28 px for topics in the nav, 18 px for "showcase" mini avatars. Badges: a 22 px round sticker with a 1 px white ring overlapping the avatar's corner, and the 22 px editorial tick in brand blue after titles. Hover on an avatar raises brightness to 1.1, instant.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | all sizes |
| hover | done | brightness 1.1; showcase popover |
| focus-visible | done | Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style |
| pressed | done |  |
| selected | blocked | avatars have no selected state |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | done | image placeholder #E5E5E5 circle with skeleton pulse |

## Measurements (generated)


### Measurements: `avatar-badge` (/ at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| avatar40 | 3 | 40×40 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition all |
| avatarMedia | 3 | 40×40 |  |  |  |  | 50% | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition all |
| sticker | 3 | 22×22 |  |  |  | 1px solid #FFFFFF | 50% | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | position absolute; cursor pointer; transition all |
| stickerMedia | 3 | 20×20 |  |  |  |  | 50% | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition all |
| showcase | 3 | 18×18 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | position relative; transition all |
| showcaseImg | 3 | 18×18 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition all |
| editorial | 3 | 22×22 |  | -4px 0px 0px 0px |  |  |  | transparent / transparent | #1793E6 / #197ABA | 20px/26px 500 |  | position relative; cursor pointer; transition all |
| widgetAvatar | 2 | 36×36 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition all |
| navTopicAvatar | 2 | 28×28 |  | 0px 10px 0px 0px |  |  | 50% | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | cursor pointer; transition all |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| avatar | hover | a.author__avatar: filter none → brightness(1.1) | filter → brightness(1.1) |
| avatar | focus-visible (Tab from previous focusable, :focus-visible=true) | a.author__avatar: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |
| avatar | pressed | a.author__avatar: filter none → brightness(1.1) | filter → brightness(1.1) |
| showcase | hover | img: opacity 1 → 0.72 | opacity → 0.72 |

### Measurements: `avatar-badge@profile` (/ravensd at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| profileAvatar | 3 | 40×40, 90×90 |  | -32px 0px 0px 0px |  |  | 50% | #E5E5E5, transparent / #353436, transparent | #000000 / #C9CCCF | 15px/22px 400 | #FFFFFF 0px 0px 0px 3px | zIndex 3; position relative; transition all |
| badges | 2 | 209.14×40, 22×22 |  | 0px 12px 0px 0px | 0px 12px | 1px solid #FFFFFF | 50% | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | transition all |
| counters | 3 | 38.44×28, 46.88×28, 55.3×28 |  | 0px 0px 0px -4px |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | cursor pointer; transition all |
| buttons | 3 | 120.67×34, 32×932, 34×34 | 8px 0px, 0px 14px |  |  |  | 34px | transparent, #0B5DD7, #F2F2F2 / transparent, #418AF4, #333333 | #808080, #FFFFFF, #000000 / #969C9D, #FFFFFF, #C9CCCF | 17px/19.55px 400, 15px/15px 500 |  | position fixed; cursor pointer; transition all |

Crops: [default--dark--1.webp](avatar-badge/default--dark--1.webp), [default--dark--2.webp](avatar-badge/default--dark--2.webp), [default--dark--3.webp](avatar-badge/default--dark--3.webp), [default--dark--avatar.webp](avatar-badge/default--dark--avatar.webp), [default--dark--profile-1.webp](avatar-badge/default--dark--profile-1.webp), [default--dark--showcase.webp](avatar-badge/default--dark--showcase.webp), [default--light--1.webp](avatar-badge/default--light--1.webp), [default--light--2.webp](avatar-badge/default--light--2.webp), [default--light--3.webp](avatar-badge/default--light--3.webp), [default--light--avatar.webp](avatar-badge/default--light--avatar.webp), [default--light--profile-1.webp](avatar-badge/default--light--profile-1.webp), [default--light--showcase.webp](avatar-badge/default--light--showcase.webp), [focus-visible--dark--avatar.webp](avatar-badge/focus-visible--dark--avatar.webp), [focus-visible--light--avatar.webp](avatar-badge/focus-visible--light--avatar.webp), [hover--dark--avatar.webp](avatar-badge/hover--dark--avatar.webp), [hover--dark--showcase.webp](avatar-badge/hover--dark--showcase.webp), [hover--light--avatar.webp](avatar-badge/hover--light--avatar.webp), [hover--light--showcase.webp](avatar-badge/hover--light--showcase.webp), [pressed--dark--avatar.webp](avatar-badge/pressed--dark--avatar.webp), [pressed--light--avatar.webp](avatar-badge/pressed--light--avatar.webp)

