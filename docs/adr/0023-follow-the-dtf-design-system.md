# ADR-0023: Follow the DTF design system, measured, with listed deviations

Status: Accepted. Date: 2026-12-25. Supersedes ADR-0018.

Summary: How WTrain looks and moves comes from the DTF design system: its page frame, islands, pills, pale fields, Roboto and blue accent. Values are measured from DTF's rendered components and checked by `make spec-check` and `fidelity.spec.ts`. Every departure is a numbered deviation with a reason. WTrain keeps its own name, icons and code.
Read this when: you design or change a screen, component, token, icon, chart or animation, or you want to depart from what DTF does.

## Context

The owner wants the whole interface to follow the DTF design system closely (the claude.ai artifact "DTF"). ADR-0018 forbade several things DTF does: pill shapes, Roboto as the only font, tinted headers. An earlier redesign was rejected because it was built from impressions: each component picked up small departures, such as a second font for numbers, heavier borders and extra underlines, and nothing noticed.

## Decision

DTF decides how things look and move. 05-ux-and-design.md decides which routes, flows, states and words exist; those did not change.

- **Measured, not remembered.** `tools/dtfmeasure/measure.mjs` renders DTF's components and writes `docs/design/dtf-tokens.json` and `dtf-measurements.json`. The version used is `1798130632-5d3d`. `docs/design/dtf-map.json`, kept by hand, maps every token, icon and block to its DTF source, or says from which DTF parts a block is composed. `make spec-check` compares tokens and blocks with the map; `fidelity.spec.ts` compares the rendered mockups with the measurements, with 1 px of tolerance for sizes and none for colours.
- **One typeface.** Roboto 400, 500 and 700, self-hosted from `@fontsource`.
- **Icons** are WTrain's own drawings on DTF's grid and stroke, in one sprite, used as dtf.ru uses its sprite.
- **One chart**, after the one dtf.ru draws for post statistics: a readout above the plot instead of a floating tooltip, and no table view.
- **Motion** uses the durations and curves of dtf.ru's stylesheet, and stops under `prefers-reduced-motion`.
- **Nothing of DTF is copied into the repository**: no name, logo, illustration, font file, icon path, `bundle.js` or `bundle.css`. The app stays Vue with its own components.

DTF is followed exactly unless axe fails on it, a control used during a workout would be under 48 px, or a status would be shown by colour alone. Then the smallest change is made, with another DTF token before a new colour, and listed here and in `dtf-map.json`. D7 is the exception to that rule: it follows from what 05 says these messages do.

| Id | What | DTF | WTrain | Reason |
| --- | --- | --- | --- | --- |
| D1 | White labels on the dark theme's primary fill | `#418af4`, 3.41:1 | DTF's `accent-strongest` `#3367b5`, 5.60:1 | Contrast |
| D2 | Status words | Coloured text, 3.29:1 to 4.04:1 | The word in ink, the colour on its icon | Contrast |
| D4 | The number that matters on a screen | No type above 28 px | 48 px at weight 500, once per screen | Owner: it stays the largest element |
| D5 | Tertiary text: placeholders, field icons | `#808080`, 3.95:1 in light | DTF's secondary text | Contrast |
| D6 | Keyboard focus | No visible ring on most controls | A 2 px accent outline through `:focus-visible` | Owner: focus stays visible |
| D7 | Close button of an alert | Every alert ends in a cross or an action | No cross on banners and form messages | They show a state, such as being offline, and go when it ends; DTF's alert reports something that has just happened |
| D8 | A link in a panel header under the pointer | The accent at 72 % opacity, 3.46:1 in light and 3.08:1 in dark | DTF's `accent-strong`, 5.74:1 and 4.79:1 | Contrast; found by axe in F-057 |

D3 was withdrawn and its number is not reused. Larger hit areas around a control of DTF's size are not deviations, because nothing visible changes.

Two exceptions go the other way, and keep DTF's look where a stricter reading of WCAG would change it. Fields keep their almost invisible border (1.4.11 asks for 3:1), because each has a visible label and a clear border on hover and focus. The tab bar shows icons only, and the open one is marked by colour and glow at 2.7:1 on a light panel, because the owner asked for DTF's tab bar as it is; its links keep their names and `aria-current` for screen readers, and the page title names the page.

## Alternatives considered

Keeping ADR-0018 and borrowing parts of DTF was rejected: mixing two directions is what failed before. Using DTF's React bundle in the app was rejected because WTrain is a Vue app and the bundle carries DTF's identity. Matching by eye alone was rejected because small drifts pass unnoticed; the checks catch values, and a reviewer agent and the owner judge the whole.

## Consequences

A change to a visual value starts in `dtf-map.json` and the mockups, not in a component. A new block needs a DTF source or a list of parts. If the deviations grow past about a dozen, the design is drifting and is revisited. DTF can change without WTrain following: the measurements stay at the recorded version until someone runs the script again on purpose. The app shows the old look until F-057.

## Sources checked

The artifact's README, page-layout guideline, tokens, component READMEs, `index.d.ts` and rendered components, version `1798130632-5d3d`; dtf.ru's icon sprite, statistics chart and stylesheet, read in a browser in December 2026; WCAG 2.2 success criteria 1.4.3, 1.4.11, 2.4.7 and 2.5.8; Fontsource package @fontsource/roboto (SIL Open Font License 1.1).
