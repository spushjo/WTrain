<script setup lang="ts">
import { useId } from "vue";

defineProps<{
  title?: string;
  meta?: string;
  flush?: boolean;
  // Right under the page header, which it continues.
  joined?: boolean;
  // In the right column of a wide screen.
  aside?: boolean;
}>();
const titleId = useId();
</script>

<template>
  <section
    class="panel"
    :class="{
      'panel--flush': flush,
      'panel--joined': joined,
      'panel--aside': aside,
    }"
    :aria-labelledby="title ? titleId : undefined"
  >
    <div v-if="title" class="panel__header">
      <h2 :id="titleId" class="panel__title">{{ title }}</h2>
      <span v-if="meta" class="panel__meta">{{ meta }}</span>
      <span v-if="$slots.link" class="panel__link"><slot name="link" /></span>
    </div>
    <div class="panel__body"><slot /></div>
    <div v-if="$slots.footer" class="panel__footer">
      <slot name="footer" />
    </div>
  </section>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.panel {
  @apply flex flex-col gap-3 bg-surface px-4 py-5 sm:rounded-panel sm:px-5;

  corner-shape: superellipse(1.3);
}

/* Right under the page header: one surface, so its top corners are square. */
.panel--joined {
  @apply sm:rounded-t-none;
}

/* In the right column of a wide screen a panel is smaller and quieter. */
.panel--aside {
  @apply lg:p-4;
}

.panel--flush {
  @apply bg-transparent p-0;
}

.panel__header {
  @apply flex items-baseline justify-between gap-3;
}

/* A phone with its text enlarged to about 150 % or more (05, "Accessibility"). */
@media (width < 15rem) {
  .panel__header {
    @apply flex-wrap;
  }
}

.panel__title {
  @apply text-xl font-medium text-ink;
}

.panel--aside .panel__title {
  @apply lg:text-sm;
}

.panel__link {
  @apply relative shrink-0 text-sm text-accent hover:text-accent-strong;
}

.panel__meta {
  @apply shrink-0 text-xs text-muted;
}

.panel__body {
  @apply flex flex-col gap-3;
}

.panel__footer {
  @apply flex flex-wrap gap-2;
}
</style>
