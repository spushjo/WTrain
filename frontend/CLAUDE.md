# frontend/CLAUDE.md

Frontend agent guide: the short, must-follow version. The screens, copy, tokens and blocks are specified in `docs/spec/05-ux-and-design.md`; the styling convention and its enforcement in `docs/adr/0006-styling-with-tailwind-apply-and-bem.md`; offline behaviour in ADR-0007. The mockups in `docs/mockups/` show the target look and are built with the same CSS.

## What this is

Vue 3.5 + TypeScript 6.0 (strict) + Vite 8, one single-page app built into `../internal/web/dist/` and embedded in the Go binary. Vue Router in history mode under the runtime base path, TanStack Query for server state, Pinia only for client state (outbox status, rest timer), Reka UI for accessible primitives, vue-i18n for every string, vite-plugin-pwa for the service worker. Exact versions: `docs/spec/06-architecture.md`, "Pinned versions". The `@` alias maps to `src/`.

## Layout

- `src/pages/<Name>View.vue`: one per route; route table in `src/router/index.ts` (names and paths from 05, "Information architecture").
- `src/components/<Name>.vue` with `<Name>.stories.ts` and `<Name>.test.ts` beside it. One component renders one BEM block.
- `src/api/`: `client.ts` (fetch wrapper, CSRF header, Zod parsing, error envelope), one `use<Thing>Query` / `use<Thing>Mutation` file per resource group, query keys in `queryKeys.ts`.
- `src/lib/`: pure TypeScript (`basePath.ts`, `units.ts`, `format.ts`, `prefill.ts`, `outbox.ts`, `uuidv7.ts`). No Vue imports, unit-tested.
- `src/composables/`: `useTheme`, `useForm`, `useRestTimer`, `useOnline`, `useAnnouncer`.
- `src/stores/`: Pinia stores, only for non-server state.
- `src/generated/`: written by `make gen` from Go. Never edit; every file says `DO NOT EDIT`.
- `src/styles/`: `app.css` (the only CSS entry), `tokens.css`, `fonts.css`, `base.css`, `blocks/<block>.css`.
- `src/i18n/index.ts` loads `../internal/i18n/translation/en-US.json`; there is no translation file under `frontend/`.
- `src/sw/`: the service worker source (Workbox `injectManifest`).
- `e2e/`: Playwright specs run against `bin/wtrain` (07-testing-strategy.md, "Critical end-to-end journeys").
- `tools/check-styles.mjs`: the BEM and token checker.

## Rules

- Templates use BEM classes only: `block`, `block__element`, `block--modifier`. Toggle modifiers with object syntax, `:class="{ 'button--busy': busy }"`; never build class names from strings. No utility classes in templates, no `style=` attributes except CSS custom properties for data (a bar height), no `<style>` blocks in `.vue` files.
- A new block is a new file `src/styles/blocks/<block>.css` beginning `@layer components {`, every selector starting with `.<block>`, composed with `@apply` from token utilities, imported in `app.css` in alphabetical order. If a token is missing, add it to `tokens.css` and to the table in 05 in the same commit; never use an arbitrary value (`p-[13px]`) or a colour outside `tokens.css`.
- Server data only through TanStack Query; invalidate the affected keys after a mutation. Never copy server data into Pinia.
- Every API response is parsed with its generated Zod schema in `client.ts`; a mismatch is a bug. Forms validate with the same generated schemas through `useForm` (ADR-0013); show server `fields[]` errors on the matching fields.
- Workout, workout-exercise and set writes go through `src/lib/outbox.ts` with ids from `src/lib/uuidv7.ts`, never directly through `client.ts` (ADR-0007, ADR-0008). Until F-031, `outbox.ts` is the in-memory, send-in-order version created by F-015; F-031 makes it durable behind the same interface.
- Every user-visible string is a `t()` key in `internal/i18n/translation/en-US.json`; interpolation uses `{name}`; plurals use vue-i18n's `|` form. Dates and numbers go through `src/lib/format.ts` in the profile time zone.
- The base path is never hard-coded: use `basePath` from `src/lib/basePath.ts` for the router, the API prefix and the service worker scope.
- Quantities arrive as integers (`load_g`, `duration_ms`, `rest_target_s`); convert only in `src/lib/units.ts`.
- Accessibility is part of done: one `h1` per view, labelled controls, keyboard operation as 05 "Accessibility" specifies, focus moved to the `h1` on navigation, status never by colour alone, targets at least 48 px on the Log screen. Prefer Reka UI primitives for dialogs, radio groups, comboboxes and menus.
- Comments: two lines at most per block, spent on why.
- TypeScript strict; `any` is a lint error. Types come from `src/generated/` or `z.infer`, never hand-written copies of API shapes.

## Tests

- Vitest projects: `unit` (Node, `src/lib`, `src/composables`), `component` (jsdom + Testing Library + MSW, handlers built from generated schema examples), `storybook` (headless Chromium via `@storybook/addon-vitest`, with the a11y addon failing on any violation).
- Query by role and accessible name; assert visible text from the translation file, not class names.
- Copy that depends on data (trend sentences, insight cards, next-session targets) is asserted against `tools/reference/expected/reference.json`, never against literals you computed yourself.
- Every new component gets stories for each state (default, loading, empty, error, each modifier) in both themes.
- e2e specs use `page.getByRole`, run on the `desktop` (1280×800) and `mobile` (Pixel 7) projects, and call `checkA11y` from `e2e/support/axe.ts` after each screen.

## Commands

- `npm run dev`: Vite on :5173 proxying `/api` and `/healthz` to the Go server on :8484 (start it with `make dev` from the root).
- `npm run typecheck` (`vue-tsc --noEmit`), `npm run lint` (ESLint), `npm run lint:css` (Stylelint and `check-styles.mjs`), `npm run format:check`, `npm test` (all Vitest projects), `npm run build`, `npm run storybook`, `npm run build-storybook`, `npm run e2e` (needs `make build` first).
- `npx playwright install chromium` once per machine, or the Storybook and e2e projects fail.
- Node 26 (`.nvmrc`). `make gen` regenerates `src/generated/`; never fix a type error there by editing the file.
- The binary serves the frontend embedded at build time: after a frontend change, run `make build` before checking it through the Go server.
