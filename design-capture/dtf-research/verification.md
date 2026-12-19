# Independent verification of 15 values

This page records an independent re-measurement of 15 values from this research pack, chosen at random and measured again on freshly loaded live dtf.ru pages on 2026-12-19 (UTC 19:05 to 19:11), about half an hour after the pack's own component captures (raw/components/*.json are stamped 18:36 UTC). The verifier did not use the pack's measuring scripts. It read scripts/components.config.mjs and scripts/pages.config.mjs only to learn which CSS selector and page each table row refers to, because the generated tables name parts (for example `quoteText`) but not their selectors.

## How the values were chosen

Seed: **1797707135** (the Unix time when the picker first ran, 2026-12-19 19:05:35 UTC).

`scripts/verify/pick.py` collects 995 candidate claims. These are tokens in design-tokens.json whose source names a CSS custom property resolved on `:root` or a `getComputedStyle(<selector>)` on a page element (colour, dimension and shadow tokens, one claim per theme), plus every single-valued Size, Padding, Radius, Background, Text colour and Font cell in the "Measurements (generated)" tables measured at 1440 or 390 px. It shuffles them with `random.Random(seed)` and takes claims in that order. Quotas come first: at least 4 colours, 4 sizes/spacings/radii, 3 typography values, both themes and both viewports. Then it fills to 15, with at most 2 claims per table or token group and at most one per element. The final draw has 5 colours (3 of them dark-theme), 6 sizes/paddings, 4 typography values, and 2 claims at 390 px.

Commands, run from the pack root (/home/user/WTrain/design-capture/dtf-research):

1. `python3 -I scripts/verify/pick.py` printed "seed 1797707135; 995 candidates; picked 15". Pick 4 of that draw was `components/search.md`, table `search`, row `section`, text colour light. That row exists only after typing a query into the site search, which is more than passive viewing, so it was redrawn.
2. `python3 -I scripts/verify/pick.py --seed 1797707135 --exclude "comp:search:section:Text colour light"` dropped the search claim, kept the other 14, and added the next eligible claim in the shuffled order (now #15, `comments` text font). These are the 15 claims below, saved in scripts/verify/picks.json.
3. `node scripts/verify/measure.mjs` (first run) made 7 page loads and printed "matched 13/15". The same 2 claims mismatched as in the second run.
4. `node scripts/verify/measure.mjs` (second run) made 8 page loads, because `body.app-loaded` did not appear on the first 390 px load and the page was reloaded once. It printed "matched 13/15". Between the two runs the pixel check was changed to scroll the element into view first, because the first run could not sample off-screen elements, and to keep crops of the samples that disagreed. All fresh values below come from this run. They are identical to the first run's.
5. `node /tmp/claude-0/s/187685551222/scratchpad/verify/skel.mjs` was a one-off script (1 page load, 1440 dark). It checked why the skeleton circle's painted pixel differs from its computed colour (see the note on #9).

In total there were 16 page loads, with one Chromium instance at a time and a pause of at least 1.5 s between loads. Each theme and viewport got a fresh context (1440×1000; or 390×844 with isMobile, hasTouch and deviceScaleFactor 3; locale ru-RU; colorScheme light or dark), stayed logged out, and aborted requests to every host except dtf.ru, api.dtf.ru, leonardo.osnova.io, fonts.googleapis.com and fonts.gstatic.com. The aborted hosts were mc.yandex.ru, yandex.ru and booster.osnova.io. The session proxy also refused the site's websocket to ws-sio.dtf.ru, which does not affect styles. TLS worked without `ignoreHTTPSErrors`. The cookie banner was closed with its "OK" button wherever it appeared. Nothing else was clicked, typed or submitted. Each element was measured with `getComputedStyle` and `getBoundingClientRect` on the first three visible instances of the selector, the same sampling the pack's tables use. Screenshots and crops are in /tmp/claude-0/s/187685551222/scratchpad/verify/ and are not part of the pack.

The match rules were: colours identical in hex (alpha within 0.01); dimensions within 0.5 px (1 px for sub-pixel widths); font size, line height and weight identical. A claim matches only if every sampled instance matches.

## Results

| # | claim (file and location in the pack) | page, viewport, theme | selector | pack value | fresh value | match? | note |
|---|---|---|---|---|---|---|---|
| 1 | components/header.md, table `header@390`, row `logo`, Padding | /, 390, light | `.header__logo` | 0px 16px | 0px 16px | yes | 1 element |
| 2 | components/action-pill.md, table `action-pill@390`, row `button`, Font | /id573499/5480257-obzor-igr-luchshie-i-hudshie-iz-projdennyh-igr, 390, light | `.content-footer--floating .content-footer-button` | 15px/22px 400 | 15px/22px 400 | yes | measured after scrolling to y=3000, as in the pack; 3 buttons |
| 3 | components/headline-card.md, table `headline-card`, row `widget`, Text colour (dark) | /, 1440, dark | `.news-widget` | #C9CCCF | #C9CCCF | yes | |
| 4 | design-tokens.json, `color.background.warning`, `$extensions.modes.light` | /, 1440, light | `:root` custom property `--theme-color-background-warning` | #FFF8E0 | #FFF8E0 | yes | resolved through a probe element's `color` |
| 5 | components/header.md, table `header`, row `logo`, Size | /, 1440, light | `.header__logo` | 90×60 | 90×60 | yes | |
| 6 | components/post-card.md, table `post-card`, row `card`, Text colour (dark) | /, 1440, dark | `.content--short` | #C9CCCF | #C9CCCF | yes | first 3 of 12 visible cards |
| 7 | components/action-pill.md, table `action-pill`, row `scrollToTop`, Padding | /id573499/…, 1440, light | `.scroll-to-top` | 0px 0px 24px 0px | 0px 0px 24px | yes | Chromium serialises the same four values as three |
| 8 | components/post-card.md, table `post-card`, row `pinnedCommentText`, Size | /, 1440, light | `.content-comment__text` | 562×38 | 562×38, 562×38, 562×19 | **no** | third card's pinned comment is a single line (crop checked); width, font 15/19 and padding match |
| 9 | components/skeleton-loader.md, table `skeleton-loader`, row `skeletonCircle`, Background (dark) | /, 1440, dark | `.skeleton-circle` | #353436 | #353436 | yes | painted centre pixel is #2D2D2E because an ancestor pulses its opacity (see below) |
| 10 | components/feed-tabs.md, table `feed-tabs@topic`, row `tab`, Text colour (light) | /games, 1440, light | `.tabs__tab` | #000000 | #000000 | yes | 2 found, 1 visible (the active "Посты" tab), as in the pack (n=1) |
| 11 | components/right-rail-widget.md, table `right-rail-widget`, row `section`, Font | /, 1440, light | `.sticky-stack-sidebar-section` | 17px/26px 400 | 17px/26px 400 | yes | |
| 12 | components/article-typography.md, table `article-typography`, row `quote`, Padding | /id573499/…, 1440, light | `.block-quote` | 0px 35px 0px 20px | 0px 35px 0px 20px | yes | |
| 13 | components/article-typography.md, table `article-typography`, row `quoteText`, Font | /id573499/…, 1440, light | `.block-quote > *` | 22px/30px 400 | 22px/30px 400 (bar, text), 15px/22px 400 (author) | **no** | the selector matches three different elements. The table reports the first one's font only (see below) |
| 14 | components/action-pill.md, table `action-pill`, row `scrollNext`, Size | /id573499/…, 1440, light | `.scroll-next-button` | 32×932 | 32×932 | yes | |
| 15 | components/comments.md, table `comments`, row `text`, Font | /games/5475500-igry-s-zimney-atmosferoy, 1440, light | `.comment-text` | 17px/26px 400 | 17px/26px 400 | yes | replacement for the redrawn search claim |

13 of 15 claims match and 2 do not.

## The mismatches

**#8, pinned-comment text size (content changed since capture, not a measurement error).** The pinned comment under a feed card is set in 15/19 text, so its box is 19 px tall per line. The pack captured three cards whose pinned comments all ran to two lines, and its table lists the single size 562×38. On the fresh load the first two pinned comments were again two lines (562×38), but the third ("Для рядового пользователя не доступно такое, так что в топку") fits on one line and measures 562×19. A crop of it confirms one line of text. Width, font, padding and colour match exactly. The pack's number was true for the comments it saw, but a single value presents a content-dependent height as if it were fixed. The `pinnedCommentText` row (and, by the same logic, the 640×50 `pinnedComment` row above it) in **components/post-card.md** should say that the height is 19 px per line of text rather than a fixed 38 px.

**#13, quote child font (a genuine error in the pack's generated table).** `.block-quote > *` matches three different children: the 4 px brand bar (`block-quote__line`), the quote text (`block-quote__text`, 22/30) and the author line (`block-quote__author`, 15/22). The Size column of the `quoteText` row correctly lists three sizes (4×52, 569×22, 569×30), but the Font column gives only 22px/30px 400. The fresh measurement finds the author line at 15px/22px 400, and a crop shows it visibly smaller than the quote. The pack's own raw data agrees: raw/components/article-typography--light.json records the third sample (`block-quote__author`) at 15px/22px. So the table contradicts the pack's own evidence. The cause is in scripts/gen_components.py: the row is built from `o = s[0]`, and `f=font(o)`, the padding, margin, gap, border, radius and shadow columns, and the "Other" column all describe only the first sample, while Size lists every distinct sample. The prose of components/article-typography.md ("author line 15/22 below") and the token `typography.quote` (22/30) are correct. Only the generated row is wrong.

What needs correcting:

- **components/article-typography.md**: the `quoteText` row of the `article-typography` table. Split it into bar (4 px, radius 2, #1793E6 / #197ABA), text (22/30 w400) and author (15/22 w400), or mark the single-valued columns as "first instance only".
- **scripts/gen_components.py** (the generator of every "Measurements (generated)" table): single-valued columns should list distinct values across samples, as Size and the colour columns already do, or say that they describe the first sample. Until then, any row whose selector matches dissimilar elements in components/*.md may understate variation in the Font, Padding, Margin, Gap, Border, Radius and Shadow columns. This verification hit one such row; the others were not re-checked.
- **components/post-card.md** (optional, wording): describe `pinnedCommentText` and `pinnedComment` heights as content-dependent.

No design-tokens.json value was contradicted.

**A surprising value that still matches: #9, the skeleton circle.** Its computed background is #353436, as the pack says, but the painted centre pixel in a screenshot was #2D2D2E. The one-off check found the reason. The circle's grandparent `.skeleton-content__wrapper` runs the `skeleton-loading` animation, which pulses opacity from 1 to .5. The wrapper was at opacity .75 at the moment of the one-off check. The #2D2D2E pixel, taken at a different moment in run 2, is what #353436 gives at about .56 opacity over the #232324 surface, which is within the 1 to .5 range. This matches the pulse described in motion/motion.md. The token value is the circle's real fill, and the rendered colour varies over time by design.

## Follow-up by the main session (after this report)

Both findings were acted on. scripts/gen_components.py now lists the distinct values of every column across all samples (font, padding, margin, gap, border, radius, shadow), not only the first sample's; every "Measurements (generated)" table in components/*.md was regenerated. The `quoteText` row now reads `22px/30px 400, 15px/22px 400` with radius 2px and backgrounds #1793E6 / #197ABA for the bar, matching the fresh measurement and the raw record. The pinned-comment height is content-dependent (19 px per line of 15/19 text); the table's 562×38 is correct for the three comments captured and is left as measured, with this note as the caveat. No other pack values changed.
