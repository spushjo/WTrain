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
  @apply flex items-start justify-between gap-12 pt-4 px-20 pb-8;
}

.page-header__eyebrow {
  @apply text-meta font-body text-muted;
}

.page-header__title {
  @apply text-title font-body text-ink;
}

.page-header__meta {
  @apply mt-2 text-meta font-body text-muted;
}

.page-header__actions {
  @apply flex flex-none items-center gap-8;
}

.page-header--compact .page-header__title {
  @apply text-heading font-body;
}

@container shell (width < 640px) {
  .page-header {
    @apply pt-16 px-16 pb-8;
  }
}
</style>
