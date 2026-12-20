# ADR-0023: Visual direction v2: islands, pills and one accent, measured from dtf.ru

Status: Accepted. Date: 2026-12-20. Supersedes ADR-0018. Amends ADR-0020 (container queries, motion and token declarations; see "Changes to ADR-0020").

Summary: The interface takes dtf.ru's measured design language — one 640 px reading column, white islands on a grey canvas, pill controls, near-monochrome colour with one accent, almost no motion — and keeps WTrain's own requirements where dtf falls short: 48 px workout targets, 4.5:1 text and 3:1 controls in every theme and preset, a visible focus ring, an unambiguous numeric face and reduced motion. Roboto sets text, Atkinson Hyperlegible Next 700 sets numbers, Barlow Condensed sets only the wordmark. Three accent presets (Classic, Contrast, Ember) are stored in the profile beside the theme.
Read this when: you design a new screen, add a colour, font or radius, restyle a component, or review a UI change for the excluded patterns.

## Context

ADR-0018 gave WTrain a plain, high-contrast look with a burnt-orange accent, Barlow Condensed titles, 4–10 px radii and no pills. The owner asked for a redesign that follows dtf.ru's design language as measured in the dtf-research capture (`wtrain-design-capture.zip`, `dtf-research/`: design-tokens.json, tokens-raw.json, scales.md, layout.md, motion/motion.md, icons.md, accessibility.md and the component notes), keeping WTrain's own wordmark, drawing WTrain's own icons, and taking none of dtf's name, logo, icon geometry, illustrations, emoji or content. 05-ux-and-design.md keeps deciding what exists, what it says and how it behaves; the current token and BEM names keep deciding naming.

The research shows a reading-first site: a 1280 px frame of 220 px nav, 640 px column and 320 px rail; islands of #FFFFFF on #F2F2F2 at a 24 px radius separated by 8 px; Roboto 400/500 at 13–22 px with hierarchy by weight and colour; pills for every control; one blue accent; shadows only on floating things; motion limited to popovers, dialogs and a tab-bar bounce. It also shows where it fails WTrain's bar: a 1.09:1 field boundary, a 1 px browser focus ring, 3.41:1 white on its dark accent, status colours at 1.9–4.0:1, 28–42 px controls, a colour-only active tab, a skeleton that pulses under reduced motion, and a zero that cannot be told from an O at arm's length.

## Decision

Follow the research's measurements for colour, type, space, shape, elevation, layout and motion, and record every deviation:

| Value | dtf measured | WTrain v2 | Why |
| --- | --- | --- | --- |
| Hero number | largest text 22 px | `num-hero` 56/60, `num-stat` 28/32 | One hero number per screen must be the largest element |
| Number face | Roboto | Atkinson Hyperlegible Next 700, tabular | Roboto's zero fails the arm's-length "10" test |
| Workout controls | chips 28, buttons 34–42 px | 48 px pills and segments | 48 px targets during a workout |
| Field boundary | #F5F5F5 fill, 1.09:1 | 1 px `wt-control` border, ≥ 3:1 | WCAG 1.4.11 |
| Field focus | 1 px accent border and 3 px halo | the same plus a 1 px inset accent line; Ember's light halo uses its own wash | 2 px focus indicator; a blue halo clashes with Ember |
| Focus ring, other controls | browser default, 1 px | 2 px accent, 2 px offset | WCAG 2.4.7, 2.4.13 |
| Radio control | 3 % black border, 32 px rows | `wt-control` border, 44 px rows | 3:1 boundary; 44 px targets |
| Danger hover | not measured | steps to `wt-negative-strong` | the accent's own pattern |
| Dark primary label | white on #418AF4, 3.41:1 | `wt-accent-ink` #161617, 5.3:1 | WCAG 1.4.3 |
| Dark pressed accent | #3367B5 | #4D8CE9 | #3367B5 fails with the dark label |
| Status colours | #30B03D, #F0303D, #FFA800 | moved along their hue to 4.5:1 | WCAG 1.4.3 |
| Tab bar active | #19A3FF icon (2.72:1), colour only | `wt-accent` icon plus a 3 × 28 px accent underline | 3:1, and not by colour alone |
| Stepper | not measured | 48 px tall buttons filling the width beside the value | 48 px workout targets |
| Selected option | grey row, same as hover | wash, 2 px accent ring and a check | not by colour alone |
| Skeleton pulse | continues under reduced motion | stops | WCAG 2.3.3 |
| Header | 102 px on phones with a promo strip | 60 px | WTrain has no promo |
| Ember preset | not measured | header #FFE4D9 / #2B2726, light halo #FBE9E1, derived | third preset, WTrain's own orange |

Colour: `wt-bg` #F2F2F2 / #161617, `wt-surface` #FFFFFF / #232324, two text greys per theme, one accent per preset that marks everything interactive and nothing else. Status colours only with an icon or a word. Presets: Classic (dtf's blue, the default), Contrast (the same blue, a neutral header) and Ember (WTrain's orange), each in light and dark, stored in the profile as `accent` and applied as `data-accent` on `<html>`.

Type: Roboto 400/500/700 for all text, no letter-spacing, the largest text style 22 px; Atkinson Hyperlegible Next 700 with tabular figures for every number read at arm's length; Barlow Condensed 600 for the wordmark and the app icon only. All self-hosted from `@fontsource` under the SIL Open Font License.

Shape and elevation: islands at a 24 px radius (superellipse where supported), edge to edge under 640 px; every control a pill; islands flat; `shadow-raised` for secondary buttons and the selected segment; `shadow-floating` and frosted glass only for the tab bar, the action pill, the rest timer, popovers, toasts and dialogs.

Layout: one 640 px reading column at every width, a 220 px nav from 925 px, a 320 px rail from 1240 px; under 925 px a floating glass tab bar, icon only. Breakpoints 640, 925 and 1240 px, applied as container queries on the shell. No dashboard grids.

Motion: hover and press are instant; popovers 180 ms, dialogs 200 ms, the tab-bar bounce 300 ms, skeleton pulse and spinners; every one removed under `prefers-reduced-motion`.

Icons: WTrain's own 27-icon outline set on a 24 px grid, round caps and joins, monochrome in `currentColor`.

Excluded, and blocking in REVIEW.md: purple or multi-stop gradient accents; cream, beige or off-white page backgrounds; Inter, or a system font standing in for Roboto; shadows on cards or panels; numbered "01 / 02" labels; monospace or italic text as an accent; card-in-card nesting; coloured side stripes; dense dashboard grids. ADR-0018's ban on pill shapes is lifted: the pill is now the control shape.

The tokens, blocks and rules are in 05-ux-and-design.md. The design system "WTrain v2" (`https://claude.ai/artifact/P9o9TDGGkB6Dcb7UCzJsNZ`) draws every block in every state and theme and exports the tokens in W3C Design Tokens format; the design canvas "WTrain redesign screens" (`https://claude.ai/artifact/EhBuN4zauc1LyxPKzT2opC`) holds the wireframes, the three directions considered for Today and Log, every route at 390 and 1280 px in both themes, every coverage state, and the clickable first-workout flow.

## Changes to ADR-0020

The component rules of ADR-0020 stand, with four amendments:

- Responsive rules are container queries on the shell: `@container shell (width < 640px|925px|1240px)`, with exactly those widths. `@media` is for `prefers-reduced-motion` only. `AppShell.vue` declares `container: shell / inline-size`. Container queries cannot read custom properties, so the widths are written literally and `check-styles.mjs` compares them with `--bp-*` in tokens.css.
- Every animation or transition in a style block has a `@media (prefers-reduced-motion: reduce)` rule in the same block that removes it, and is timed with `var(--duration-*)` and `var(--easing-*)`.
- Plain declarations may use `var(--…)` tokens that have no Tailwind namespace (`--size-*`, `--layout-*`, `--duration-*`, `--opacity-*`, `--blur-*`, `--border-*`, `--z-*`, `--wt-glass*`, `--wt-focus-halo`) for properties Tailwind has no utility for or where the utility would need an arbitrary value: hit-area insets, glass, `backdrop-filter`, `corner-shape`, `container`, transitions.
- `rounded-full` is allowed again (`--radius-pill`); arbitrary values stay banned.

## Alternatives considered

Keeping ADR-0018 and only retuning colours was rejected: the owner asked for dtf's language, and islands and pills are most of it. Taking dtf's values verbatim was rejected because of the failures listed above. Roboto for numbers too was rejected for the zero. A single accent with no presets was rejected by the owner (decision 2). An icon-and-label tab bar was rejected by the owner (decision 4) in favour of dtf's icon-only bar with a second cue. Two other directions for Today and Log were drawn and set aside: a denser list that shrinks the hero target, and a focus layout that hides What changed and the per-week chart behind links.

## Consequences

Three font families instead of two, six files of about 115 KB in all (Latin subsets), cached by the service worker. Every component's style block is rewritten; markup changes are listed per block in 05's "Changes" column. The profile gains `accent` (a migration, the API, the registry and `useAccent`), and en-US.json gains four keys (`theme.accent_legend`, `theme.accent_classic`, `theme.accent_contrast`, `theme.accent_ember`). The contrast test covers 288 pairs across six theme and preset combinations, and Storybook runs each story in both themes and each preset. `make spec-check` reads the preset table as well as the colour table. The static mockups are regenerated from the v2 markup.

## Sources checked

The dtf-research capture listed above; Fontsource packages @fontsource/roboto, @fontsource/atkinson-hyperlegible-next and @fontsource/barlow-condensed (SIL Open Font License 1.1); WCAG 2.2 success criteria 1.4.3, 1.4.10, 1.4.11, 2.3.3, 2.4.7, 2.4.13 and 2.5.8; MDN on CSS container queries and `corner-shape`.
