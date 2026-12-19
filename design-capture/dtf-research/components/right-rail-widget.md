# Right-rail widget

Measured on / at 1440 px. Contact sheet: [_sheets/right-rail-widget.png](_sheets/right-rail-widget.png). Cropped states: [right-rail-widget/](right-rail-widget/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/right-rail-widget*.json.

The right column is 320 px wide; widgets are white islands 300 px wide with 16 px padding and 28.656 px radius, separated by 16 px. The "popular comments" widget: a title row 15/22 w500, then comments each with a 36 px avatar, author 13/18 w500, the post title 13/18 w500 as a link, comment text 15/22 (3-line clamp, 35 px right padding), and a reaction preview pill (radius 100, 13/18 secondary). Ad slots render as skeleton bars (#E5E5E5, radius 12) because ad hosts were blocked.

Hover changes only the post link (opacity .72); the widget title and comment text show no hover or focus change and are not separate tab stops.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done |  |
| hover | done | post link .72 opacity; other parts none |
| focus-visible | done | probed title and comment text are not tab stops (no change on Tab); links inside use the UA ring |
| pressed | done | no visible change |
| selected | blocked | no selected state |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | done | ad slots stay as skeleton bars (ads blocked in this capture) |

## Measurements (generated)


### Measurements: `right-rail-widget` (/ at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| rail | 1 | 320×9539.27 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| section | 1 | 300×533 | 16px 0px 0px 0px |  | 8px |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | position sticky; transition all |
| widget | 1 | 300×369 | 16px |  |  |  | 28.656px | #FFFFFF / #232324 | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| title | 1 | 268×22 |  |  | 4px |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 500 |  | transition all |
| comment | 2 | 268×155 | 14px 0px 0px 0px |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | transition all |
| commentAuthor | 2 | 49.58×18, 71.94×18 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 13px/18px 500 |  | cursor pointer; transition all |
| commentPost | 2 | 179.91×18, 222×18 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 13px/18px 500 |  | cursor pointer; transition all |
| commentText | 2 | 268×66 | 0px 35px 0px 0px | 8px 0px 4px 0px |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition all |
| reactionsPreview | 2 | 110.84×26, 130.84×26 |  | 5px 0px, 5px 0px 0px 0px | 2px |  | 100px | transparent / transparent | #595959 / #969C9D | 13px/18px 400 |  | position relative; cursor pointer; transition all |
| adSkeleton | 3 | 200×10, 56×56 |  | 2px 0px 0px 0px, 0px 0px 10px 0px |  |  | 12px, 100px | #E5E5E5 / #353436 | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| widget-title | hover | no computed change | no computed change |
| widget-title | focus-visible (Shift + focus(), :focus-visible=false) | no computed change | no computed change |
| widget-title | pressed | no computed change | no computed change |
| comment | hover | no computed change | no computed change |
| comment-text | hover | no computed change | no computed change |
| comment-text | focus-visible (Shift + focus(), :focus-visible=false) | no computed change | no computed change |
| comment-text | pressed | no computed change | no computed change |
| comment-post | hover | a.comment-header__post-title: opacity 1 → 0.72 | opacity → 0.72 |

Crops: [default--dark--1.webp](right-rail-widget/default--dark--1.webp), [default--dark--comment-post.webp](right-rail-widget/default--dark--comment-post.webp), [default--dark--comment-text.webp](right-rail-widget/default--dark--comment-text.webp), [default--dark--comment.webp](right-rail-widget/default--dark--comment.webp), [default--dark--widget-title.webp](right-rail-widget/default--dark--widget-title.webp), [default--light--1.webp](right-rail-widget/default--light--1.webp), [default--light--comment-post.webp](right-rail-widget/default--light--comment-post.webp), [default--light--comment-text.webp](right-rail-widget/default--light--comment-text.webp), [default--light--comment.webp](right-rail-widget/default--light--comment.webp), [default--light--widget-title.webp](right-rail-widget/default--light--widget-title.webp), [focus-visible--dark--comment-text.webp](right-rail-widget/focus-visible--dark--comment-text.webp), [focus-visible--dark--widget-title.webp](right-rail-widget/focus-visible--dark--widget-title.webp), [focus-visible--light--comment-text.webp](right-rail-widget/focus-visible--light--comment-text.webp), [focus-visible--light--widget-title.webp](right-rail-widget/focus-visible--light--widget-title.webp), [hover--dark--comment-post.webp](right-rail-widget/hover--dark--comment-post.webp), [hover--dark--comment-text.webp](right-rail-widget/hover--dark--comment-text.webp), [hover--dark--comment.webp](right-rail-widget/hover--dark--comment.webp), [hover--dark--widget-title.webp](right-rail-widget/hover--dark--widget-title.webp), [hover--light--comment-post.webp](right-rail-widget/hover--light--comment-post.webp), [hover--light--comment-text.webp](right-rail-widget/hover--light--comment-text.webp), [hover--light--comment.webp](right-rail-widget/hover--light--comment.webp), [hover--light--widget-title.webp](right-rail-widget/hover--light--widget-title.webp), [pressed--dark--comment-text.webp](right-rail-widget/pressed--dark--comment-text.webp), [pressed--dark--widget-title.webp](right-rail-widget/pressed--dark--widget-title.webp), [pressed--light--comment-text.webp](right-rail-widget/pressed--light--comment-text.webp), [pressed--light--widget-title.webp](right-rail-widget/pressed--light--widget-title.webp)

