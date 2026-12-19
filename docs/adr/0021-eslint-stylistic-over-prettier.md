# ADR-0021: Format the frontend with ESLint Stylistic, not Prettier

Status: Accepted. Date: 2026-12-19. Supersedes the formatting half of ADR-0009; its choice of ESLint over oxlint stands.

Summary: ESLint is the frontend's only linter and formatter. `@stylistic/eslint-plugin` checks the layout of `.js`, `.ts` and the script of `.vue` files, and eslint-plugin-vue's `vue/html-indent` checks templates. Prettier and `eslint-config-prettier` are gone, and so are `make format-check` and its CI job, because `make lint` now fails on what they failed on.
Read this when: you change lint or format tooling, or a lint error names an `@stylistic/` rule.

## Context

Before the 1.0 release the toolchain was trimmed to one tool per job. Prettier and ESLint both ran on every staged file and in CI, and `eslint-config-prettier` existed only to switch off the ESLint rules that would fight Prettier. On the Go side `format-check` ran gofumpt a second time, although `.golangci.yml` already enables gofumpt and goimports as formatters, so `golangci-lint run` reports unformatted code. ESLint's own formatting rules (`indent`, `quotes`, `semi` and the rest) are deprecated since ESLint 8.53.0 and are removed in 11.0.0. Their deprecation notice names ESLint Stylistic as the replacement.

## Decision

`@stylistic/eslint-plugin` 6.1.0 through `stylistic.configs.customize` with double quotes, semicolons, `1tbs` braces, parenthesised arrow parameters and as-needed property quotes. These are the choices the code was already written in. `frontend/eslint.config.js` also keeps Prettier's line breaks: binary operators end a line, and `?`, `:` and a type union's `|` start one. Single quotes are allowed to avoid escapes, as is a template literal without placeholders. In templates `vue/html-indent` is an error. The vue rules that place one attribute or child per line are off, because the templates are laid out to a line width instead. `make format` runs `golangci-lint fmt` and `eslint . --fix`; lint-staged runs `eslint --fix` on staged `*.{js,ts,vue}`.

## Alternatives considered

ESLint's core formatting rules were rejected because they disappear in ESLint 11. Keeping Prettier was rejected because it needs a second tool and an adapter config, and ESLint can check the same layout. Stylistic does not reflow long lines the way Prettier did. Lines are kept short by review, not by a tool.

## Consequences

Formatting `.json`, `.md` and `.css` under `frontend/` is no longer checked; Stylelint still checks the CSS rules of ADR-0020. One devDependency replaces two. Switching moved only indentation inside tags in 23 files.

## Sources checked

ESLint's rule metadata for `indent` in ESLint 10.17.0 (`meta.deprecated`: since 8.53.0, available until 11.0.0, replaced by `@stylistic/eslint-plugin`); eslint.style's migration guide and `customize` options; npm metadata for `@stylistic/eslint-plugin` 6.1.0 (peer `eslint ^9 || ^10`).
