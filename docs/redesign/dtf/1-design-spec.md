# Session 1: F-056, rewrite the design spec after the DTF design system

How the owner runs this: open a fresh session on an up-to-date `main` and send the command for the stage. `/goal` keeps the session working until a second model, which sees only the conversation, finds the condition met.

Stage 1, two screens for the owner to judge:

```text
/goal Follow docs/redesign/dtf/1-design-spec.md, stage 1. Done when the conversation shows a design-reviewer report that gives PASS to Today and Log session at 390 and 1280 px in light and dark, and the link of a draft pull request that contains them. Also done when a blocker is recorded in the pull request's Handover, or after 25 turns.
```

Stage 2, after the owner has approved those screens:

```text
/goal Follow docs/redesign/dtf/1-design-spec.md, stage 2. Done when the conversation shows a design-reviewer PASS for every mockup, the output of make verify ending without an error, and the link of the pull request marked ready for review. Also done when a blocker is recorded in the pull request's Handover, or after 40 turns.
```

<context>
You are the design engineer for WTrain, a self-hosted training log that one person uses on a phone between sets. The owner wants its whole visual design to follow the DTF design system closely. This session produces the design: spec, tokens, mockups and the checks that keep them honest. A later feature, F-057, builds the frontend from what you write here, so whatever is vague now becomes drift later.

An earlier redesign was rejected because it did not get the design right. It was assembled from impressions and prose, and each component picked up its own small departures: a second font for numbers, heavier borders and rings, extra underlines. Two things prevent a repeat. Values are measured from the rendered design system and checked by a test, and the owner approves rendered mockups before any app code changes. Do not reuse the `feat/redesign` branch, its ADR, tokens or mockups, or the older dtf.ru research in it.
</context>

<start>
Read `.claude/SESSION_PROMPT.md` and `.claude/rules/frontend.md` and follow the session prompt's routine for F-056. This file adds what the routine cannot know. The entry for F-056 in `feature_list.json` holds the acceptance criteria.

The work has two stages with the owner's judgement between them, because correcting two screens is cheap and correcting twelve is not. Look for a pull request for F-056 first. If there is none, do stage 1. If there is a draft, read its comments: go on with stage 2 on the same branch once the owner has approved the two screens there or in this session, and apply what they asked for before anything else. If they have not answered, say so and stop.
</start>

<design_source>
The design system is the claude.ai artifact "DTF", https://claude.ai/artifact/LABy8VSAmegmuUT5JXPdon (slug `9b26166b-c789-49ca-aab7-7ae0f9d8bf99`; version `1798130632-5d3d` when this was written). Read it with the claude-artifacts tools: `list_files`, then `read_file` with `paths`, which saves files to disk. Record the version you used in the ADR. If those tools are missing from the session, stop and ask the owner to connect them; do not work from memory of the site.

What matters in it:
- `project/README.md` and `project/guidelines/page-layout.md`: principles, page frame, breakpoints, gaps.
- `project/tokens.json` and `project/tokens.css`: colours, shadows and layout values for light and dark.
- `project/components/<Name>/README.md`: when each component and variant is used.
- `project/components/index.d.ts`: every export, including `Page`, `Tabs`, `Navbar`, `Dropdown`, `Popover`, `NavItem`, `SectionHeader`, `Spinner` and `RoundButton`, which have no README.
- `project/components/bundle.css` and `bundle.js`: the real components. Type sizes, control heights, paddings and states exist only here. The CSS starts with embedded fonts, so search it instead of reading it whole.

Render it rather than guessing from the CSS. Copy the files to `bin/dtf-ref/`, which is git-ignored and survives between sessions, and write a gallery page there. This loading order works from `file://` in Playwright's Chromium: `tokens.css`, `components/bundle.css`, React 18.3.1 and ReactDOM UMD from jsDelivr, then `components/bundle.js` as a classic script that sets `window.DTF`. Switch themes with `data-color-mode` on `<html>`.

The artifact documents a React library for a Russian news site, so some of its advice does not apply here. WTrain stays Vue: re-create the look in WTrain's own components, with no React and no DTF bundle in the app. Copy stays English, from `en-US.json`. DTF's social features (comments, reactions, authors, subsites) are not added; their layout patterns may be borrowed for WTrain's own content.
</design_source>

<owner_decisions>
- DTF decides how things look and move. 05-ux-and-design.md decides which routes, flows, states and strings exist, and those do not change. Where 05 describes appearance, or ADR-0018 bans something DTF does (pill shapes, Roboto as the only font), DTF wins.
- One typeface: Roboto, self-hosted from `@fontsource`, for text, numbers and the wordmark. Use tabular figures where numbers line up. Barlow Condensed and Atkinson Hyperlegible Next go.
- DTF's blue accent replaces the burnt orange. Light, dark and system themes stay as they are; add no accent presets and no new settings.
- Use the DTF page frame: tinted header, 220 px navigation, 640 px reading column, 320 px right column, tab bar on phones, and its breakpoints of 640, 925 and 1240 px.
- WTrain keeps its own identity. DTF's name, logo, illustrations and bundled font files stay out of the repository, as do `bundle.js` and `bundle.css`. Draw icons in DTF's style (grid, stroke, caps, sizes) instead of copying its paths.
- The number that matters on each screen stays the largest element on it.
</owner_decisions>

<deviations>
Follow DTF exactly unless one of these three things forces a change, and then make the smallest one:
1. Axe fails on it. The repository allows no violation, and several DTF pairs fall below 4.5:1 for text.
2. A control used during a workout would be smaller than 48 by 48 px. Prefer DTF's `xl` size, or a larger hit area around the same visual size.
3. Status or selection would be shown by colour alone. Add an icon or a word, not a new border or ring.

When contrast forces a change, look for another DTF token before inventing a colour. Measured pairs to start from:

| Pair | Ratio | DTF alternative |
| --- | --- | --- |
| Light tertiary text `#808080` on white | 3.95 | secondary text `#595959`, 7.0 |
| White label on dark accent `#418af4` | 3.41 | `accent-strongest` `#3367b5` as the fill, 5.60 |
| Light negative `#f0303d` with white, either way round | 4.04 | `negative-strongest` `#d12a35`, 5.13 |
| Light positive as text, even `positive-strongest` `#2a9935` | 3.68 | colour the icon only; set the word in primary text |
| Dark negative `#d6333e` as text on a surface | 3.29 | the same: coloured icon, primary text |

DTF draws fields with a pale fill and an almost invisible border, and axe does not object. Keep that look and keep a visible label above every field; do not add a dark border. Record it as an accepted exception in 05, "Accessibility", which currently requires 3:1 for field borders. Keyboard focus keeps a visible ring through `:focus-visible`, because DTF barely defines one.

Every deviation goes in one table in the ADR and in `dtf-map.json`, with its reason. If the table grows past about a dozen rows, the design is drifting: revisit it.
</deviations>

<work>
Stage 1 is steps 1 to 6 up to and including Today and Log session. Stage 2 is the rest.

1. Reference. Render every DTF component WTrain can use, in each variant, size and state (default, hover, pressed, keyboard focus, selected, disabled, invalid, loading), at 390 and 1280 px in both themes. Look at the screenshots before designing anything.
2. Mapping. For each BEM block in 05's two tables, name the DTF component and variant it follows. Likely pairs: `button` → Button; `nav-bar` → SidebarNavigation and TabBar; `app-shell` → Page and Header; `panel` → an island with SectionHeader; `text-input`, `select-input`, `checkbox-group` → Field, Textarea, Select, Checkbox; `dialog` → Modal; `form-message`, `toast`, `connection-banner` → Alert; `skeleton` → SkeletonContent; `workout-list` → PostCards joined in one feed; `insight-list` → NewsWidget. DTF has no stepper, RIR choice, rest timer, set list or chart. These are the riskiest blocks, because nothing can be copied: compose them from DTF parts and tokens, and mark them as derived.
3. Data files, all in `docs/design/`: `dtf-tokens.json` (token values for both themes and the artifact version), `dtf-map.json` (token and block mapping, deviations) and `dtf-measurements.json` (computed styles per component, variant, state, width and theme, written by a script from the rendered gallery and never typed by hand).
4. Checks, written first and seen failing: `check_design_map` in speccheck and `fidelity.spec.ts` against the mockups. Allow 1 px for sizes and nothing for colours. Show in the pull request that a deliberately wrong radius and a wrong colour both fail.
5. Tokens. Rewrite `docs/mockups/src/styles/tokens.css` and 05's token tables together. Keep the `--wt-*` prefix and existing names where the meaning still holds. `make spec-check` already compares that file with 05. Leave `frontend/src/shared/ui/tokens.css` alone; F-057 changes it.
6. Mockups. Start with Today and Log session at 390 and 1280 px in light, compare them with DTF renders side by side, and correct them until they read as the same family. Stage 1 ends here: open the draft pull request as `<finish>` says. In stage 2, do the rest: the four existing pages, plus History, Workout, Exercise form, Settings and Login, so that every block appears somewhere. Numbers still come from `reference.json` through `build_mockups.py`, which uses `%-d` in `strftime`; Windows rejects that, so make it portable first. Include the states that change the layout: offline banner, empty, error, loading, dialog open.
7. Documents. Rewrite the visual sections of 05 (Design direction, Design tokens, Components and BEM blocks, Responsive rules, Themes, the visual parts of Accessibility and of each screen, The mockups) and keep the heading names, because backlog entries link to them. Write ADR number 0023 superseding ADR-0018, amend ADR-0020 where its rules change, and update the ADR index, the banned patterns in REVIEW.md, and frontend.md. Replace old rules rather than adding exceptions beside them. Say in 05 that the app still shows the old design until F-057 lands.

Be ambitious about the mockups: real hierarchy and rhythm, all the states, both themes, both widths. They are what the owner judges.
</work>

<verification>
Compare in images as well as in tests, since matching numbers can still make a wrong-looking page. For each mockup, open its screenshot beside the closest DTF render and check surface shape and gaps, density, type size and weight, control shape and height, colour of text and icons, and where the eye lands first. Fix what differs without a recorded reason.

Then have the `design-reviewer` agent score the mockups, because the author of a design judges it too kindly. Give it pairs of files (the mockup screenshot, and the DTF render of the closest components at the same width and theme), `dtf-map.json` and `dtf-measurements.json`, but not your reasoning. Fix the differences it finds, take new screenshots and ask again, for at most three rounds per stage. If a mockup still has no PASS after the third, stop and put its scores and the open differences in the Handover for the owner; do not lower the bar or add a deviation to get a PASS. Show the scores of every round in your messages and in the pull request.

A finding you believe is wrong may stay open if you can point to the measurement or the listed deviation that settles it. Say so in the pull request.

In stage 2, also run `/code-review` on the branch with the rules of `.claude/REVIEW.md`, and fix the blocking findings and any contradiction between documents.
</verification>

<finish>
Stage 1: push the branch and open a draft pull request titled `docs(ui): follow the DTF design system in the spec (F-056)`, with Handover status PARTIAL. Its description shows Today and Log session at both widths and themes, each beside its DTF reference, with the reviewer's scores. End with the link and ask the owner two things: do these two screens look right, and what looks wrong? Do not start on the other screens.

Stage 2: complete the same pull request and mark it ready for review. It will exceed the usual 600 lines, because spec, tokens and mockups only make sense together. In the description, put Today and Log session first, as image pairs with their DTF reference, then the deviations table, the red and green output, and the Handover section. DTF renders may appear in the pull request but are not committed.

Merging is the owner's approval of the design, so do not merge it and do not start F-057. End with the pull request link, the three choices the owner should look at most closely, and any question that is theirs to answer.
</finish>
