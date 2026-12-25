<script setup lang="ts">
import { RouterLink, type RouteLocationRaw } from "vue-router";

withDefaults(
  defineProps<{
    variant?: "primary" | "secondary";
    type?: "button" | "submit";
    // A destination makes the button a link that looks the same.
    to?: RouteLocationRaw;
    // A URL outside the app, such as a download, makes it a plain link.
    href?: string;
    large?: boolean;
    small?: boolean;
    // In a page header that is the tinted bar of a phone.
    onHeader?: boolean;
    block?: boolean;
    busy?: boolean;
    disabled?: boolean;
  }>(),
  { variant: "secondary", type: "button", to: undefined, href: undefined },
);
</script>

<template>
  <component
    :is="to ? RouterLink : href ? 'a' : 'button'"
    class="button"
    :class="{
      'button--primary': variant === 'primary',
      'button--secondary': variant === 'secondary',
      'button--large': large,
      'button--small': small,
      'button--on-header': onHeader,
      'button--block': block,
      'button--busy': busy,
    }"
    :to="to"
    v-bind="href ? { href } : {}"
    :type="to || href ? undefined : type"
    :disabled="to || href ? undefined : disabled || busy"
    :aria-busy="busy || undefined"
  >
    <span class="button__label"><slot /></span>
  </component>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

/* 42 px to look at, 48 px to hit. */
.button {
  @apply relative inline-flex min-h-10.5 max-w-full shrink-0 cursor-pointer items-center justify-center rounded-pill border-0 px-4 font-body text-base leading-none font-medium text-center text-ink no-underline after:absolute after:inset-x-0 after:-inset-y-0.75;
}

/* Room above and below a long name that wraps; one line keeps the height of the button. */
.button__label {
  @apply min-w-0 py-1.75 leading-5;
}

.button--large {
  @apply min-h-12 px-5 after:inset-y-0;
}

/* 34 px to look at, 48 px to hit. */
.button--small {
  @apply min-h-8.5 px-3.5 text-sm leading-none after:-inset-y-1.75;
}

.button--primary {
  @apply bg-accent-fill text-accent-ink hover:bg-accent-fill-hover active:bg-accent-fill-pressed;
}

.button--secondary {
  @apply bg-fill hover:bg-fill-hover active:bg-fill-pressed;
}

/* On the tinted header of a phone, where a grey pill would look dirty. */
.button--on-header {
  @apply max-sm:bg-raised max-sm:shadow-raised;
}

.button--block {
  @apply w-full;
}

.button[disabled] {
  @apply pointer-events-none opacity-50;
}

/* The label gives its place to a spinner; the button keeps its size and colour. */
.button.button--busy {
  @apply pointer-events-none text-transparent opacity-100;
}

.button--busy::before {
  @apply absolute inset-0 m-auto size-5 animate-spin rounded-pill border-2 border-ink border-t-transparent;

  content: "";
}

.button--busy.button--primary::before {
  @apply border-accent-ink border-t-transparent;
}
</style>
