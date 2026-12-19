# Prompt 1B — WTrain current-state capture (Claude Code, fresh session, /effort high)

<context>
We are redesigning WTrain's whole visual system after the design language of dtf.ru. The designer (Claude Design) will read this repository, but it cannot run the app, Storybook or Playwright. docs/mockups only draws 4 screens, while docs/spec/05-ux-and-design.md defines 13 routes, each with several states. Your job is to make every screen and state visible to the designer as images, together with a machine-readable map of what exists. That map is also what an independent reviewer will use later to check that the redesign covers everything.
</context>

<deliverable>
A folder design-capture/wtrain/ containing:

- coverage.json: one entry per route × state taken from 05-ux-and-design.md (route name, state, the 05 section that defines it, the en-US.json keys shown, files captured, and status captured / not-reproducible with a reason).
- screens/: full-page screenshots named <route>--<state>--<viewport>--<theme>.webp, at 1280×800 and on Pixel 7, in light and dark.
- storybook/: every story in light and dark, named <story-id>--<theme>.webp, plus one contact sheet per component (storybook/_sheets/).
- current-tokens.json: today's tokens from frontend/src/shared/ui/tokens.css in W3C Design Tokens (DTCG) format, light and dark, so the designer can map old names onto new values.
- components.md: each BEM block from 05's two block tables, with its Storybook stories, the screens it appears on and a contact-sheet link.
- source/: copies of tokens.css, docs/spec/05-ux-and-design.md, docs/spec/00-product.md, docs/adr/0018-visual-direction.md, docs/adr/0020-component-scoped-styles.md, internal/i18n/translation/en-US.json and docs/mockups/screenshots/.
- INDEX.md: every file, and a "read these first" list of at most 10 files for the designer.

The capture is done when every coverage.json entry is captured or marked not-reproducible with a reason, every story is captured, and the folder is at most about 100 MB.
</deliverable>

<how_to_work>
- Leave the application, its tests and its specs unchanged. Put scripts in design-capture/wtrain/scripts/ and don't commit anything, because this is throwaway tooling for the redesign.
- Setup: make deps; (cd frontend && npx playwright install chromium); make build; make build-storybook.
- Storybook: read storybook-static/index.json for the full list of stories, and toggle data-theme on <html> for light and dark.
- App: reuse frontend/e2e/support/server.ts and seed.ts to start a fresh binary seeded with tests/testdata/history/history.json, and sign in as the generated owner. Use an empty database for the first-run states. Use context.setOffline and request interception to reach the offline, syncing, failed and signed-out banners, the error states and the loading skeletons. Pin the clock the way the e2e specs do, so dates match the spec's examples.
- Build coverage.json from 05 before capturing anything, then work through it, updating each entry's status as you go. If your context is compacted, resume from coverage.json.
- Independent groups of routes can go to subagents. Each writes only to its own files and returns a short summary.
- When you finish, have a fresh subagent open 10 random coverage entries and check that each image actually shows the state it claims. Record the result in verification.md.
- In your final message, give the counts from coverage.json, the verification result, the folder size and the "read these first" list.
</how_to_work>
