# Comments

Measured on /games/5475500-igry-s-zimney-atmosferoy with all threads expanded, 1440 px. Contact sheet: [_sheets/comments.png](_sheets/comments.png). Cropped states: [comments/](comments/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/comments*.json.

Comments live in the article column (640 px). A 30 px header row holds the count and a sort dropdown (15/22). The reply box collapsed is a 640×57 field with a 1 px border at 3% black and the placeholder 17/26; focused it gains the class `comments-form--focused`, grows to show the toolbar (image, gif, mention, donation icon buttons, 20 px icons) and a primary send button. Focusing it does not force sign-in.

Each comment: 36 px avatar, author 15/22 w500 with the time 13/18 secondary, text 17/26 (8 px above, 4 px below, 35 px right padding), optional media radius 10, a reaction row like posts (10 px above and below, 8 px gaps), and a footer with "Ответить" (reply, 15/22 secondary, 16 px apart from the next action) and a dots menu. Nesting draws branch lines in a 26 px gutter per level; collapsed branches show "N ответов" expanders in accent 15/22. In dark the reply box gets a raised fill (#2C2C2D); in light it is transparent with only the 3% border. Hover on actions is instant (.72 opacity).

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | thread, nesting, reply box |
| hover | done | reply action, expander, dots, author name |
| focus-visible | done | Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style |
| pressed | done |  |
| selected | done | reply box focused state (`comments-form--focused`) recorded as replyFocused |
| disabled | blocked | the send button is hidden, not disabled, until text is entered; typing would be a draft we chose not to create |
| loading | blocked | thread expansion was instant from cache in our runs; no loader observed |

## Measurements (generated)


### Measurements: `comments` (/games/5475500-igry-s-zimney-atmosferoy at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| comments | 1 | 640×6099.11 |  |  |  |  |  | transparent / #232324 | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| header | 1 | 640×30 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| sort | 1 | 108.3×30 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition all |
| form | 2 | 640×57 |  |  |  |  |  | transparent / #2C2C2D | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| formInput | 2 | 640×26 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | position relative; transition all |
| formActions | 2 | 640×31 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| formSubmit | 0 | not visible (`.comments-form .button--type-primary`) | | | | | | | | | | |
| tree | 1 | 640×5955.11 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| item | 3 | 640×200, 640×208, 640×543.22 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| rootItem | 3 | 640×200, 640×439, 640×543.22 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| shell | 3 | 640×208, 640×543.22, 640×57 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| branches | 3 | 26×148, 26×208, 26×234 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| branchLine | 3 | 26×148, 26×208, 26×234 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| branchChild | 3 | 26×31 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | cursor pointer; transition all |
| author | 3 | 614×40, 640×40 |  |  | 0px 10px |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | transition all |
| avatar | 3 | 36×36 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition all |
| name | 3 | 52.64×22, 79.34×22, 80.09×22 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 500 |  | cursor pointer; transition all |
| detail | 3 | 24.27×18 |  |  |  |  |  | transparent / transparent | #595959 / #969C9D | 13px/18px 400 |  | cursor pointer; transition all |
| text | 3 | 614×86, 640×182, 640×78 | 0px 35px 0px 0px | 8px 0px 4px 0px |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| media | 3 | 640×235, 640×235.22, 640×310 | 4px 0px 6px 0px |  | 8px |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| reactions | 3 | 614×30, 640×30 |  | 10px 0px | 8px |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| footer | 3 | 614×24, 640×24 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| action | 3 | 65.22×22 |  | 0px 16px 0px 0px |  |  |  | transparent / transparent | #595959 / #969C9D | 15px/22px 400 |  | cursor pointer; transition all |
| expand | 3 | 65.83×22 |  |  |  |  |  | transparent / transparent | #0B5DD7 / #418AF4 | 15px/22px 400 |  | cursor pointer; transition all |
| limitExpand | 0 | not visible (`.comments-limit__expand`) | | | | | | | | | | |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| reply-action | hover | a.comment-action: opacity 1 → 0.72 | opacity → 0.72 |
| reply-action | focus-visible (Tab from previous focusable, :focus-visible=true) | a.comment-action: outlineStyle none → auto, outlineColor #595959 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |
| reply-action | pressed | a.comment-action: opacity 1 → 0.72 | opacity → 0.72 |
| expand | hover | button.link-button: opacity 1 → 0.72 | opacity → 0.72 |
| expand | focus-visible (Tab from previous focusable, :focus-visible=true) | button.link-button: outlineStyle none → auto, outlineColor #0B5DD7 → #101010, outlineWidth 3px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px |
| expand | pressed | button.link-button: opacity 1 → 0.72 | opacity → 0.72 |
| dots | hover | button.icon-button: backgroundColor transparent → #F2F2F2 | backgroundColor → #333333 |
| author-name | hover | no computed change | no computed change |

Other recorded states (raw values in the JSON): `replyUnfocused`, `replyFocused`

Crops: [default--dark--1.webp](comments/default--dark--1.webp), [default--dark--2.webp](comments/default--dark--2.webp), [default--dark--3.webp](comments/default--dark--3.webp), [default--dark--author-name.webp](comments/default--dark--author-name.webp), [default--dark--dots.webp](comments/default--dark--dots.webp), [default--dark--expand.webp](comments/default--dark--expand.webp), [default--dark--reply-action.webp](comments/default--dark--reply-action.webp), [default--light--1.webp](comments/default--light--1.webp), [default--light--2.webp](comments/default--light--2.webp), [default--light--3.webp](comments/default--light--3.webp), [default--light--author-name.webp](comments/default--light--author-name.webp), [default--light--dots.webp](comments/default--light--dots.webp), [default--light--expand.webp](comments/default--light--expand.webp), [default--light--reply-action.webp](comments/default--light--reply-action.webp), [focus-visible--dark--expand.webp](comments/focus-visible--dark--expand.webp), [focus-visible--dark--reply-action.webp](comments/focus-visible--dark--reply-action.webp), [focus-visible--light--expand.webp](comments/focus-visible--light--expand.webp), [focus-visible--light--reply-action.webp](comments/focus-visible--light--reply-action.webp), [hover--dark--author-name.webp](comments/hover--dark--author-name.webp), [hover--dark--dots.webp](comments/hover--dark--dots.webp), [hover--dark--expand.webp](comments/hover--dark--expand.webp), [hover--dark--reply-action.webp](comments/hover--dark--reply-action.webp), [hover--light--author-name.webp](comments/hover--light--author-name.webp), [hover--light--dots.webp](comments/hover--light--dots.webp), [hover--light--expand.webp](comments/hover--light--expand.webp), [hover--light--reply-action.webp](comments/hover--light--reply-action.webp), [pressed--dark--expand.webp](comments/pressed--dark--expand.webp), [pressed--dark--reply-action.webp](comments/pressed--dark--reply-action.webp), [pressed--light--expand.webp](comments/pressed--light--expand.webp), [pressed--light--reply-action.webp](comments/pressed--light--reply-action.webp), [reply-focused--dark--1.webp](comments/reply-focused--dark--1.webp), [reply-focused--light--1.webp](comments/reply-focused--light--1.webp), [reply-unfocused--dark--1.webp](comments/reply-unfocused--dark--1.webp), [reply-unfocused--light--1.webp](comments/reply-unfocused--light--1.webp)

