# Gaps: what this pack does not cover, and why

Everything listed in research-state.json is either done or blocked with a reason; this page collects the blocked items and other known limits in one place so the designer knows where the evidence stops.

## Not observable without logging in or writing

The brief forbids signing in, voting, reacting, following, posting and submitting forms, so the following were never seen: the logged-in header (avatar menu, notifications, messenger), selected reactions and bookmarks (the active-reaction CSS exists and is listed in raw/css-states.json, but its rendered look is unmeasured), the comment composer with text and its send button, any loading state that follows a submit (sign-in, comment), error and validation messages, the post editor, and the logged-in theme presets beyond what the appearance page's previews show. Disabled states are therefore rare: the only disabled control reachable logged out is the sign-in modal's primary button (opacity .5).

## Features dtf does not have

There is no table of contents block in dtf articles (none in 13 sampled articles, and no TOC styles in the stylesheet apart from an editor-only anchor tool), so the "TOC" item in the brief has no dtf reference; WTrain will need to design it from its own principles. Figure captions under images did not appear in those 13 articles either, and the only caption styles are the image lightbox's. The header and bottom tab bar never hide on scroll, so there is no hide/show motion to copy. Hover on buttons and navigation has no transition at all; the "hover motion" clips document that absence.

## Blocked by the network policy

The capture ran through a proxy that only allowed dtf.ru, api.dtf.ru, leonardo.osnova.io and Google Fonts. Ads (booster.osnova.io), analytics, the error tracker and the realtime websocket were blocked, so ad slots render as skeleton placeholders, live counters do not update, and third-party embeds (YouTube) show only their posters. The right-rail ad skeletons in screenshots are an artefact of this, not dtf's normal look.

## Partially measured

Several components exist once per page (header, cookie banner, floating pill, modal, date selector), so they have one instance per theme rather than three. Touch-only states (hover on the tab bar and mobile tabs) are n/a because `(hover:hover)` gates every hover rule. The infinite-scroll list loader never became visible because the next page arrived first. Keyboard arrow navigation in dropdowns and search results was tested only by observation (no highlight moved). Popovers opening on keyboard focus were not tested. Escape behaviour was recorded in single runs. On article pages at 390 px the document scrolls inside an app container, so window-based scroll tracking read 0; element positions were tracked instead.

## Theme coverage

Only the "classic" preset was measured in light and dark (what a logged-out visitor gets, selected by `prefers-color-scheme`). The other presets (contrast, gta, games, dtf) appear only as previews on the appearance page; their custom properties are in tokens-raw.json (`raw_by_scope`) but were not rendered across pages.

## Snapshot caveats

dtf deployed a new JavaScript build during the capture (main script `index-B5wjgRRc.js`; CSS unchanged as `index-Dl8_6BLW.css`). Hashed class names in the raw records and scripts (`_1jPJHnAB`, `e2dEwfuq`, `MaoZbL6q`, `zvEjzVpg` and so on) are specific to this build and will break after future deploys. Content (posts, counts, promo texts) is whatever was live on 2026-12-19.

## Assets deliberately not collected

No font files, icon SVG geometry, logos or images were saved as assets. Icons are described in icons.md from attribute statistics and a pixel measurement; screenshots and crops are internal reference only and are kept out of the git repository (they travel in the hand-over zip).
