# Prompt 2 — WTrain redesign (Claude Design)

Before pasting: import the GitHub repo spushjo/WTrain into the project and upload wtrain-design-capture.zip (dtf-research/ + wtrain/).

<inputs>
1. GitHub repo spushjo/WTrain.
   - Behaviour, states, copy, flows and accessibility: docs/spec/05-ux-and-design.md and 00-product.md.
   - Current names and structure: frontend/src/shared/ui/tokens.css, the two BEM block tables in 05, and frontend/src/**/*.stories.ts.
   - Current visual direction, which this redesign replaces: ADR-0018 and docs/mockups/.
2. dtf-research/ (uploaded). A measured reverse-engineering of dtf.ru: README.md, design-tokens.json (DTCG), scales.md, layout.md, components/, icons.md, motion/, accessibility.md and page screenshots. Start with the README's "read these first" list.
3. wtrain/ (uploaded). The current app: coverage.json (every route × state from 05), screenshots of every route, state, viewport and theme, every Storybook story, current-tokens.json and components.md. Start with INDEX.md's "read these first" list.
</inputs>

<product>
WTrain is a self-hosted training log for one person. The owner logs workouts set by set from a phone between sets, often with sweaty hands and no signal, and reviews progress on a phone or a desktop. Stack: Vue 3; Tailwind 4 through @apply inside scoped BEM components; Reka UI; Storybook; Playwright. UI copy is English from en-US.json. The product has no social layer (no other people, comments, follows or reactions), so dtf's social components become patterns for WTrain's own content rather than features to add.
</product>

<goal>
A full redesign of WTrain's visual system (layout, color, type, shape, components, density, interaction and motion) that closely follows dtf.ru's design language as measured in dtf-research/. Someone who knows dtf should recognise the family at a glance; someone logging a set between pull-ups should find it as fast and legible as today, or more so.

The current visual rules (ADR-0018, the visual sections of 05, tokens.css values, and the style rules in check-styles.mjs and Stylelint) are replaced rather than preserved. Where they conflict with the new design, the new design wins, and rewriting those documents is part of the deliverable. Pill buttons and chips, larger radii and dtf's accent color are therefore intended outcomes, not violations.
</goal>

<visual_source_of_truth>
dtf-research/ decides how things look and move, using its measured values. 05-ux-and-design.md decides what exists, what it says and how it behaves. The current token and BEM names decide what things are called, unless a rename is clearly better (then mark it). Keep WTrain's own wordmark. Draw an icon set of our own that matches dtf's measured icon style, so the result is a family resemblance rather than a copy of DTF's identity; DTF's name, logo, icon paths, illustrations, emoji artwork and content stay out.

Your main risk is drifting from the measured reference back toward common defaults. Specifically, avoid:
- Inter or a system font as a fallback when the measured family is available;
- purple, blue-purple or multi-stop gradient accents;
- cream or off-white page backgrounds;
- shadows on cards (dtf separates cards with the canvas);
- numbered "01 / 02" section labels;
- monospace or italic accent labels;
- card-in-card nesting;
- colored side stripes;
- dense dashboard grids where dtf uses a single readable column.

When you find yourself choosing a value that isn't in design-tokens.json or scales.md, use the nearest measured value, or record the deviation and its reason.
</visual_source_of_truth>

<mapping>
- App shell: tinted header with the wordmark; dtf-style left nav (Today, History, Exercises, Settings); a right rail where dtf has one, using its measured column widths and breakpoints (change WTrain's breakpoints to fit); the floating blurred pill bottom bar on phones.
- Today: a feed. The next-session hero is the lead card, and its hero number stays the largest element on the screen. "What changed" becomes a headline-list card. "Since last trained" and "Workouts per week" are rail widgets on desktop and cards on phone. The first-run checklist is a card.
- History: a dtf-style feed grouped by month, with a sticky month header. Each workout is a card: date and time as the author line, exercises as the title, a set summary and a meta footer.
- Exercise progress: article-page layout with the chart as hero media, stats, the trend note and a sticky action pill.
- Log session: a focused layout without nav, with a floating pill action bar on phones. RIR, side, exercise and units become chip rows; set list, stepper and rest timer use the new language.
- Badges ("next", "New best", "First session", trend reliability) become dtf chips.
- Settings: dtf's appearance pattern, with theme radios and accent-theme preview tiles (3 presets).
- Login and setup: a centred card.
</mapping>

<functional_requirements>
These come from how WTrain is used rather than from the old style, so they carry over:
- Touch targets are at least 48×48 px for anything used during a workout and 44 elsewhere, because the owner taps between sets with tired, sweaty hands.
- Text meets WCAG AA (4.5:1) and control borders and focus meet 3:1, in both themes and every accent preset. Where dtf-research/accessibility.md shows dtf falling short, do better.
- Status colours always come with an icon or a word.
- Each screen has one hero number, and it is the largest element.
- Numbers use a face with unambiguous digits and tabular figures, because "10" is read from arm's length. If dtf's font fails that test, pair it with a numeric face and say why.
- Every state in wtrain/coverage.json is drawn: skeleton after 300 ms, error with "Try again", offline with and without cache, offline / syncing / failed / signed-out banners, first run, empty states.
- Every animation has a prefers-reduced-motion fallback.
- Nothing scrolls horizontally at 320 px.
- Copy matches en-US.json exactly where the spec defines it.
</functional_requirements>

<review_rubric>
An independent reviewer will score each checkpoint against this rubric by comparing your output with dtf-research/ and wtrain/coverage.json. Aim at it directly.
- Reference fidelity (weight 3): tokens match measured values (colors exact or within ΔE 2; radii and spacing on the measured scales; type within 1 px); side by side with dtf-research/pages/, the density, rhythm, shapes and motion read as one family.
- Spec coverage (weight 2, pass/fail): every coverage.json entry is drawn, and copy matches en-US.json.
- Function and accessibility (weight 2, pass/fail): every functional requirement above holds.
- System consistency (weight 2): every value is a token; components are reused rather than restyled per screen.
- Identity boundary (pass/fail): nothing of DTF's own identity is present.
- Craft (weight 1): hierarchy, alignment and rhythm hold up under close inspection at both widths.
</review_rubric>

<workflow>
Stop at each checkpoint and wait for my reply. I'll send structural feedback in chat, and small component fixes as inline comments. Before any substantial revision, save the current version so we can return to it.

Phase 1 — Audit (no visuals). Produce:
- a map from each WTrain BEM block to the dtf component it takes after, citing the dtf-research file;
- the list of spec sections, ADRs and lint rules the redesign replaces;
- every route × state from coverage.json, with a note where the dtf mapping is unclear;
- up to 5 questions whose answers would change the design.
Checkpoint.

Phase 2 — Design system. Build it as a design system so every later design inherits it. Include:
- tokens derived from design-tokens.json for light, dark and 3 accent presets, keeping --wt-* names where the meaning holds and marking new, renamed and removed ones;
- type, spacing, radius, elevation and breakpoints;
- icon rules;
- motion tokens from motion/motion.md;
- every component in 05's block tables, with all states (default, hover, pressed, focus-visible, selected, disabled, busy, loading, empty, error).
Show it on one overview page with the dtf-research source beside each token group, and export the tokens as DTCG JSON. Checkpoint.

Phase 3 — Screens.
- 3a: low-fidelity wireframes of all 13 routes at 390 and 1280, to settle structure cheaply before detail. Checkpoint.
- 3b: for Today and Log session, three high-fidelity directions side by side, all within dtf's language but varying density and hierarchy, so I can pick one or remix them ("B with C's hero"). Checkpoint.
- 3c: high fidelity for every route, in this order: Today, Log session (with offline), Exercise progress, History, Workout (summary, edit, delete dialog), then the rest. Each at 390 and 1280, light and dark. Use only system components; when one is missing, add it to the system first and tell me. Checkpoint after each group.

Phase 4 — States and prototype. Draw every remaining coverage.json state. Build a clickable flow: first run → add exercise → start → log 3 sets offline → reconnect and sync → finish → summary, using the motion tokens. Checkpoint.

Phase 5 — Spec rewrite and handoff. Write, as ready-to-commit markdown:
- the rewritten sections of 05-ux-and-design.md (Design direction, Design tokens, Components and BEM blocks, Responsive rules, Themes, plus the Accessibility updates);
- ADR-0023 "Visual direction v2", superseding ADR-0018, with a note for ADR-0020 if the component rules change;
- the new rules for check-styles.mjs and Stylelint;
- a changelog against the old spec.
Then write handoff notes for Claude Code: replace tokens.css and the docs/mockups sources and screenshots; restyle each component's scoped block; update stories per state; update REVIEW.md's banned-pattern list and spec-check; run make verify, including the Storybook axe tests and the a11y Playwright project.

At each checkpoint, report in up to 5 lines: what's new, which values deviate from dtf-research and why, and what you're unsure about.
</workflow>

Begin with Phase 1.
