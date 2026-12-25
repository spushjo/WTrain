<script setup lang="ts">
defineProps<{ message: string }>();
</script>

<template>
  <div class="empty-state">
    <p class="empty-state__message">{{ message }}</p>
    <div v-if="$slots.default" class="empty-state__actions">
      <slot />
    </div>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.empty-state {
  @apply flex flex-col items-start gap-4;
}

.empty-state__message {
  @apply text-base text-ink;
}

.empty-state__actions {
  @apply flex flex-wrap gap-2;
}
</style>
