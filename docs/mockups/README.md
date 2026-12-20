# WTrain v2 mockups

Static pages for visual direction v2 (ADR-0023), drawn from the same BEM blocks the app uses. They are references for layout, hierarchy and copy; where they and 05-ux-and-design.md disagree, 05 wins and the mockup is fixed.

- `index.html` links every page and its screenshot.
- `pages/3a-*` are the lo-fi wireframes of the 13 routes at 390 and 1280 px.
- `pages/3b-*` are the three directions drawn for Today and Log (A, the feed, was chosen).
- `pages/3c-*` are the hi-fi routes at 390 and 1280 px in light and dark: Today, Log session (and offline), Exercise progress, History, Workout (summary, edit, delete dialog), then Login, Setup, Exercises, New and Edit exercise, Settings, Security, Data and Not found.
- `pages/4-*` are every remaining state of `wtrain/coverage.json`, at 390 px light.
- `screenshots/` has one PNG per page, full length. Phone pages pin their floating bars (tab bar, action bar, rest timer, dialogs) to the bottom of the full-length frame.
- `styles/design-system.css` is the design system's plain-CSS token export with six `data-theme` values (light, dark, contrast-light, contrast-dark, ember-light, ember-dark). The app instead uses `frontend/src/shared/ui/tokens.css` with `data-theme` and `data-accent`, generated from the same `tokens.json`; `make spec-check` reads the app file.
- `styles/type.css` holds the `--type-*` shorthands; `styles/blocks/` has one file per BEM block (a few files hold two or three small blocks: `stat.css` has `stat` and `stat-grid`, `charts.css` has `week-bars` and `chart`, `forms.css` the form blocks, `states.css` `skeleton`, `error-state` and `empty-state`, `workout.css` `workout-sets` and `session-summary`). When a component is restyled, its block's rules here are the starting point for its `<style scoped>` block, rewritten with `@apply` and token utilities (ADR-0020 as amended by ADR-0023).
- `fonts/` holds the six woff2 files and their SIL Open Font License texts.
- `generator/` holds the Python that writes the pages (`build.py` reads `screens.py` and `directions.py`; `copycheck.py` checks every visible string against `en-US.json`). The sample data is typed into `screens.py`; unlike the v1 mockups it is not read from `reference.json`.

The interactive first-workout flow and the canvas with every board side by side are on the design canvas "WTrain redesign screens" (ADR-0023).
