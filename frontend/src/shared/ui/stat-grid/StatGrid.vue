<template>
  <div class="stat-grid"><slot /></div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.stat-grid {
  @apply grid;

  grid-template-columns: repeat(4, minmax(0, 1fr));

  @apply gap-y-20 gap-x-16;
}

@container shell (width < 640px) {
  .stat-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
