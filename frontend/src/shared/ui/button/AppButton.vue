<script setup lang="ts">
import { RouterLink, type RouteLocationRaw } from "vue-router";

withDefaults(
  defineProps<{
    variant?: "primary" | "secondary" | "ghost" | "minimal" | "danger";
    type?: "button" | "submit";
    // A destination makes the button a link that looks the same.
    to?: RouteLocationRaw;
    // A URL outside the app, such as a download, makes it a plain link.
    href?: string;
    large?: boolean;
    small?: boolean;
    // A round button with one icon and no label; its accessible name comes from the caller.
    icon?: boolean;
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
      'button--ghost': variant === 'ghost',
      'button--minimal': variant === 'minimal',
      'button--danger': variant === 'danger',
      'button--large': large,
      'button--small': small,
      'button--icon': icon,
      'button--block': block,
      'button--busy': busy,
    }"
    :to="to"
    v-bind="href ? { href } : {}"
    :type="to || href ? undefined : type"
    :disabled="to || href ? undefined : disabled || busy"
    :aria-busy="busy || undefined"
  >
    <span v-if="busy" class="button__spinner" aria-hidden="true" />
    <slot />
  </component>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.button {
  @apply relative inline-flex items-center justify-center gap-8;

  height: var(--size-control-l);
  padding: 0 var(--spacing-20);
  border: 0;

  @apply rounded-pill text-button-l font-body whitespace-nowrap cursor-pointer no-underline;
}

.button::after {
  content: "";

  @apply absolute;

  inset: calc((var(--size-target-min) - var(--size-control-l)) / -2) 0;
}

.button:hover {
  opacity: 1;
}

.button--primary {
  @apply bg-accent text-accent-ink;
}

.button--primary:hover {
  @apply bg-accent-strong;
}

.button--primary:active {
  @apply bg-accent-pressed;
}

.button--secondary {
  @apply bg-raised text-ink shadow-raised;
}

.button--secondary:hover {
  @apply shadow-raised-hover;
}

.button--secondary:active {
  @apply shadow-raised-pressed;
}

.button--minimal {
  @apply bg-sunken text-ink;
}

.button--minimal:hover {
  @apply bg-sunken-hover;
}

.button--minimal:active {
  @apply bg-sunken-pressed;
}

.button--ghost {
  @apply bg-transparent text-ink;
}

.button--ghost:hover {
  @apply bg-sunken-hover;
}

.button--ghost:active {
  @apply bg-sunken-pressed;
}

.button--danger {
  @apply bg-negative text-negative-ink;
}

.button--danger:hover,
.button--danger:active {
  @apply bg-negative-strong;
}

.button--large {
  height: var(--size-control-xl);
  padding: 0 var(--spacing-24);
}

.button--large::after {
  inset: 0;
}

.button--small {
  height: var(--size-control-s);
  padding: 0 var(--spacing-12);

  @apply text-button-s font-body;
}

.button--small::after {
  inset: calc((var(--size-target-min) - var(--size-control-s)) / -2) 0;
}

.button--icon {
  width: var(--size-control-l);
  padding: 0;
}

.button--icon.button--large {
  width: var(--size-control-xl);
}

.button--block {
  @apply w-full;
}

.button[disabled],
.button[aria-disabled="true"] {
  opacity: var(--opacity-disabled);

  @apply cursor-not-allowed;
}

.button--busy {
  cursor: progress;
}

.button__spinner {
  width: var(--size-icon-sm);
  height: var(--size-icon-sm);
  border: var(--border-2) solid currentcolor;
  border-top-color: transparent;

  @apply rounded-full;

  animation: wt-spin var(--duration-spin) var(--easing-linear) infinite;
}

@media (prefers-reduced-motion: reduce) {
  .button__spinner {
    animation: none;
    border-top-color: currentcolor;
    border-bottom-color: transparent;
  }
}
</style>
