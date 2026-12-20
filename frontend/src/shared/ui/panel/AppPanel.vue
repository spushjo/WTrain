<script setup lang="ts">
import { useId } from "vue";

defineProps<{
  title?: string;
  meta?: string;
  hero?: boolean;
  flush?: boolean;
  // A 300 px widget for the shell's rail.
  rail?: boolean;
}>();
const titleId = useId();
</script>

<template>
  <section
    class="panel"
    :class="{
      'panel--hero': hero,
      'panel--flush': flush,
      'panel--rail': rail,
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
  @apply flex flex-col gap-12 rounded-island bg-surface p-20;

  corner-shape: superellipse(1.3);
}

.panel__header {
  @apply flex items-baseline justify-between gap-12;
}

.panel__title {
  @apply text-heading font-body text-ink;
}

.panel__meta {
  @apply text-meta font-body text-muted;
}

.panel__link {
  @apply ml-auto text-label font-body;
}

.panel__body {
  @apply flex flex-col gap-12;
}

.panel__footer {
  @apply flex flex-wrap gap-8;
}

.panel--hero {
  @apply gap-16;
}

.panel--hero .panel__title {
  @apply text-title font-body;
}

.panel--rail {
  @apply p-16 gap-12;
}

.panel--rail .panel__title {
  @apply text-label font-body;
}

.panel--flush {
  padding: 0;

  @apply bg-transparent;
}

@container shell (width < 640px) {
  .panel {
    border-radius: 0;

    @apply p-16;
  }

  .panel--flush {
    padding: 0;
  }
}
</style>
