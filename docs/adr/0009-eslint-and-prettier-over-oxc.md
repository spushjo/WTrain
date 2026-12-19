# ADR-0009: ESLint with eslint-plugin-vue and Prettier, not oxlint and oxfmt

Status: Accepted; the Prettier half superseded by ADR-0021 on 2026-12-19. Date: 2026-12-13.

Summary: Frontend linting uses ESLint 10 with eslint-plugin-vue, typescript-eslint and the Vue accessibility plugin, and formatting uses Prettier, because the Oxc tools do not yet cover Vue templates.
Read this when: you change lint or format tooling, or a reviewer suggests switching to the Oxc tools for speed.

## Context

3x-ui and many current projects use oxlint and oxfmt for speed. WTrain's templates are where accessibility, BEM and i18n mistakes happen, so template linting is essential.

## Decision

ESLint 10.17.0 with `eslint-plugin-vue` 10.13.0 (`flat/recommended`), `vue-eslint-parser` 10.5.1, `typescript-eslint` 8.75.0, `eslint-plugin-vuejs-accessibility` 2.6.3 and `eslint-config-prettier` 10.2.0; Prettier 3.10.2 for formatting `.ts`, `.vue`, `.css`, `.json` and `.md` under `frontend/`. Both run in `make lint-fe` and `make format-check`, and on staged files through lint-staged.

## Alternatives considered

oxlint was rejected because in `.vue` files it lints only the `<script>` block and has no template rules. oxfmt was rejected because its `.vue` support is partial. Biome was rejected for the same template gap. The decision is revisited when Oxc covers Vue templates.

## Consequences

Lint is slower than Oxc (seconds, not milliseconds) at this size, which is acceptable.

## Sources checked

oxc.rs documentation pages on linter compatibility and formatter language support; github.com/oxc-project/oxc issue 15761 (Vue template support); npm metadata for the pinned versions.
