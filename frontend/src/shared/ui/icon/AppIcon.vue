<script setup lang="ts">
// Not inlined: browsers refuse <use> from the data: URI Vite would make of so small a file.
import sprite from "./icons.svg?no-inline";
import type { IconName } from "./iconNames";

withDefaults(defineProps<{ name: IconName; size?: number }>(), { size: 24 });
</script>

<template>
  <svg class="icon" :width="size" :height="size" aria-hidden="true">
    <use :href="`${sprite}#icon-${name}`" />
  </svg>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.icon {
  @apply shrink-0;
}
</style>
