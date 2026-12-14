<template>
  <div class="stat-grid"><slot /></div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.stat-grid {
  @apply grid grid-cols-2 gap-x-4 gap-y-5;
}

@media (width >= 48rem) {
  .stat-grid {
    @apply grid-cols-4;
  }
}
</style>
