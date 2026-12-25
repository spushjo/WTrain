<script setup lang="ts">
withDefaults(
  defineProps<{ variant?: "neutral" | "pr" | "tentative" | "established" }>(),
  { variant: "neutral" },
);
</script>

<template>
  <span
    class="badge"
    :class="{
      'badge--neutral': variant === 'neutral',
      'badge--pr': variant === 'pr',
      'badge--tentative': variant === 'tentative',
      'badge--established': variant === 'established',
    }"
  >
    <slot />
  </span>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.badge {
  @apply inline-flex items-center gap-1 rounded-pill border px-2 py-0.5 text-xs font-bold whitespace-nowrap;
}

.badge--tentative {
  @apply border-line text-muted;
}

.badge--established {
  @apply border-line text-ink;
}

.badge--pr {
  @apply border-accent bg-accent-wash text-ink;
}

.badge--neutral {
  @apply border-line text-muted;
}
</style>
