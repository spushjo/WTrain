# ADR-0006: Style with BEM blocks composed from Tailwind token utilities, enforced by tools

Status: Superseded by ADR-0020 on 2026-12-14. Date: 2026-12-13.

Do not follow this record: component styles now live in each component's `<style scoped>` block (ADR-0020), and the file layout follows ADR-0019. It is kept for history.

Summary: Templates use BEM class names only; each block has one CSS file in `src/styles/blocks/` that composes token-only Tailwind utilities with `@apply` inside `@layer components`; the token namespaces are reset so a non-token utility fails the build; Stylelint and `check-styles.mjs` reject everything else.
Read this when: you need the history behind ADR-0020.

## Context

The owner wants Tailwind and BEM together. Used naively, Tailwind puts long utility strings in templates and BEM becomes decoration; used through `@apply` in single-file component `<style>` blocks, Tailwind 4 requires an `@reference` import in every block and builds slow down and can run out of memory at scale. Agents also drift into one-off values (`p-[13px]`, `bg-red-500`) unless a tool stops them.

## Decision

Templates carry only BEM classes (`block`, `block__element`, `block--modifier`), toggled with object syntax in `:class` and never by string concatenation. Components have no `<style>` block.

Each block is one file, `frontend/src/styles/blocks/<block>.css`, starting with `@layer components {`, whose selectors all begin with `.<block>`. Rules use `@apply` with token utilities; plain declarations are allowed only for properties Tailwind lacks (SVG `stroke-*`). `src/styles/app.css` is the only entry point: `@import "tailwindcss" source(none);` (so no utility is generated from markup), then `tokens.css`, `fonts.css`, `base.css` and every block in alphabetical order.

`tokens.css` is the only file with raw colours. It defines `--wt-*` variables per theme and maps them in `@theme inline`; every namespace (`--color-*`, `--font-*`, `--text-*`, `--radius-*`, `--shadow-*`, `--breakpoint-*`, `--ease-*`, `--tracking-*`, `--font-weight-*`, `--animate-*`) is first reset with `initial`, so `@apply bg-red-500` fails with "Cannot apply unknown utility class".

Enforcement, all in `make lint-css`: Stylelint (`stylelint-config-standard`, a BEM `selector-class-pattern`, `color-no-hex`, `color-named: never`, a disallowed list of colour functions, `declaration-no-important`, `selector-max-id: 0`, `selector-max-type: 0` in blocks, and `stylelint-declaration-strict-value` for colours), and `tools/check-styles.mjs`, which checks what Stylelint cannot: one block per file named after it, the `@layer components` wrapper, the block prefix on every selector, no arbitrary values (`[`), no `!important` and no `rounded-full` inside `@apply`, no `<style>` in `.vue` files, no string concatenation in `:class`, and that every class used in a template is defined by some block.

A worked example. The component:

```vue
<script setup lang="ts">
const props = defineProps<{ label: string; hint?: string; unit: string; compact?: boolean; min?: number; max?: number }>()
const value = defineModel<number>({ required: true })
const { t } = useI18n()
function step(by: number) {
  value.value = Math.min(props.max ?? 1000, Math.max(props.min ?? 0, value.value + by))
}
</script>

<template>
  <div class="stepper" :class="{ 'stepper--compact': compact }">
    <span class="stepper__label">{{ label }} <span v-if="hint" class="stepper__target">{{ hint }}</span></span>
    <div class="stepper__control">
      <button class="stepper__button" type="button" :aria-label="t('log.decrement')" @click="step(-1)">−</button>
      <output class="stepper__value" role="spinbutton" tabindex="0"
        :aria-valuenow="value" :aria-valuemin="min ?? 0" :aria-valuemax="max ?? 1000"
        :aria-valuetext="`${value} ${unit}`"
        @keydown.up.prevent="step(1)" @keydown.down.prevent="step(-1)"
        @keydown.page-up.prevent="step(5)" @keydown.page-down.prevent="step(-5)">
        {{ value }}<span class="stepper__unit">{{ unit }}</span>
      </output>
      <button class="stepper__button" type="button" :aria-label="t('log.increment')" @click="step(1)">+</button>
    </div>
  </div>
</template>
```

and its block file `frontend/src/styles/blocks/stepper.css`, identical to `docs/mockups/src/styles/blocks/stepper.css`:

```css
@layer components {
  .stepper {
    @apply flex flex-col gap-2;
  }

  .stepper__control {
    @apply grid grid-cols-3 items-stretch overflow-hidden rounded-lg border border-control bg-surface;
  }

  .stepper__button {
    @apply flex min-h-20 cursor-pointer items-center justify-center border-0 bg-sunken font-body text-3xl font-bold text-ink hover:bg-line active:bg-line;
  }

  .stepper__value {
    @apply flex flex-col items-center justify-center text-hero font-bold text-ink tabular-nums;
  }

  .stepper--compact .stepper__button {
    @apply min-h-12 text-xl;
  }
}
```

(The full file also styles `__label`, `__target` and `__unit`.) Changing the look of every stepper is a change to this one file; adding a modifier is a new selector here and a new key in `:class`.

## Alternatives considered

Utilities in templates (idiomatic Tailwind) was rejected because the owner asked for BEM and because long class strings make templates hard for agents to review. `<style>` blocks with `@reference` in each SFC was rejected for build cost and memory at scale and because it scatters styles. Plain CSS without Tailwind was rejected because the token reset and `@apply` give a compile-time error for off-token values, which plain CSS custom properties cannot. CSS Modules were rejected for hashed class names that tests and agents cannot read.

## Consequences

The mockups in `docs/mockups/` are built with exactly this setup and pass both checkers, so F-005 copies them. Some Tailwind features are unavailable by design (arbitrary values, `!important`, colours outside the palette). Storybook stories render the same blocks, so a block change is visible in one place.

## Sources checked

tailwindcss.com/docs/functions-and-directives (`@apply`, `@reference` for SFC style blocks, `@theme`, `source(none)`); tailwindcss.com/docs/theme (namespace reset with `initial`); a local negative test with tailwindcss 4.3.5 confirming that `@apply bg-red-500` after the reset fails and that `p-[13px]` still compiles (hence the checker); stylelint 18.2.0 and stylelint-declaration-strict-value 1.13.0 documentation.
