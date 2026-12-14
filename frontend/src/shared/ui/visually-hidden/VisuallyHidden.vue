<template>
  <span class="visually-hidden"><slot /></span>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.visually-hidden {
  @apply sr-only;
}
</style>
