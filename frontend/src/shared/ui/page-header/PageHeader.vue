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
  @apply flex min-h-14 items-center justify-between gap-3 bg-surface px-4 py-2 shadow-line sm:rounded-t-panel sm:px-5 sm:py-3;

  corner-shape: superellipse(1.3);
}

.page-header__eyebrow {
  @apply text-xs text-muted;
}

.page-header__title {
  @apply text-xl font-medium text-ink;
}

.page-header__meta {
  @apply text-xs text-muted;
}

.page-header__actions {
  @apply flex shrink-0 items-center gap-2;
}

/* A phone with its text enlarged to about 150 % or more (05, "Accessibility"). */
@media (width < 15rem) {
  .page-header {
    @apply flex-wrap;
  }

  .page-header__actions {
    @apply shrink flex-wrap;
  }
}

.page-header--compact {
  @apply max-sm:order-first max-sm:min-h-15 max-sm:sticky max-sm:top-0 max-sm:z-20 max-sm:bg-header max-sm:shadow-header;
}

/* As the action bar: where the screen is this short, neither stays. */
@media (height <= 24rem) and (width < 40rem) {
  .page-header--compact {
    @apply max-sm:static;
  }
}
</style>
