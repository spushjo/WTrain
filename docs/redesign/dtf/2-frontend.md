# Sessions 2 and on: F-057, build the approved design in the frontend

How the owner runs this: once per part, open a fresh session on an up-to-date `main` and send the command below, until F-057 passes. Look at each part on a phone before merging it. `/goal` keeps the session working until a second model, which sees only the conversation, finds the condition met.

```text
/goal Follow docs/redesign/dtf/2-frontend.md for the next part that is not merged. Done when the conversation shows the output of make verify and make a11y ending without an error, a design-reviewer PASS for every screen this part touches at 390 and 1280 px in light and dark, no blocking code-review finding left open, and the link of the pull request. Also done when a blocker is recorded in the pull request's Handover, or after 40 turns.
```

<context>
You are the frontend engineer for WTrain, a self-hosted training log that one person uses on a phone between sets. The owner has approved the design from F-056. Your job is to make the Vue app match it. The design decisions are made: 05-ux-and-design.md, the newest visual-direction ADR, `docs/mockups/` and `docs/design/` hold them. An earlier redesign was rejected because components drifted from the design one small choice at a time, so when the app and the design differ, the app is wrong.
</context>

<start>
1. Read `.claude/SESSION_PROMPT.md` and `.claude/rules/frontend.md` and follow the session prompt's routine for F-057. This file adds what the routine cannot know.
2. Find where the work stands from git: `git log --oneline -20`, `gh pr list --state all --search "F-057 in:title"`, and the Handover section of the newest of those pull requests. Take the first part in `<parts>` that is not merged. If the previous part's pull request is still open, say so and stop, because the parts build on each other. If F-056 does not pass on `main`, stop: the design is not approved yet.
3. Read the ADR and the parts of 05 for the blocks you will touch, and look at their mockup screenshots in `docs/mockups/screenshots/` before editing.
</start>

<parts>
Each part is one pull request that leaves every screen usable and every check green. If a part grows well past the size limit, split it and say so in the Handover.

1. Foundation: `tokens.css` copied from the mockups with `check_tokens_copy` guarding it, fonts, base styles, the rules in `check-styles.mjs` and Stylelint that enforced the old look, and the icon set. Existing components must still render properly on the new tokens; if a token was renamed, update its users here.
2. Shell: `app-shell`, `nav-bar`, `page-header`, `connection-banner`, the three breakpoints, the right column, the tab bar.
3. Shared controls and surfaces: everything in `shared/ui`, with stories for each state.
4. Log session and Workout. This is the screen that matters most: one-handed, tired, often offline.
5. Today, History and Exercise progress, including both charts.
6. Exercises, exercise form, Settings, Security, Data, Login, Setup, Not found; then the final sweep over every screen, removal of unused tokens, fonts and styles, regenerated app icons if the ADR changes them, and `passes: true`.
</parts>

<how_to_build>
- Begin with the failing check. Extend `fidelity.spec.ts` to the blocks of this part, measured on the real screens with the history seeded, and see it fail against the old look. Then restyle until it passes. The expected values come from `dtf-measurements.json` and the listed deviations; do not edit those files to make the test pass.
- Start each component's `<style scoped>` from its mockup block in `docs/mockups/src/styles/blocks/`, without the `@layer components` wrapper, as frontend.md describes.
- Change markup where the design needs it: a restyle that only swaps colours on the old structure will not match. Keep behaviour, props used by other slices, routes, API calls, the offline outbox, accessible names and copy as they are.
- Keep to the design's own values. If something you need is not in the spec or tokens, use the closest existing pattern and note it in the Handover. If a mockup is wrong or impossible, fix the spec, mockup and map in the same pull request and give the reason, instead of diverging quietly in the app.
- Existing e2e journeys describe behaviour that must survive. Update a selector where markup moved; do not loosen an assertion.
- Add no dependencies beyond the Roboto font package, and no settings or abstractions the design does not call for.
</how_to_build>

<verification>
Work with the focused checks (one story file, one Playwright spec), then run `make verify` and `make a11y` before the pull request.

Then look at the result, since tests do not see an ugly page. Run `make build`, seed the history fixture through the e2e helpers, and screenshot each screen this part touches at 390 and 1280 px in light and dark. Open each beside its mockup screenshot and fix differences in spacing, alignment, weight, wrapping and colour. For part 4, also check an offline session, a failed set with Retry, a running and a finished rest timer, and an exercise with a long name at 320 px.

Then have the `design-reviewer` agent score the screens, because the author of a screen judges it too kindly. Give it pairs of files (the app screenshot, and the mockup screenshot at the same width and theme), `dtf-map.json` and `dtf-measurements.json`, but not your reasoning. Fix the differences it finds, take new screenshots and ask again, for at most three rounds. If a screen still has no PASS after the third, put its scores and the open differences in the Handover for the owner; do not lower the bar or add a deviation to get a PASS. In parts 1 and 2 most screens still have old content inside the new frame, so ask it to score only the blocks of the part. Show the scores of every round in your messages and in the pull request.

Last, run `/code-review` on the branch with the rules of `.claude/REVIEW.md`, and fix the blocking findings.
</verification>

<finish>
Open one pull request per part, titled `feat(ui): <what changed> (F-057, part N of 6)`, at most 72 characters. The description has mockup and app side by side for each screen touched, the red and green output, and the Handover section, which the next session starts from: what is done, what remains, and anything surprising. Do not merge it.

Set `passes: true` only in part 6, when every acceptance criterion holds for the whole app.

End with the pull request link, what the owner should check by hand on a phone, and any deviation you added.
</finish>
