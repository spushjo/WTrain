# ADR-0019: Organise the frontend with Feature-Sliced Design

Status: Accepted; Steiger as its checker superseded by ADR-0021 on 2026-12-19. Date: 2026-12-14.

Summary: `frontend/src/` is laid out in the Feature-Sliced Design layers `app`, `pages`, `widgets`, `features`, `entities` and `shared`. A module imports only from layers below its own. Slices on one layer never import each other. Other code reaches a slice only through its `index.ts`. Placement is "pages first": code lives in the page that uses it until a second consumer exists. The slice map in 06-architecture.md, "Frontend slices", is the source of truth. Steiger checks the rules in `make lint-fe`.
Read this when: you create a frontend file and need to decide where it goes, import across slices, or see a Steiger error.

## Context

The backlog is already cut into features (F-NNN), and most of them each bring one screen and the data and actions behind it. The first layout grouped files by kind instead: `src/components`, `src/composables`, `src/api` and `src/lib`. Under that layout, one backlog feature touches five or six folders. Nothing says which component may use which other component, and agents starting with a fresh context drift into importing whatever is nearby. The owner asked for Feature-Sliced Design (FSD), which groups code by business purpose and makes the allowed import direction a checkable rule.

## Decision

Six layers sit under `frontend/src/`. Each layer may import only from the layers below it:

| Layer | Holds | WTrain examples |
| --- | --- | --- |
| `app` | entry point, router, providers, global styles, service worker | `main.ts`, `App.vue`, `router/`, `providers/`, `styles/`, `sw/` |
| `pages` | one slice per route group, with everything only that page uses | `pages/today`, `pages/log`, `pages/exercise-progress` |
| `widgets` | large blocks of UI reused across pages | `widgets/app-shell` |
| `features` | user actions reused on more than one page | `features/start-workout`, `features/pick-exercise`, `features/switch-theme` |
| `entities` | business nouns: their queries, writes and shared display | `entities/exercise`, `entities/workout`, `entities/set`, `entities/owner`, `entities/analytics` |
| `shared` | code with no business meaning: API client, UI kit, i18n, formatting | `shared/api`, `shared/ui`, `shared/lib`, `shared/i18n` |

`app` and `shared` have no slices, only segments. Every other layer is cut into slices named in kebab-case. Each slice is cut into segments named by purpose: `ui` (components and their stories and tests), `model` (state, composables, Pinia stores, pure logic), `api` (TanStack Query hooks and requests), `lib` (helpers private to the slice) and `config`. Folders named `components`, `hooks`, `composables`, `utils`, `helpers` or `types` are not used.

The import rules are:

1. A module imports only from layers strictly below its own. Within its own slice it uses relative imports.
2. Slices on the same layer never import each other. When two slices need the same code, it moves down a layer. The `@x` cross-import notation is not used.
3. Other code reaches a slice only through its public API, `index.ts` at the slice root (`@/entities/exercise`), never a deep path. Each segment of `shared` has its own `index.ts` (`@/shared/ui`, `@/shared/lib`).

Placement follows the FSD "pages first" guidance. Code that one page uses lives in that page's slice: Today's week bars in `pages/today/ui/`, the log screen's rest timer in `pages/log/`. A slice in `widgets`, `features` or `entities` exists because more than one consumer needs it, or because it is a business noun whose queries several pages share. 06-architecture.md, "Frontend slices", lists every slice, its segments and the backlog feature that creates it. A session that needs a slice not in that list adds it to the list in the same pull request.

An FSD "feature" is a user action such as "start a workout". It is not a backlog feature. A backlog feature such as F-015 usually adds code to several slices: a page, a feature slice, an entity. The slice map says which.

Enforcement: Steiger 0.10.0 with `@feature-sliced/steiger-plugin` 0.8.2, run as `npx steiger ./src` in `make lint-fe`. `frontend/steiger.config.ts` starts from the plugin's `recommended` config and changes only one rule: `fsd/insignificant-slice` is off. (Later scoped exceptions: `fsd/segments-by-purpose` for `app/providers/`, and `fsd/inconsistent-naming` for `entities/`, where `analytics` is a mass noun rather than a plural, F-042.) That rule fails any slice with a single reference. Under the "pages first" placement, a slice outside `pages` is either in the slice map or has two consumers, and the app shell is legitimately used once, by `app`. A local trial confirmed that the recommended rules catch an entity component importing from `pages` in both `.ts` and `.vue` files, and a slice without segments. They resolve the `@` alias through `tsconfig.json` paths. Steiger resolves an import with TypeScript's module resolution, which cannot resolve a `.vue` file, so an import of `@/app/App.vue` from `shared` goes unreported. ESLint's `no-restricted-imports` therefore rejects every `@/…/*.vue` import, which bypasses a slice's `index.ts` in any case (found in F-002).

## Alternatives considered

Keeping the type-based layout (`components`, `composables`, `api`) was rejected because the owner asked for FSD, and because that layout gives no import rule a tool can check. Using `eslint-plugin-boundaries` instead of Steiger was considered. It checks import direction only, not FSD structure (public APIs, segment names), and needs its element types hand-configured. Steiger is the FSD project's own linter. Placing every reusable-looking component in `widgets` or `features` from the start was rejected: it creates slices with one consumer and hides which page owns the code, which is the problem FSD's "pages first" guidance addresses.

## Consequences

File paths in the spec and the backlog follow the slice map. Examples: `frontend/src/shared/api/generated/zod.ts` (formerly `src/generated/`), `frontend/src/pages/log/ui/LogPage.vue` (formerly `src/pages/LogView.vue`), `frontend/src/shared/lib/units.ts` (formerly `src/lib/units.ts`). Moving a slice down a layer is a refactor commit of its own, with the slice map updated. Vitest projects pick tests by segment: `lib`, `model` and `api` tests run in Node, `ui` tests in jsdom (07-testing-strategy.md).

## Sources checked

feature-sliced.design documentation: layers, slices and segments, public API, cross-imports, and the "pages first" guidance in the v2.1 overview. npm registry metadata for steiger 0.10.0 and @feature-sliced/steiger-plugin 0.8.2 (current on 2026-12-14), and the plugin's `recommended` rule list. The local Steiger trial on a Vite and Vue scratch project is described above.
