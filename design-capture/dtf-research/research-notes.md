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

## Open hypotheses

- Spacing grid: tokens use 8, 12, 16, 20, 24 px; nav items 48 px tall with 4 px between (52 px pitch). Hypothesis: a 4 px base grid with 8 px preferred steps (confidence medium, to be settled in scales.md from the inventory).
- Radius: 24 px islands (cards, widgets), pill buttons (fully rounded via `button--rounded`), 8 to 12 px media. To confirm from inventory.
- Table of contents: no TOC block found in the chosen long-read. Possibly not a dtf feature in the classic editor. To search once more before calling it a gap.
