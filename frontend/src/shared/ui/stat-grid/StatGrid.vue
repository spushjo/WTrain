<template>
  <div class="stat-grid"><slot /></div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.stat-grid {
  @apply grid grid-cols-2 gap-x-4 gap-y-5 bg-surface px-4 py-5 sm:grid-cols-4 sm:rounded-b-panel sm:px-5;

  corner-shape: superellipse(1.3);
}

/* A phone with its text enlarged to about 150 % or more (05, "Accessibility"). */
@media (width < 15rem) {
  .stat-grid {
    @apply grid-cols-1;
  }
}
</style>
