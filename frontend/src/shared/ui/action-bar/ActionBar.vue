<script setup lang="ts">
// A floating pill under 925 px; aboveTabbar lifts it over the tab bar (Exercise progress).
defineProps<{ aboveTabbar?: boolean }>();
</script>

<template>
  <div class="action-bar" :class="{ 'action-bar--above-tabbar': aboveTabbar }">
    <slot />
    <div v-if="$slots.secondary" class="action-bar__secondary">
      <slot name="secondary" />
    </div>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.action-bar {
  @apply flex flex-col gap-8;
}

.action-bar__secondary {
  @apply grid;

  grid-template-columns: repeat(2, minmax(0, 1fr));

  @apply gap-8;
}

@container shell (width < 925px) {
  .action-bar {
    @apply fixed left-16 right-16 bottom-8;

    z-index: var(--z-tabbar);

    @apply p-8;

    border-radius: calc(var(--size-control-xl) / 2 + var(--spacing-8));
    background: var(--wt-glass);
    backdrop-filter: var(--blur-glass);

    @apply inset-ring-1 inset-ring-glass-border shadow-floating;
  }

  .action-bar--above-tabbar {
    bottom: calc(var(--size-tabbar) + var(--spacing-16));
  }
}
</style>
