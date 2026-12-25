# ADR-0018: Visual direction: a high-contrast gym tool with one accent

Status: Superseded by ADR-0023 on 2026-12-25. Date: 2026-12-13.

Summary: The interface is plain, flat and high-contrast, with one burnt-orange accent, Barlow Condensed for titles, Atkinson Hyperlegible Next for everything else, large touch targets and a short list of excluded patterns.
Read this when: you design a new screen, add a colour or font, or review a UI change for the excluded patterns.

## Context

The owner reads the screen between sets, at arm's length, with tired eyes and sometimes bright or dim light. The prompt asked for a design that avoids common generated-UI clichés: purple gradients, Inter or Roboto as the only font, cream backgrounds, pills everywhere, numbered 01/02 labels, decorative monospace and nested cards.

## Decision

Neutral grey surfaces (cool, not cream) in light and dark themes, ink text at high contrast, and one accent (`#c2410c` light, `#f06a2e` dark) reserved for the primary action and the data series. Status colours always come with an icon or a word. Barlow Condensed SemiBold for titles only; Atkinson Hyperlegible Next for body and numbers, chosen for unambiguous digits; tabular figures in tables. Radii 4, 6 and 10 px, no full pills. One level of panels, no shadows except overlays, no side stripes. Targets of at least 48 px on the Log screen. The excluded patterns above are blocking in REVIEW.md. The tokens and screens are in 05-ux-and-design.md; the mockups demonstrate them.

## Alternatives considered

A dark-only "sporty" theme was rejected for daylight readability. A system font stack was considered; Atkinson Hyperlegible Next was chosen for its digit shapes and is self-hosted, so no font request leaves the server.

## Consequences

Two font families of three weights add about 120 KB, cached by the service worker. The contrast pairs are verified by a test (F-005).

## Sources checked

Fontsource packages @fontsource/barlow-condensed and @fontsource/atkinson-hyperlegible-next 5.3.1 (SIL Open Font License 1.1); WCAG 2.2 success criteria 1.4.3, 1.4.11 and 2.5.8.
