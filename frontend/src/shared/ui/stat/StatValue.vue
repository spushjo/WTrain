<script setup lang="ts">
import { computed } from "vue";
import { icons } from "@/shared/lib";

// A trend arrow beside the signed number, so a change is not told by colour alone (05, "Accessibility").
const props = defineProps<{
  label: string;
  value: string | number;
  unit?: string;
  delta?: string;
  trend?: "positive" | "negative";
  hero?: boolean;
}>();
const trendPaths = computed(() => (props.trend === "negative" ? icons["trend-down"] : icons["trend-up"]));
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
    >
      <svg
        v-if="trend"
        class="stat__icon"
        viewBox="0 0 24 24"
        width="16"
        height="16"
        fill="none"
        stroke="currentColor"
        stroke-width="2.1"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
      >
        <path v-for="d in trendPaths" :key="d" :d="d" />
      </svg>
      {{ delta }}</span
    >
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.stat__icon {
  @apply block flex-none;
}

.stat {
  @apply flex flex-col gap-2;

  min-width: 0;
}

.stat__label {
  @apply text-meta font-body text-muted;
}

.stat__value {
  @apply text-num-stat font-numeric text-ink tabular-nums;
}

.stat__unit {
  @apply ml-4 text-body-small font-body text-muted;
}

.stat__delta {
  @apply inline-flex items-center gap-4 text-meta-strong font-body text-muted;
}

.stat__delta--positive {
  @apply text-positive;
}

.stat__delta--negative {
  @apply text-negative;
}

.stat--hero .stat__value {
  @apply text-num-hero font-numeric;
}

.stat--hero .stat__label {
  @apply text-label font-body text-ink;
}
</style>
