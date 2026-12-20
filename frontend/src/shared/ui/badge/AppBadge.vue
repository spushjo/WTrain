<script setup lang="ts">
import { type IconName, icons } from "@/shared/lib";

withDefaults(
  defineProps<{
    variant?: "neutral" | "pr" | "tentative" | "established" | "next";
    // An icon before the label, for a status that must not rest on colour (05, "Accessibility").
    icon?: IconName;
  }>(),
  { variant: "neutral", icon: undefined },
);
</script>

<template>
  <span
    class="badge"
    :class="{
      'badge--pr': variant === 'pr',
      'badge--tentative': variant === 'tentative',
      'badge--established': variant === 'established',
      'badge--next': variant === 'next',
    }"
  >
    <svg
      v-if="icon"
      class="badge__icon"
      viewBox="0 0 24 24"
      width="16"
      height="16"
      fill="none"
      stroke="currentColor"
      stroke-width="2.1"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      <path v-for="d in icons[icon]" :key="d" :d="d" />
    </svg>
    <slot />
  </span>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.badge__icon {
  @apply block flex-none;
}

.badge {
  @apply inline-flex items-center gap-6;

  height: var(--size-control-s);
  padding: 0 var(--spacing-10);

  @apply rounded-pill bg-sunken text-ink text-button-s font-body whitespace-nowrap;
}

.badge--pr {
  @apply bg-accent-wash text-accent-wash-ink;
}

.badge--pr .badge__icon {
  @apply text-accent;
}

.badge--tentative {
  @apply bg-caution-wash;
}

.badge--tentative .badge__icon {
  @apply text-caution;
}

.badge--established {
  @apply bg-positive-wash;
}

.badge--established .badge__icon {
  @apply text-positive;
}

.badge--next {
  @apply bg-accent-wash text-accent-wash-ink inset-ring-1 inset-ring-accent;
}
</style>
