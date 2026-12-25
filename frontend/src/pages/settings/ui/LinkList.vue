<script setup lang="ts">
import type { RouteLocationRaw } from "vue-router";
import { AppIcon } from "@/shared/ui";

defineProps<{ items: { to: RouteLocationRaw; label: string }[] }>();
</script>

<template>
  <ul class="link-list">
    <li v-for="item in items" :key="item.label">
      <RouterLink class="link-list__link" :to="item.to">
        {{ item.label }}
        <AppIcon class="link-list__icon" name="chevron-right" />
      </RouterLink>
    </li>
  </ul>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.link-list {
  @apply -mx-2 flex flex-col;
}

.link-list__link {
  @apply flex h-12 items-center justify-between rounded-pill px-2 text-base text-ink hover:bg-selected;
}

.link-list__icon {
  @apply text-muted;
}
</style>
