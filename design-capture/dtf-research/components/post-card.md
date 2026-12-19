# Post card and its parts

Measured on / at 1440 px (10 targets, 29 parts). Contact sheet: [_sheets/post-card.png](_sheets/post-card.png). Cropped states: [post-card/](post-card/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/post-card*.json.

The feed card is a white island 640 px wide; top corners 28.656 px (superellipse-scaled 24 px), cards stacked with 8 px gaps on the #F2F2F2 page. Anatomy from top:

The author line (72 px tall, padding 20 20 12 20): 40 px round avatar with an optional 22 px round "sticker" badge (1 px white ring) overlapping its corner, author name 15/22 w500, a second line of meta 13/18 in secondary (#595959) with the topic name and relative time, and on the right a small "Подписаться" (subscribe) chip button (size s: 28 px tall, radius 28, 13/13 w500, #F2F2F2 background).

The title, 20/26 w500, padding 0 20 12; an editorial tick (22 px, brand #1793E6) may follow. The lead, 17/26 w400, then media: images and video at 592 px wide (24 px inset each side) with radius 10. Long posts are clipped and end with a "Показать полностью" (read more) link in accent, 17/26.

The reaction row: emoji pills 30 px tall, radius 30, padding 0 8, background #F2F2F2 (#333333 dark), count 15/22 w500 secondary; a 30×30 "add reaction" pill with a 20 px plus. Reactions are divs, not buttons, so they are not keyboard-reachable. The footer (54 px, padding 0 20): counter buttons for comments, reposts, bookmarks and views (20 px icon, 15/22 count, 28 px tall). A pinned comment may follow (15/19 text, padding 0 20 12).

Hover, all instant: chips and links .72 opacity; footer counters turn accent with a 10% accent circle behind the icon; reaction pills darken from #F2F2F2 to #E9E9E9 (dark #2C2C2D); the subscribe chip goes #F2F2F2 → #E5E5E5 (pressed #DBDBDB); avatars brighten (filter brightness 1.1). The card itself, its title, media and pinned comment have no hover state.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | three cards, every part |
| hover | done | chips, author, read more, reactions, footer counters; card, title and media have none |
| focus-visible | done | Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style; reactions are not focusable |
| pressed | done |  |
| selected | blocked | a chosen reaction or bookmark needs a logged-in vote, which the brief forbids; the CSS state for an active reaction is in raw/css-states.json |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | done | loading card = skeleton card, see skeleton-loader.md |

## Measurements (generated)


### Measurements: `post-card` (/ at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| card | 3 | 640×703.03, 640×717, 640×886.66 | 0px 0px 6px 0px |  |  |  | 28.656px 28.656px 0px 0px | #FFFFFF / #232324 | #000000 / #C9CCCF | 17px/26px 400 | transparent 0px -1px 0px 0px | transition all |
| header | 3 | 640×72 | 20px 20px 12px 20px |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| author | 3 | 135.75×40, 163.13×40, 208.14×40 |  | 0px 12px 0px 0px | 0px 12px, 0px 10px |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | transition all |
| avatar | 3 | 40×40 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition all |
| avatarSticker | 3 | 22×22 |  |  |  | 1px solid #FFFFFF | 50% | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | position absolute; cursor pointer; transition all |
| authorName | 3 | 107.13×22, 117.02×22, 63.75×22 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 500 |  | cursor pointer; transition all |
| authorDetails | 3 | 111.13×18, 156.14×18, 85.75×18 |  |  |  |  |  | transparent / transparent | #595959 / #969C9D | 13px/18px 400 |  | transition all |
| topic | 3 | 32.14×18, 38.78×18, 97.77×18 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 13px/18px 400 |  | cursor pointer; transition all |
| time | 3 | 32.38×15 |  |  |  |  |  | transparent / transparent | #595959 / #969C9D | 13px/18px 400 |  | cursor pointer; transition all |
| chips | 3 | 100.33×28, 82.31×28 | 0px 10px 1px 0px, 0px 10px 1px 10px |  |  |  | 28px | #F2F2F2 / #333333 | #000000 / #C9CCCF | 13px/13px 500 |  | cursor pointer; transition all |
| body | 3 | 640×477.03, 640×541, 640×660.66 | 0px 0px 6px 0px |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | position relative; transition all |
| title | 3 | 640×32, 640×64 | 0px 20px 12px 20px, 0px 20px 6px 20px |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 20px/26px 500 |  | transition all |
| titleLink | 3 | 292.97×24, 391.5×24, 550.77×50 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 20px/26px 500 |  | cursor pointer; transition all |
| lead | 3 | 585×104, 585×130, 585×78 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| leadLink | 2 | 172.03×20, 191.14×20 |  |  |  |  |  | transparent / transparent | #0B5DD7 / #418AF4 | 17px/26px 400 |  | cursor pointer; transition all |
| blockWrapper | 3 | 640×130, 640×394.66, 640×78 |  | 0px 0px 20px 0px, 12px 0px 0px 0px, 0px 0px 12px 0px |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| media | 3 | 592×295.03, 592×333, 592×394.66 |  |  |  |  | 10px | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | cursor zoom-in; transition all |
| readMore | 3 | 192.52×26 |  |  |  |  |  | transparent / transparent | #0B5DD7 / #418AF4 | 17px/26px 400 |  | cursor pointer; transition all |
| reactionsRow | 3 | 600×30 |  |  | 8px |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| reaction | 3 | 48.53×30, 57.06×30, 65.59×30 | 0px 8px |  | 4px |  | 30px | #F2F2F2 / #333333 | #595959 / #969C9D | 15px/22px 500 |  | position relative; cursor pointer; transition all |
| reactionAdd | 3 | 30×30 |  |  | 4px |  | 30px | #F2F2F2 / #333333 | #595959 / #969C9D | 15px/22px 500 |  | position relative; cursor pointer; transition all |
| footer | 3 | 640×54 | 0px 20px |  | max(10px, min(14.2857% - 37.1429px, 20px)) |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| footerButton | 3 | 28×28, 55.3×28 |  |  | 2px |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | position relative; cursor pointer; transition all |
| footerLabel | 3 | 25.3×22, 26.28×22 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | cursor pointer; transition all |
| stats | 3 | 56.28×28 |  |  | 2px |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/22px 400 |  | position relative; cursor pointer; transition all |
| pinnedComment | 3 | 640×50 | 0px 20px 12px 20px |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | cursor pointer; transition all |
| pinnedCommentText | 3 | 562×38 | 0px 24px 0px 0px |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 15px/19px 400 |  | cursor pointer; transition all |
| repostLabel | 1 | 640×48 | 4px 35px 0px 20px | 0px 0px 8px 0px |  |  |  | transparent / transparent | #0B5DD7 / #418AF4 | 15px/22px 400 |  | transition all |
| editorialIcon | 2 | 22×22 |  | -4px 0px 0px 0px |  |  |  | transparent / transparent | #1793E6 / #197ABA | 20px/26px 500 |  | position relative; cursor pointer; transition all |

| Target | State | Change in light (default → state) | Dark (→ state) |
| --- | --- | --- | --- |
| card | hover | no computed change | no computed change |
| title | hover | no computed change | no computed change |
| title | focus-visible (Tab from previous focusable, :focus-visible=true) | a: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |
| title | pressed | no computed change | no computed change |
| chip | hover | button.button: backgroundColor #F2F2F2 → #E5E5E5 | backgroundColor → #2C2C2D |
| chip | focus-visible (Tab from previous focusable, :focus-visible=true) | button.button: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px |
| chip | pressed | button.button: backgroundColor #F2F2F2 → #DBDBDB | backgroundColor → #2C2C2D |
| author-name | hover | a.author__name: opacity 1 → 0.72 | opacity → 0.72 |
| author-name | focus-visible (Tab from previous focusable, :focus-visible=true) | a.author__name: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |
| read-more | hover | button.link-button: opacity 1 → 0.72 | opacity → 0.72 |
| read-more | focus-visible (Tab from previous focusable, :focus-visible=true) | button.link-button: outlineStyle none → auto, outlineColor #0B5DD7 → #101010, outlineWidth 3px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px |
| read-more | pressed | button.link-button: opacity 1 → 0.72 | opacity → 0.72 |
| reaction | hover | div.reaction-item: backgroundColor #F2F2F2 → #E9E9E9 | backgroundColor → #2C2C2D |
| reaction | focus-visible (Shift + focus(), :focus-visible=false) | no computed change | no computed change |
| reaction | pressed | div.reaction-item: backgroundColor #F2F2F2 → #E9E9E9 | backgroundColor → #2C2C2D |
| reaction-add | hover | div.reaction-item: backgroundColor #F2F2F2 → #E9E9E9 | backgroundColor → #2C2C2D |
| reaction-add | focus-visible (Shift + focus(), :focus-visible=false) | no computed change | no computed change |
| reaction-add | pressed | div.reaction-item: backgroundColor #F2F2F2 → #E9E9E9 | backgroundColor → #2C2C2D |
| footer-button | hover | button.content-footer-button: color #000000 → #0B5DD7; div.content-footer-button__icon: color #000000 → #0B5DD7, backgroundColor transparent → #0B5DD7/0.1; svg.icon: color #000000 → #0B5DD7, fill #000000 → #0B5DD7; use: color #000000 → #0B5DD7, fill #000000 → #0B5DD7; div.content-footer-button__label: color #000000 → #0B5DD7 | color → #418AF4; color → #418AF4, backgroundColor → #418AF4/0.1; color → #418AF4, fill → #418AF4; color → #418AF4, fill → #418AF4; color → #418AF4 |
| footer-button | focus-visible (Tab from previous focusable, :focus-visible=true) | button.content-footer-button: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px |
| footer-button | pressed | button.content-footer-button: color #000000 → #0B5DD7; div.content-footer-button__icon: color #000000 → #0B5DD7, backgroundColor transparent → #0B5DD7/0.1; svg.icon: color #000000 → #0B5DD7, fill #000000 → #0B5DD7; use: color #000000 → #0B5DD7, fill #000000 → #0B5DD7; div.content-footer-button__label: color #000000 → #0B5DD7 | color → #418AF4; color → #418AF4, backgroundColor → #418AF4/0.1; color → #418AF4, fill → #418AF4; color → #418AF4, fill → #418AF4; color → #418AF4 |
| media | hover | no computed change | no computed change |
| pinned-comment | hover | no computed change | no computed change |
| pinned-comment | focus-visible (Tab from previous focusable, :focus-visible=true) | a.content-comment: outlineStyle none → auto, outlineColor #000000 → #101010, outlineWidth 3px → 1px, outlineOffset 0px → 1px | outlineStyle → auto, outlineColor → #EEEEEE, outlineWidth → 1px, outlineOffset → 1px |

Crops: [default--dark--1.webp](post-card/default--dark--1.webp), [default--dark--2.webp](post-card/default--dark--2.webp), [default--dark--3.webp](post-card/default--dark--3.webp), [default--dark--author-name.webp](post-card/default--dark--author-name.webp), [default--dark--card.webp](post-card/default--dark--card.webp), [default--dark--chip.webp](post-card/default--dark--chip.webp), [default--dark--footer-button.webp](post-card/default--dark--footer-button.webp), [default--dark--media.webp](post-card/default--dark--media.webp), [default--dark--pinned-comment.webp](post-card/default--dark--pinned-comment.webp), [default--dark--reaction-add.webp](post-card/default--dark--reaction-add.webp), [default--dark--reaction.webp](post-card/default--dark--reaction.webp), [default--dark--read-more.webp](post-card/default--dark--read-more.webp), [default--dark--title.webp](post-card/default--dark--title.webp), [default--light--1.webp](post-card/default--light--1.webp), [default--light--2.webp](post-card/default--light--2.webp), [default--light--3.webp](post-card/default--light--3.webp), [default--light--author-name.webp](post-card/default--light--author-name.webp), [default--light--card.webp](post-card/default--light--card.webp), [default--light--chip.webp](post-card/default--light--chip.webp), [default--light--footer-button.webp](post-card/default--light--footer-button.webp), [default--light--media.webp](post-card/default--light--media.webp), [default--light--pinned-comment.webp](post-card/default--light--pinned-comment.webp), [default--light--reaction-add.webp](post-card/default--light--reaction-add.webp), [default--light--reaction.webp](post-card/default--light--reaction.webp), [default--light--read-more.webp](post-card/default--light--read-more.webp), [default--light--title.webp](post-card/default--light--title.webp), [focus-visible--dark--author-name.webp](post-card/focus-visible--dark--author-name.webp), [focus-visible--dark--chip.webp](post-card/focus-visible--dark--chip.webp), [focus-visible--dark--footer-button.webp](post-card/focus-visible--dark--footer-button.webp), [focus-visible--dark--pinned-comment.webp](post-card/focus-visible--dark--pinned-comment.webp), [focus-visible--dark--reaction-add.webp](post-card/focus-visible--dark--reaction-add.webp), [focus-visible--dark--reaction.webp](post-card/focus-visible--dark--reaction.webp), [focus-visible--dark--read-more.webp](post-card/focus-visible--dark--read-more.webp), [focus-visible--dark--title.webp](post-card/focus-visible--dark--title.webp), [focus-visible--light--author-name.webp](post-card/focus-visible--light--author-name.webp), [focus-visible--light--chip.webp](post-card/focus-visible--light--chip.webp), [focus-visible--light--footer-button.webp](post-card/focus-visible--light--footer-button.webp), [focus-visible--light--pinned-comment.webp](post-card/focus-visible--light--pinned-comment.webp), [focus-visible--light--reaction-add.webp](post-card/focus-visible--light--reaction-add.webp), [focus-visible--light--reaction.webp](post-card/focus-visible--light--reaction.webp), [focus-visible--light--read-more.webp](post-card/focus-visible--light--read-more.webp), [focus-visible--light--title.webp](post-card/focus-visible--light--title.webp), [hover--dark--author-name.webp](post-card/hover--dark--author-name.webp), [hover--dark--card.webp](post-card/hover--dark--card.webp), [hover--dark--chip.webp](post-card/hover--dark--chip.webp), [hover--dark--footer-button.webp](post-card/hover--dark--footer-button.webp), [hover--dark--media.webp](post-card/hover--dark--media.webp), [hover--dark--pinned-comment.webp](post-card/hover--dark--pinned-comment.webp), [hover--dark--reaction-add.webp](post-card/hover--dark--reaction-add.webp), [hover--dark--reaction.webp](post-card/hover--dark--reaction.webp), [hover--dark--read-more.webp](post-card/hover--dark--read-more.webp), [hover--dark--title.webp](post-card/hover--dark--title.webp), [hover--light--author-name.webp](post-card/hover--light--author-name.webp), [hover--light--card.webp](post-card/hover--light--card.webp), [hover--light--chip.webp](post-card/hover--light--chip.webp), [hover--light--footer-button.webp](post-card/hover--light--footer-button.webp), [hover--light--media.webp](post-card/hover--light--media.webp), [hover--light--pinned-comment.webp](post-card/hover--light--pinned-comment.webp), [hover--light--reaction-add.webp](post-card/hover--light--reaction-add.webp), [hover--light--reaction.webp](post-card/hover--light--reaction.webp), [hover--light--read-more.webp](post-card/hover--light--read-more.webp), [hover--light--title.webp](post-card/hover--light--title.webp), [pressed--dark--chip.webp](post-card/pressed--dark--chip.webp), [pressed--dark--footer-button.webp](post-card/pressed--dark--footer-button.webp), [pressed--dark--reaction-add.webp](post-card/pressed--dark--reaction-add.webp), [pressed--dark--reaction.webp](post-card/pressed--dark--reaction.webp), [pressed--dark--read-more.webp](post-card/pressed--dark--read-more.webp), [pressed--dark--title.webp](post-card/pressed--dark--title.webp), [pressed--light--chip.webp](post-card/pressed--light--chip.webp), [pressed--light--footer-button.webp](post-card/pressed--light--footer-button.webp), [pressed--light--reaction-add.webp](post-card/pressed--light--reaction-add.webp), [pressed--light--reaction.webp](post-card/pressed--light--reaction.webp), [pressed--light--read-more.webp](post-card/pressed--light--read-more.webp), [pressed--light--title.webp](post-card/pressed--light--title.webp)

