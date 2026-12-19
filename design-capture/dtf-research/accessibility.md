# Accessibility: what dtf does, and where WTrain must do better

Evidence: raw/a11y.json (scripts/a11y.mjs: interactive-element sizes in the first three screens of four pages at 390 and 360 px in a touch context, a 45-step Tab walk on the home page at 1440 px, document structure, reduced-motion check), raw/a11y-reduced-motion.json (modal and search opened under `prefers-reduced-motion: reduce`), the focus-visible state of every component (components/*.md, raw/components/*.json) and the contrast table in scales.md. WTrain's own contract (docs/spec/05-ux-and-design.md) asks for WCAG 2.2 AA, a 2 px focus outline and 48 px touch targets; every point below is measured against that.

## Focus indicator

dtf defines no focus style of its own. Every keyboard-focused control measured (header buttons, nav items, group headings, tabs, chips, counters, links, theme tiles, cookie button, modal buttons) shows Chromium's default ring, `outline: auto 1px`, which Chromium draws as a thin dark double ring: #101010 in light, #EEEEEE in dark, offset 0–1 px, following the element's radius. It is visible (17:1 against the page in light) but thin, it varies by browser, and on the accent primary button it sits directly against the blue. The one custom focus treatment is on text fields: a 1 px accent border plus a 3 px #E6EFFD ring (100 ms). Settings radios put focus on a visually hidden input, so the visible radio shows no ring at all.

For WTrain: a 2 px outline in the accent colour with a 2 px offset, the same in both themes (checked for 3:1 against both page and surface), on every interactive element including radios and tiles. Do not rely on the browser default.

## Keyboard order and operability

The home page Tab order at 1440 px starts with an off-screen 24×24 banner close button, then the logo, the promo link, search, and then each header text button twice: "Написать" and "Войти" are each a link wrapping a button, so both receive focus (four stops for two controls). Then come 27 navigation items and group headings before the first feed card; there is no skip link. Reaction pills are `div`s and cannot be reached or activated by keyboard at all. Escape did not close the sign-in modal or the date dropdown (it does close search and the image lightbox), and arrow keys did not move through dropdown options or search results.

For WTrain: one tab stop per control (never nest a button in a link), a "skip to content" link as the first stop, every action reachable and operable by keyboard (reactions or their WTrain equivalents as real buttons with `aria-pressed`), Escape closes every overlay and returns focus to its trigger, and menus support arrow keys.

## Structure and names

On the home page at 390 px: `lang="ru"` is set (good), but there are no `header`, `nav` or `main` landmarks (0 of each), no `h1`, 124 of 171 images without an `alt` attribute, and 69 buttons or links with no accessible name (icon-only controls such as search, tab bar items, counters and the store badges). The viewport meta tag contains `user-scalable=no`, which blocks pinch zoom in browsers that honour it.

For WTrain: landmarks, one `h1` per page, `alt` on every image (empty for decorative ones), an accessible name on every icon-only control, and never disable zoom.

## Touch target sizes (390 and 360 px, touch emulation)

Of 123 interactive elements in the first three screens of the home page, a long read, a comment thread and the appearance settings, 25 are smaller than 24 px in one dimension, 76 smaller than 44 px and 79 smaller than 48 px. The smallest non-inline offenders are the compact comment counters in the headline list (38.6–45.9 × 22), the "куки" link in the cookie banner (27.7 × 15), the 22 px avatar stickers, topic and time links in the author line (18 px tall), and author names (22 px tall). Footer counters and small buttons are 28 px tall, icon buttons 32 px, minimal buttons 34 px, header buttons 42 px. Things that do meet 48 px: nav items (202 × 48), tab bar items (59.7 × 50), sign-in modal buttons (300 × 48), mobile tabs (56 px tall).

Several of the small ones are inline text links, which WCAG 2.2's 24 px minimum (2.5.8) exempts, but the counters, stickers and banner link are not. WTrain's 48 px rule is stricter than dtf everywhere except the nav and tab bar; keep dtf's compact visual sizes where wanted but extend the hit area with padding or a pseudo-element.

## Contrast shortfalls

From the contrast table in scales.md: green positive ratings #30B03D on white 2.84:1 (on the page grey 2.53:1), the tab bar's active icon #19A3FF on white glass 2.72:1 (below 3:1 for UI components), white text on the dark-theme primary button #418AF4 3.41:1 (below 4.5:1 for 17 px w500 labels) and the tertiary grey #808080 at 3.53–3.95:1, acceptable only for large text and non-text UI. Hairline borders #E5E5E5 (1.26:1) are decorative; that is fine for separators but not for input boundaries, where dtf relies on a fill colour (#F5F5F5 on white, about 1.09:1) rather than a border. All main text pairs pass AA comfortably (secondary #595959 is 6.26:1 on the page grey; dark secondary #969C9D 5.64:1 on the dark surface).

For WTrain: keep the text pairs, darken the success green to at least 4.5:1 on its surface, use the accent for the active tab icon, darken the dark-theme primary button (or use dark text on it), and give inputs a boundary of at least 3:1.

## State not by colour alone

The active tab is marked by colour plus a 3 px underline (good). The active navigation item is marked by a filled pill plus an accent icon (good). The active tab bar item is marked by colour only (#19A3FF vs black), and the selected theme tile by a thin accent border plus label colour. The selected dropdown option uses only a light grey row (#F2F2F2), the same as hover.

## Hover-only and pointer assumptions

All 148 hover rules are inside `(hover:hover)`, so touch users never get stuck hover states (good). Some popovers (author cards, the showcase list, reaction lists, the "edited" marker) open on pointer hover after a short delay; whether each also opens on keyboard focus was not tested. WTrain should open any such popover on focus as well, or avoid hover-only content.

## Motion

With `prefers-reduced-motion: reduce`, dtf removes the modal and popover entrances (18 media blocks, plus a site setting `data-effects=reduced` for the tab bar bounce). Colour transitions (100 ms) and image fades remain, which is acceptable. Skeleton loaders keep pulsing under reduce (45 pulsing skeletons observed in both modes). WTrain should stop the pulse under reduced motion.

## Summary of where WTrain must exceed dtf

| Area | dtf (measured) | WTrain target |
|---|---|---|
| Focus ring | browser default, 1 px, varies by browser | 2 px accent outline, 2 px offset, every control |
| Tab order | no skip link, doubled stops, divs as buttons | skip link, one stop per control, all actions focusable |
| Escape | does not close modal or dropdown | closes every overlay, restores focus |
| Landmarks and names | none; 69 unnamed controls; 124 images without alt | landmarks, `h1`, names, alt |
| Touch targets | 79 of 123 below 48 px | 48 px minimum hit area |
| Contrast | 3 failing pairs | all text 4.5:1, UI 3:1 in both themes |
| Zoom | `user-scalable=no` | zoom allowed |
| Reduced motion | entrances removed, pulse continues | everything non-essential stops |
