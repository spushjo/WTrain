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
  @apply fixed inset-x-0 bottom-0 z-30 flex flex-col gap-3 border-t border-line bg-surface px-4 pt-3 pb-5;
}

.action-bar__secondary {
  @apply grid grid-cols-2 gap-3;
}

@media (width >= 64rem) {
  .action-bar {
    @apply static border-0 bg-transparent p-0;
  }
}
</style>
