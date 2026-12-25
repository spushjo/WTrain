<script setup lang="ts">
// pr marks a new best; every other badge is quiet.
defineProps<{ pr?: boolean }>();
</script>

<template>
  <span class="badge" :class="{ 'badge--pr': pr }">
    <slot />
  </span>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.badge {
  @apply inline-flex items-center gap-1 rounded-pill bg-fill px-2 text-xs whitespace-nowrap text-muted;
}

.badge--pr {
  @apply text-ink;
}
</style>
