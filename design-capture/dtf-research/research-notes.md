# Research notes (running)

Capture date 2026-12-19, logged out, Chromium (Playwright) through the session proxy. Network policy allows only dtf.ru, api.dtf.ru, leonardo.osnova.io and Google Fonts; everything else (Yandex Metrica, booster.osnova.io ads, hawk.so error tracker, ws-sio.dtf.ru websocket, third-party embeds such as YouTube, multitransfer.ru) is aborted by the toolkit's route filter. Effect: ad slots stay as skeletons, live counters do not update, YouTube embeds show their poster only.

## Established facts (high confidence, from stylesheets and computed styles)

The site is a Vite SPA (assets/index-*.css, 390 KB) using BEM blocks (`content`, `content-header`, `author`, `reaction-item`, `news-widget`, `tabbar`, `button--size-l`, ...) mixed with hashed CSS-module classes (`_1jPJHnAB`, `MaoZbL6q`). Hashed classes are snapshot-specific; selectors in scripts/ that use them may break after a dtf deploy.

Theme system: `<html data-theme="classic" data-color-mode="auto">` for logged-out visitors; `prefers-color-scheme` selects dark. Five presets exist (classic, contrast, gta, games, dtf), each light and dark, all expressed as `--theme-color-*` custom properties over a `--gray-NN` ramp whose number is the HSL lightness (gray-96 = #F2F2F2, gray-26 = #232324). The appearance page previews them through `[data-theme-preview]`.

Font: Roboto 400/500/700 (+ italics) from Google Fonts, stack `Roboto, system-ui, -apple-system, "Segoe UI", Roboto, Ubuntu, Cantarell, "Noto Sans", sans-serif`. `<body data-font-family="Roboto">` suggests the font is a user setting (logged-in only).

Layout tokens (`:root`): 3-column max 1280 px = left aside 220 + 640 feed + right aside 320, plus gaps; header 60 px (102 px on mobile with a 42 px promo strip); tabbar 50 px; `--layout-border-radius: 24px`; island gap 8 px; content side offset 16 px... (see layout.md for the measured values per viewport).

Breakpoints that carry most rules: 640, 925, 1025 (max 1024) and 1240 px; `(hover:hover)` gates 148 rules, so hover styles never apply on touch.

Motion character from the stylesheet walk: 110 transition declarations, most 100 ms (43) and 150 ms (36), easing `linear` (40) and `ease` (35); properties opacity, transform, background-color, border-color, box-shadow. Modals: underlay fade 200 ms ease; window `modal-enter` 150 ms ease (scale .9 to 1, opacity) from 640 px, `modal-enter-slide` (translateY 100% to 0) below. Skeleton pulse: opacity 1 to .5, 1 s linear alternate infinite. 18 `prefers-reduced-motion: reduce` blocks switch animations off.

Focus: no custom focus style. Every focus-visible state measured so far is Chromium's default (`outline: auto 1px rgb(16,16,16)`), rendered as a dark double ring. This is the main accessibility gap for WTrain to beat.

## Hover/pressed patterns seen so far (header, nav)

Icon buttons and links: opacity 1 to .72 on hover and pressed. Secondary (white) button: shadow lift (`--theme-shadow-button-secondary-hover`), pressed uses the flatter `-pressed` shadow. Primary button: background #0B5DD7 to #2664BF (accent-strong) on hover, #2A6DD1 (accent-strongest) pressed. Nav item: transparent to white (content background) pill on hover; pressed shows a ripple overlay (`.ripple-effect`, 450 ms ease-out, currentColor at .07 opacity). Group heading: chevron fades in (opacity 0 to 1) on hover/focus.

## Hypotheses, now settled

- Spacing grid: settled as a 4 px base with 2/6/10 px half-steps (70.9% of 61k spacing samples on 4 px; 8 px fits only 24.7%; 2 px fits 93.7% but is too fine to be a design intent). Confidence medium-high. See scales.md.
- Radius: settled. Islands 24 px declared, 28.656 px rendered via superellipse smoothing; pills use radius = height; media 10 px, bordered media and previews 12 px.
- Table of contents: not a dtf feature. None in 13 sampled articles, no TOC CSS. Figure captions also absent in the sample. Recorded in gaps.md.

## Later findings (after the first notes)

- Hover and press have no transitions anywhere on buttons, nav items, links, counters or tiles; only fields (100 ms linear), the reaction icon transform (200 ms) and tab colour (150 ms) transition. Overlays carry all the motion (popover 180 ms `cubic-bezier(.22,1,.36,1)`, modal 150 ms + 200 ms underlay).
- Header and tab bar never hide on scroll (positions tracked every 40 ms at 390 and 1440 px). The floating action pill on articles is present from load and static.
- Theme switching on /settings/appearance works logged out and swaps instantly (between two screencast frames).
- Escape does not close the sign-in modal or the date dropdown; it closes search and the image lightbox.
- Header text buttons are links wrapping buttons: two tab stops each. Reactions are divs (not focusable). No landmarks, no h1 on the home page, 69 unnamed controls, `user-scalable=no`.
- Icons: one external sprite of 207 symbols, drawn as outlined strokes (fills, evenodd), optical stroke about 2 px at 20 to 28 px and about 1.4 px at 16 px, round caps and joins, currentColor.
- Active tab: primary colour plus a 3 px accent underline; active tab bar icon #19A3FF (fails 3:1 on white glass).
- Reduced motion removes modal/popover entrances but not the skeleton pulse.
- Infrastructure: dtf deployed a new JS build mid-capture and the 1.5 MB bundle was sometimes aborted through the proxy, leaving the SPA unhydrated; lib.mjs now waits for `body.app-loaded` and reloads once.
