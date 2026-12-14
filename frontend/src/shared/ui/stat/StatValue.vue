<script setup lang="ts">
defineProps<{
  label: string;
  value: string | number;
  unit?: string;
  delta?: string;
  trend?: "positive" | "negative";
  hero?: boolean;
}>();
</script>

<template>
  <div class="stat" :class="{ 'stat--hero': hero }">
    <span class="stat__label">{{ label }}</span>
    <span class="stat__value"
      >{{ value }}<span v-if="unit" class="stat__unit">{{ unit }}</span></span
    >
    <span
      v-if="delta"
      class="stat__delta"
      :class="{
        'stat__delta--positive': trend === 'positive',
        'stat__delta--negative': trend === 'negative',
      }"
      >{{ delta }}</span
    >
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.stat {
  @apply flex flex-col gap-1;
}

.stat__label {
  @apply text-sm text-muted;
}

.stat__value {
  @apply text-3xl font-bold text-ink;
}

.stat__unit {
  @apply ml-1 text-base font-regular text-muted;
}

.stat__delta {
  @apply text-sm font-bold text-muted;
}

.stat__delta--positive {
  @apply text-positive;
}

.stat__delta--negative {
  @apply text-negative;
}

.stat--hero .stat__value {
  @apply text-hero;
}
</style>
