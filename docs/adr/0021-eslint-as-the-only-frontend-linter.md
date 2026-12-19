# ADR-0021: ESLint is the frontend's only linter and formatter

Status: Accepted. Date: 2026-12-19. Supersedes the Prettier half of ADR-0009 (its choice of ESLint over oxlint stands) and Steiger as ADR-0019's checker (its layout stands).

Summary: ESLint checks the frontend's code, layout and slice imports. Stylelint and `check-styles.mjs` (ADR-0020) still check styles. Prettier, `eslint-config-prettier`, Steiger and its FSD plugin are gone, and so are `make format-check` and its CI job, because `make lint` fails on what they failed on.
Read this when: you change lint or format tooling, or a lint error names an `@stylistic/` rule or `no-restricted-imports`.

## Context

Before the 1.0 release the toolchain was trimmed to one tool per job. Prettier and ESLint both ran on every staged file and in CI, and `eslint-config-prettier` existed only to stop them fighting. On the Go side, `format-check` ran gofumpt a second time, although `.golangci.yml` enables gofumpt and goimports as formatters, so `golangci-lint run` already reports unformatted code. ESLint's core formatting rules (`indent`, `quotes`, `semi` and the rest) are deprecated since ESLint 8.53.0 and are removed in 11.0.0. Their deprecation notice names ESLint Stylistic as the replacement. The owner judged Steiger not worth its two packages. With the slice map in 06 and review deciding placement, the one rule it enforced that review misses is the public API: other code reaches a slice only through its `index.ts`.

## Decision

`@stylistic/eslint-plugin` 6.1.0, through `stylistic.configs.customize`, with double quotes, semicolons, `1tbs` braces, parenthesised arrow parameters and as-needed property quotes. These are the choices the code was already written in. `frontend/eslint.config.js` keeps Prettier's line breaks: binary operators end a line, and `?`, `:` and a type union's `|` start one. Single quotes are allowed to avoid escapes, as is a template literal without placeholders. In templates, `vue/html-indent` is an error. The vue rules that put one attribute or child per line are off, because the templates are laid out to a line width instead.

`no-restricted-imports` rejects `@/*/*/**` and `@/**/*.vue`: an alias import is `@/<layer>/<slice>`, never a path inside one. Upward imports and imports between two slices of one layer are left to review (REVIEW.md, "Frontend placement").

`make format` runs `golangci-lint fmt` and `eslint . --fix`. lint-staged runs `eslint --fix` on staged `*.{js,ts,vue}`.

## Alternatives considered

ESLint's core formatting rules were rejected because they disappear in ESLint 11. Keeping Prettier was rejected because it needs a second tool and an adapter config, and ESLint can check the same layout. `eslint-plugin-boundaries` could check layer direction, but it is another package with hand-written element types, the cost Steiger was dropped for. Stylistic does not reflow long lines the way Prettier did; review keeps lines short.

## Consequences

Formatting of `.json`, `.md` and `.css` under `frontend/` is no longer checked; Stylelint still checks the CSS rules of ADR-0020. One devDependency replaces four. Switching moved only indentation inside tags in 23 files. An upward import now passes CI and is caught in review.

## Sources checked

ESLint's rule metadata for `indent` in ESLint 10.17.0 (`meta.deprecated`: since 8.53.0, available until 11.0.0, replaced by `@stylistic/eslint-plugin`); eslint.style's migration guide and `customize` options; npm metadata for `@stylistic/eslint-plugin` 6.1.0 (peer `eslint ^9 || ^10`); ESLint's `no-restricted-imports` pattern syntax, checked by a planted `@/shared/api/useOutbox` import.
