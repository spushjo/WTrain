<template>
  <div class="action-bar">
    <slot />
    <div v-if="$slots.secondary" class="action-bar__secondary">
      <slot name="secondary" />
    </div>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.action-bar {
  @apply sticky bottom-0 z-20 mt-auto flex flex-col gap-2 bg-surface px-4 py-2 shadow-line-top md:static md:mt-0 md:rounded-panel md:p-5 md:shadow-none;

  corner-shape: superellipse(1.3);
}

.action-bar__secondary {
  @apply grid auto-cols-fr grid-flow-col gap-2;
}
</style>
