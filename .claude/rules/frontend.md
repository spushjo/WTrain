---
paths:
  - "frontend/**"
---

# Frontend agent guide

Frontend agent guide: the short, must-follow version. Screens, copy, tokens and components are specified in `docs/spec/05-ux-and-design.md`. The folder layout and its import rules are in ADR-0019 and in 06-architecture.md, "Frontend slices", which lists every slice. The styling convention and its enforcement are in ADR-0020, and offline behaviour in ADR-0007. The look follows the DTF design system (ADR-0023); the mockups in `docs/mockups/` show it, and the app gets it in F-057. Their per-block CSS is the starting point for each component's `<style scoped>`.

## What this is

Vue 3.5 + TypeScript 6.0 (strict) + Vite 8, one single-page app built into `../internal/web/dist/` and embedded in the Go binary. Vue Router in history mode under the runtime base path, TanStack Query for server state, Pinia only for client state (outbox status, rest timer), Reka UI for accessible primitives, vue-i18n for every string, vite-plugin-pwa for the service worker. Exact versions: `docs/spec/06-architecture.md`, "Pinned versions". The `@` alias maps to `src/`.

## Layout: Feature-Sliced Design (ADR-0019)

`src/` has six layers. A module imports only from layers below its own: `app` → `pages` → `widgets` → `features` → `entities` → `shared`.

- `src/app/`: `main.ts`, `App.vue`, `router/` (route table and guard; names and paths from 05, "Information architecture"), `providers/` (TanStack Query, Pinia, vue-i18n), `styles/` (`index.css`, the only CSS entry; `fonts.css`; `base.css`), `sw/` (the service worker source, Workbox `injectManifest`).
- `src/pages/<slice>/`: one slice per route group (`login`, `today`, `log`, `exercise-progress`, …). `ui/<Name>Page.vue` is the route component. Anything only that page uses lives beside it: more components in `ui/`, state and pure logic in `model/`, its queries in `api/`.
- `src/widgets/<slice>/`: large UI blocks used by more than one page or by `app`. Only `app-shell` today.
- `src/features/<slice>/`: user actions reused across pages (`start-workout`, `pick-exercise`, `switch-theme`, `edit-profile`, `change-password`).
- `src/entities/<slice>/`: business nouns (`owner`, `exercise`, `workout`, `set`, `analytics`). Their TanStack Query hooks and writes go in `api/`, and display shared by several pages in `ui/`.
- `src/shared/`: no business meaning. `api/` holds `client.ts` (fetch wrapper, CSRF header, Zod parsing, error envelope), `outbox.ts`, `queryKeys.ts` and `generated/`, which `make gen` writes from Go (never edit it; every file says `DO NOT EDIT`). `lib/` holds pure helpers and generic composables: `basePath.ts`, `units.ts`, `format.ts`, `uuidv7.ts`, `useForm.ts`, `useOnline.ts`, `useAnnouncer.ts`. `ui/` holds the UI kit, one folder per component (`ui/button/AppButton.vue`), plus `tokens.css` and `tailwind.css`. `i18n/` holds `index.ts`, which loads `../internal/i18n/translation/en-US.json`; there is no translation file under `frontend/`.
- Segments inside a slice are named by purpose: `ui`, `model`, `api`, `lib`, `config`. Never use `components`, `composables`, `hooks`, `utils`, `helpers` or `types`.
- A component's `<Name>.stories.ts` and `<Name>.test.ts` sit beside its `.vue` file.
- `e2e/`: Playwright specs run against `bin/wtrain` (07-testing-strategy.md, "Critical end-to-end journeys").
- `tools/check-styles.mjs`: the component-style checker (ADR-0020).

"Feature" means two things here. An FSD feature slice is a user action. A backlog feature (F-NNN) is a delivery unit that usually adds code to several slices. The slice map in 06-architecture.md, "Frontend slices", says which slices each backlog feature creates.

## Rules

- Imports: never upward, never between two slices of the same layer, and from another slice only through its `index.ts` (`@/entities/exercise`, `@/shared/ui`), never a deep path. Inside a slice, use relative imports. ESLint rejects a deep path; the layer rules are yours and the reviewer's to keep.
- Pages first: code used by one page lives in that page's slice. Put code in `widgets`, `features` or `entities` only when the slice map lists it there or a second page needs it. In that case, move it in its own refactor commit and update the slice map in the same pull request.
- A component holds its own markup, logic and styles. If it renders styled markup, it has exactly one `<style scoped>` block in plain CSS that begins with `@reference "@/shared/ui/tailwind.css";` and composes token utilities with `@apply`. No other `.css` files exist besides `shared/ui/tokens.css`, `shared/ui/tailwind.css` and the three in `app/styles/`.
- BEM inside each component: the root element's class is the block (`stepper`), elements are `stepper__button` and modifiers are `stepper--compact`. Every selector starts with `.<block>`. Every class in the template belongs to this block and is defined in this file's style block. Toggle modifiers with object syntax, `:class="{ 'button--busy': busy }"`, and never build class names from strings. No utility classes in templates. No `style=` attributes, except CSS custom properties that carry data (a chart point's position).
- No `:deep()`, `:global()` or unscoped `<style>`. A parent places a child by putting its own element class on the child's tag (`<NumberStepper class="log-page__stepper" />`), and that class sets only margin, grid or flex placement, width and alignment. Change anything else through the child's props.
- When the block exists in the mockups, start the component's style block from `docs/mockups/src/styles/blocks/<block>.css` without its `@layer components` wrapper. When a token is missing, add it to `shared/ui/tokens.css` and to the table in 05 in the same commit. Never use an arbitrary value (`p-[13px]`) or a colour outside `tokens.css`. Do not add a border, ring, shadow, weight or colour the mockup does not have; a needed departure from DTF is a deviation in ADR-0023 and `docs/design/dtf-map.json` first.
- Icons come from the sprite in `shared/ui/icon/icons.svg` through `AppIcon` (05, "Icons"; F-057 adds both). Never paste an icon's paths into a template. Add a new icon to `docs/mockups/icons.svg` and `docs/design/dtf-map.json` first, then copy the sprite.
- Motion comes from 05, "Motion": its `--animate-*` tokens and durations, nothing else. Never add a delay to an action.
- Server data only through TanStack Query; invalidate the affected keys (from `shared/api/queryKeys.ts`) after a mutation. Never copy server data into Pinia. Pinia stores live in the `model` segment of the slice that owns them.
- Every API response is parsed with its generated Zod schema in `shared/api/client.ts`; a mismatch is a bug. Forms validate with the same generated schemas through `useForm` from `@/shared/lib` (ADR-0013); show server `fields[]` errors on the matching fields.
- Workout, workout-exercise and set writes go through `enqueue` from `@/shared/api` with ids from `shared/lib/uuidv7.ts`, never directly through `client.ts` (ADR-0007, ADR-0008). It is the durable IndexedDB outbox (`outbox.ts`, wrapped by the Pinia store in `useOutbox.ts`): a write is listed at once and may be answered much later, so show it from the outbox status, never by awaiting it, and never block a control on it.
- Every user-visible string is a `t()` key in `internal/i18n/translation/en-US.json`; interpolation uses `{name}`; plurals use vue-i18n's `|` form. Dates and numbers go through `shared/lib/format.ts` in the profile time zone.
- The base path is never hard-coded: use `basePath` from `shared/lib/basePath.ts` for the router, the API prefix and the service worker scope.
- Quantities arrive as integers (`load_g`, `duration_ms`, `rest_target_s`); convert only in `shared/lib/units.ts`.
- Accessibility is part of done: one `h1` per page, labelled controls, keyboard operation as 05 "Accessibility" specifies, focus moved to the `h1` on navigation, status never by colour alone, targets at least 48 px on the Log screen. Prefer Reka UI primitives for dialogs, radio groups, comboboxes and menus. Text for screen readers only goes through `VisuallyHidden` from `@/shared/ui`.
- Comments: two lines at most per block, spent on why.
- TypeScript strict; `any` is a lint error. Types come from `shared/api/generated/` or `z.infer`, never hand-written copies of API shapes.

## Tests

- No committed unit or component tests beside the code (ADR-0022); scratch tests while building are `*.scratch.test.ts`. Behaviour is proven by the Playwright journeys in `e2e/`; `npm test` runs every story in headless Chromium via `@storybook/addon-vitest`, with the a11y addon failing on any violation.
- Query by role and accessible name; assert visible text from the translation file, not class names.
- Copy that depends on data (trend sentences, insight cards, next-session targets) is asserted against `tools/reference/expected/reference.json`, never against literals you computed yourself.
- Every new component gets stories for each state (default, loading, empty, error, each modifier) in both themes.
- e2e specs use `page.getByRole`, run on the `desktop` (1280×800) and `mobile` (Pixel 7) projects, and call `checkA11y` from `e2e/support/axe.ts` after each screen.
- Wait 400 ms after switching the theme before a screenshot, or it catches a colour transition; `page.emulateMedia({ reducedMotion: "reduce" })` stops them all once F-057 has fixed `base.css` (I56-4).
- A change to how something looks is compared with its mockup by the `design-reviewer` agent (`.claude/agents/`) before the pull request.

## Commands

- `npm run dev`: Vite on :5173 proxying `/api` and `/healthz` to the Go server on :8484 (start it with `make dev` from the root).
- `npm run typecheck` (`vue-tsc --noEmit`), `npm run lint` (ESLint), `npm run lint:css` (Stylelint over `.css` and `.vue`, then `check-styles.mjs`), `npm run format` (`eslint --fix`), `npm test` (every story, with axe), `npm run build`, `npm run storybook`, `npm run build-storybook`, `npm run e2e` (needs `make build` first).
- `npx playwright install chromium` once per machine, or the Storybook and e2e projects fail.
- Node 26 (`frontend/.nvmrc`). `make gen` regenerates `src/shared/api/generated/`; never fix a type error there by editing the file.
- The binary serves the frontend embedded at build time: after a frontend change, run `make build` before checking it through the Go server.
