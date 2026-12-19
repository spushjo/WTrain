# dtf.ru design language, measured

This folder is a measured description of how dtf.ru looks and behaves, gathered on 2026-12-19 with a logged-out Chromium (Playwright) at seven widths (1920, 1440, 1280, 1024, 768, 390, 360) in light and dark. It exists so WTrain's redesign can adopt dtf's design language (density, hierarchy, colour, shape, motion) without copying its identity: no fonts, icon geometry, logos or images were taken. Values come from `getComputedStyle` on live pages and from the site's stylesheets; surprising values were cross-checked in pixels, and an independent re-measurement is recorded in verification.md.

## Principles, as the measurements show them

Density. dtf is a dense reading interface built on one 640 px column. Body text is 17/26, but most of the screen is 15/22 and 13/18 meta text. Spacing is tight and regular: 4 px between list items, 8 px between cards, 12 px under titles, 20 px of card padding. Controls are compact (28 px chips, 34 px and 42 px buttons). Only the navigation items are a generous 48 px tall. Spacing follows a 4 px grid with deliberate 2, 6 and 10 px half-steps (71% of all spacing samples sit on the 4 px grid; an 8 px grid fits only 25%).

Hierarchy comes from weight and colour, not size. The six most common type styles cover 92% of all text and span only 13 to 20 px. Titles are 20/26 w500, and the article title is no larger than the card title. Emphasis is w500 rather than bold. There are exactly two text greys per theme, #000 and #595959 in light, plus one accent for anything interactive. Nothing uses letter-spacing.

Colour is near-monochrome plus one blue. Light mode is a #F2F2F2 page with #FFFFFF islands. Dark mode is a cool near-black (#161617 page, #232324 islands) rather than pure black. A single accent (#0B5DD7 light, #418AF4 dark) marks links, primary buttons and active items. It darkens on hover (#2664BF) and again on press (#2A6DD1). The header carries a faint brand tint (#D9F0FF). State changes are mostly opacity (.72) or a step along the grey ramp (#F2F2F2, #E5E5E5, #DBDBDB).

Shape is soft and flat. Content sits on islands with 24 px corners, which Chromium renders as 28.656 px smoothed superellipse corners. Every control is a pill whose radius equals its height. Media get 10 px. Elevation has three levels: flat islands with no shadow, raised secondary buttons with a 1–2 px shadow, and floating popovers, toasts and glass bars with `0 4px 20px rgba(0,0,0,.08)` or a 17 px backdrop blur.

Motion is almost absent, and short when it appears. Hover and press on buttons, links, navigation and counters switch instantly. Overlays get a single entrance: popovers scale from .96 over 180 ms on `cubic-bezier(.22,1,.36,1)`, and modals scale from .9 over 150 ms over a 200 ms underlay fade. The only playful motion is the mobile tab bar's 300 ms bounce. Bars never hide on scroll, and theme changes swap instantly.

Where WTrain must do better than dtf (accessibility.md): dtf has no focus style of its own, doubles some tab stops, can't be operated by keyboard in places (reactions, Escape on modals), has no landmarks, misses accessible names on 69 controls, and 79 of 123 measured mobile targets are under 48 px. Three colour pairs also fail contrast.

## The 15 most important tokens

| Token | Light | Dark | Where it shows |
|---|---|---|---|
| color.background.page | #F2F2F2 | #161617 | behind every island |
| color.background.surface | #FFFFFF | #232324 | cards, widgets, popovers |
| color.text.primary | #000000 | #C9CCCF | 54% of text |
| color.text.secondary | #595959 | #969C9D | 38% of text: meta, tabs |
| color.accent.default | #0B5DD7 | #418AF4 | links, primary button, active |
| color.accent.hover (accent-strong) | #2664BF | #598FDE | primary hover, link hover |
| color.border.default | #E5E5E5 | #353436 | hairlines, skeletons |
| typography.body | 17/26 w400 Roboto | same | body, nav |
| typography.label | 15/22 w500 | same | names, labels |
| typography.title | 20/26 w500 | same | card and article titles |
| typography.meta | 13/18 w400 | same | time, topic, counts |
| radius.island | 24px (rendered 28.656px smoothed) | same | cards, popovers, modals |
| radius.pill | 9999px (radius equals the control height) | same | every button and chip |
| space.4 / 8 / 12 / 20 | 4, 8, 12, 20 px | same | item gap, card gap, title gap, card padding |
| duration.popover + easing.emphasized-out | 180 ms, cubic-bezier(.22,1,.36,1) | same | popovers, dropdowns, nav collapse |

All 187 tokens are in design-tokens.json (W3C design-tokens format; light value in `$value`, both themes in `$extensions.modes`, evidence in `$extensions.source`).

## Read these first

1. README.md (this page)
2. design-tokens.json
3. scales.md
4. layout.md
5. components/post-card.md with components/_sheets/post-card.png
6. components/nav-item.md with components/_sheets/nav-item.png
7. motion/motion.md
8. accessibility.md
9. pages/home-popular--1440--light.webp and pages/home-popular--390--dark.webp
10. gaps.md

## File map

The top level holds the synthesis: this README, design-tokens.json (curated tokens), tokens-raw.json (every CSS custom property per theme scope, @font-face families and weights, every @media query), scales.md (frequency inventories, inferred scales, contrast), layout.md (grid per viewport, fixed and sticky elements, scroll behaviour, diagrams), icons.md (icon style, described only), accessibility.md, gaps.md, verification.md (independent re-measurement), research-notes.md (working notes and hypotheses), research-state.json (every page, component state and motion item with its status) and INDEX.md (every file).

components/ has one document per component, covering anatomy, the state coverage table and generated measurements. Next to each document is a folder of state crops named `<state>--<theme>--<target>.webp`, and components/_sheets/ holds one contact sheet per component. motion/ has motion.md (the catalogue), clips/*.webm (≤10 s each) and strips/*.webp (eight key frames each, with frame times). pages/ has full-page screenshots named `<page>--<viewport>--<theme>.webp` (longest side ≤1920 px, WebP q85), and pages/segments/ has the first two viewport-sized tiles of each at native scale for close reading. raw/ holds the machine-readable evidence (per-capture inventories, layout boxes, component records, motion samples, icon attributes, accessibility survey). scripts/ is the Playwright and Python toolkit that produced all of it; it can re-run any part (see the header comment in each script).

Screenshots, crops, clips and sheets are for internal reference only. They are not committed to the public repository (see .gitignore) and travel in the hand-over zip.
