<script setup lang="ts">
defineProps<{
  title: string;
  eyebrow?: string;
  meta?: string;
  compact?: boolean;
}>();
</script>

<template>
  <header class="page-header" :class="{ 'page-header--compact': compact }">
    <div>
      <p v-if="eyebrow" class="page-header__eyebrow">{{ eyebrow }}</p>
      <h1 class="page-header__title">{{ title }}</h1>
      <p v-if="meta" class="page-header__meta">{{ meta }}</p>
    </div>
    <div v-if="$slots.actions" class="page-header__actions">
      <slot name="actions" />
    </div>
  </header>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.page-header {
  @apply -mx-4 flex items-center justify-between gap-4 bg-surface px-4 py-3 sm:mx-0 sm:rounded-panel sm:px-5;

  corner-shape: superellipse(1.3);
}

.page-header__eyebrow {
  @apply text-sm font-medium text-muted;
}

.page-header__title {
  @apply text-2xl text-ink;
}

.page-header__meta {
  @apply mt-1 text-sm text-muted;
}

.page-header__actions {
  @apply flex shrink-0 items-center gap-2;
}

.page-header--compact .page-header__title {
  @apply text-xl;
}
</style>
