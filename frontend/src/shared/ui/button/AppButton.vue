<script setup lang="ts">
import { RouterLink, type RouteLocationRaw } from "vue-router";

withDefaults(
  defineProps<{
    variant?: "primary" | "secondary" | "ghost";
    type?: "button" | "submit";
    // A destination makes the button a link that looks the same.
    to?: RouteLocationRaw;
    large?: boolean;
    block?: boolean;
    busy?: boolean;
    disabled?: boolean;
  }>(),
  { variant: "secondary", type: "button", to: undefined },
);
</script>

<template>
  <component
    :is="to ? RouterLink : 'button'"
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
    :type="to ? undefined : type"
    :disabled="to ? undefined : disabled || busy"
    :aria-busy="busy || undefined"
  >
    <slot />
  </component>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.button {
  @apply inline-flex min-h-12 cursor-pointer items-center justify-center gap-2 rounded-md border border-transparent px-5 font-body text-base font-bold no-underline transition-colors duration-150 ease-out;
}

.button--primary {
  @apply bg-accent text-accent-ink hover:bg-accent-strong;
}

.button--secondary {
  @apply border-control bg-surface text-ink hover:bg-sunken;
}

.button--ghost {
  @apply bg-transparent text-ink hover:bg-sunken;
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
