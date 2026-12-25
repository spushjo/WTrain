<script setup lang="ts">
import { RouterLink, type RouteLocationRaw } from "vue-router";

withDefaults(
  defineProps<{
    variant?: "primary" | "secondary" | "ghost";
    type?: "button" | "submit";
    // A destination makes the button a link that looks the same.
    to?: RouteLocationRaw;
    // A URL outside the app, such as a download, makes it a plain link.
    href?: string;
    large?: boolean;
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
      'button--large': large,
      'button--block': block,
      'button--busy': busy,
    }"
    :to="to"
    v-bind="href ? { href } : {}"
    :type="to || href ? undefined : type"
    :disabled="to || href ? undefined : disabled || busy"
    :aria-busy="busy || undefined"
  >
    <slot />
  </component>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.button {
  @apply inline-flex min-h-12 cursor-pointer items-center justify-center gap-2 rounded-pill border-0 px-5 font-body text-base font-bold no-underline transition-colors duration-150 ease-out;
}

.button--primary {
  @apply bg-accent-fill text-accent-ink hover:bg-accent-fill-hover active:bg-accent-fill-pressed;
}

.button--secondary {
  @apply bg-fill text-ink hover:bg-fill-hover active:bg-fill-pressed;
}

.button--ghost {
  @apply bg-transparent text-ink hover:bg-fill-hover active:bg-fill-pressed;
}

.button--large {
  @apply min-h-16 px-6 text-lg;
}

.button--block {
  @apply w-full;
}

.button[disabled],
.button--busy {
  @apply cursor-not-allowed opacity-60;
}
</style>
