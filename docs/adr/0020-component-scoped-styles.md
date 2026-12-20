# ADR-0020: Keep each component's styles in its own `<style scoped>` block

Status: Accepted, amended by ADR-0023 (container queries, reduced motion, token declarations, `rounded-full`). Date: 2026-12-14. Supersedes ADR-0006.

Summary: A Vue single-file component holds its own markup, logic and styles. Its styles go in one `<style scoped>` block that starts with `@reference "@/shared/ui/tailwind.css";` and composes token-only Tailwind utilities with `@apply` under BEM class names. The block's name is the component root's class. The only stylesheets outside components are the tokens in `shared/ui` and the global entry, fonts and base styles in `app/styles`. Stylelint (over `.vue` and `.css`) and `check-styles.mjs` enforce the rules.
Read this when: you write or change a component's markup or styles, add a token, or see a lint error that cites ADR-0020.

## Context

ADR-0006 put each BEM block's rules in a separate file, `src/styles/blocks/<block>.css`, and banned `<style>` from components. That splits one component across two folders, and it contradicts the reason single-file components exist: markup, behaviour and styling that change together live together. The owner asked for styles to move into the components. ADR-0006 rejected `<style>` blocks over Tailwind 4 build cost and memory at scale. WTrain has about forty components. A trial with the pinned versions built in well under a second (see below), so that cost does not apply here.

The other parts of ADR-0006 still hold and carry over unchanged:

- BEM names in templates.
- Tailwind used only as a token system.
- The namespace reset that turns an off-token utility into a build error.
- The checks a tool can make.

## Decision

Each component that renders styled markup has exactly one `<style scoped>` block, in plain CSS (no `lang`, no `module`):

```vue
<style scoped>
@reference "@/shared/ui/tailwind.css";

.stepper {
  @apply flex flex-col gap-2;
}
</style>
```

`@reference` makes the tokens and utilities available to `@apply` without emitting CSS, so the theme is output once, by the global entry. Every rule uses `@apply` with token utilities. Plain declarations are allowed only for properties Tailwind lacks (SVG `stroke-*`, `vector-effect`) and for `var(--wt-*)` values in such properties.

BEM stays as the naming inside a component. The root element's class is the block (`stepper`). Elements and modifiers are `stepper__button` and `stepper--compact`. Every selector in the style block starts with `.<block>`. Every class in the template is either this block's or one of its elements or modifiers, and it is defined in this file's style block. Modifiers are toggled with object syntax in `:class` (`{ 'stepper--compact': compact }`), never by building strings. Templates carry no utility classes. `style=` attributes are allowed only for CSS custom properties that carry data, such as a bar's height.

Styles do not reach into another component. `:deep()`, `:global()` and unscoped `<style>` blocks are not used. A parent positions a child component by putting one of its own element classes on the child's tag (`<NumberStepper class="log-page__stepper" />`). Scoped styles apply that class to the child's root. Such a class sets only placement: margin, grid or flex placement, width, alignment. Everything else about the child is the child's business, changed through its props.

The global stylesheets are few and fixed:

| File | Content |
| --- | --- |
| `src/shared/ui/tokens.css` | The only file with raw colours. `--wt-*` variables per theme, then `@theme inline` mapping them to Tailwind namespaces. Every namespace (`--color-*`, `--font-*`, `--text-*`, `--radius-*`, `--shadow-*`, `--breakpoint-*`, `--ease-*`, `--tracking-*`, `--font-weight-*`, `--animate-*`) is first reset with `initial`. |
| `src/shared/ui/tailwind.css` | `@import "tailwindcss" source(none);` then `@import "./tokens.css";`. This is what every component's `@reference` names. `source(none)` means no utility is generated from markup. |
| `src/app/styles/index.css` | The single CSS entry, imported by `src/app/main.ts`. It imports `@/shared/ui/tailwind.css`, then `fonts.css` and `base.css`. |
| `src/app/styles/fonts.css` | `@font-face` from the pinned `@fontsource` packages. |
| `src/app/styles/base.css` | Element defaults inside `@layer base` (`html`, `body`, headings, focus ring). |

Text for screen readers only is a component, `VisuallyHidden.vue` in `shared/ui`, not a global class.

Enforcement, all in `make lint-css`, runs two tools. Stylelint runs over `src/**/*.{css,vue}` with `postcss-html` as the custom syntax for `.vue` files. Its rules:

- `stylelint-config-standard` with `stylelint-config-recommended-vue`.
- A BEM `selector-class-pattern`.
- `color-no-hex`, `color-named: never` and a disallowed list of colour functions.
- `declaration-no-important`, `selector-max-id: 0`, and `selector-max-type: 0` in `.vue` files.
- `stylelint-declaration-strict-value` for colours and spacing.
- `tokens.css` and `fonts.css` are exempt from the colour and value rules.

`tools/check-styles.mjs` checks what Stylelint cannot:

- At most one style block per `.vue` file, and it is `scoped`, plain CSS, and begins with the `@reference` line.
- Every selector starts with the root element's class.
- Every class in the template is defined in the same file.
- No `:deep(` or `:global(`.
- No arbitrary values (`[`) and no `!important` inside `@apply`. (`rounded-full` was banned here until ADR-0023 made the pill the control shape.)
- Since ADR-0023: `@container` only as `shell (width < N px)` with N one of the `--bp-*` widths, `@media` only for `prefers-reduced-motion`, every animation or transition removed under reduced motion and timed by `--duration-*` and `--easing-*` tokens, floating shadows and glass only in floating blocks, `shadow-raised` only in buttons, segments and the appearance tiles, no italic, gradient or one-sided border utilities, no numbered "01 / 02" labels in templates, and no island component inside another.
- No string concatenation in `:class`.
- No `.css` file other than the five above.

A local trial with vue 3.5.47, vite 8.4.2, @vitejs/plugin-vue 6.1.1 and tailwindcss and @tailwindcss/vite 4.3.5 confirmed four things:

- `@reference "@/shared/ui/tailwind.css"` resolves through the Vite alias.
- The scoped output carries the `data-v-` attribute, and the theme variables are emitted once.
- After the namespace reset, `@apply bg-red-500` fails the build with "Cannot apply unknown utility class".
- A component without the `@reference` line fails with the same error, naming `@reference`. `p-[13px]` still compiles, which is why the checker exists.

Stylelint 18.2.0 with postcss-html 2.0.1 and stylelint-config-recommended-vue 2.0.0 reported a raw hex colour inside a `.vue` style block.

## Alternatives considered

Keeping ADR-0006's block files was rejected because the owner asked for styles in components and because it splits a component across folders. CSS Modules (`<style module>`) were rejected because their hashed class names are unreadable in tests, devtools and agent reviews, while scoped styles keep the BEM names. Utility classes in templates were rejected for the same reason as before: the owner asked for BEM, and long class strings are hard for agents to review. Plain CSS with `var(--wt-*)` and no Tailwind was rejected because it loses the compile-time error for off-token values. An unscoped `<style>` block per component was rejected: with scoping, leaking a rule into another component is impossible rather than merely against convention.

## Consequences

The mockups in `docs/mockups/` remain static HTML built from one CSS file per block (`docs/mockups/src/styles/blocks/<block>.css`). They are the visual reference, not app code. When a feature builds the component for a block, the rules of that file, minus its `@layer components` wrapper, become the component's `<style scoped>` block. 05-ux-and-design.md, "Components and BEM blocks", names the component, its slice and the feature for each block. Changing a component's look is a change to one file, and Storybook shows it. F-005 builds the tokens, the global styles, the UI kit in `shared/ui` and the checkers. Components outside `shared/ui` arrive with the features that need them.

## Sources checked

tailwindcss.com/docs/functions-and-directives (`@apply`, and `@reference` for Vue `<style>` blocks and CSS modules); tailwindcss.com/docs/theme (namespace reset with `initial`); vuejs.org/api/sfc-css-features (scoped CSS, child component root elements, `:deep`, `:slotted`, `:global`). npm registry metadata for postcss-html 2.0.1 and stylelint-config-recommended-vue 2.0.0. The local trial described above.
