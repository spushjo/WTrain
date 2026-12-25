<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { formatValue } from "@/shared/lib";

defineProps<{
  targets: readonly number[];
  measure: string;
  // Names the list when its sets are not targets but logged.
  label?: string;
  // Where each set stands in its exercise, when some may be missing.
  positions?: readonly number[];
}>();
const { t } = useI18n();

const value = (n: number, measure: string) =>
  formatValue(n, measure, { reps: (v) => v, time: (v) => v });
</script>

<template>
  <ol class="target-sets" :aria-label="label ?? t('target_sets.label')">
    <li v-for="(target, i) in targets" :key="i" class="target-sets__set">
      <span class="target-sets__index">{{
        t("target_sets.set", { n: (positions?.[i] ?? i) + 1 })
      }}</span>
      <span class="target-sets__reps">{{ value(target, measure) }}</span>
    </li>
  </ol>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.target-sets {
  @apply m-0 grid list-none gap-2 p-0;

  grid-template-columns: repeat(auto-fit, minmax(2.75rem, 1fr));
}

.target-sets__set {
  @apply flex flex-col items-center rounded-field bg-field py-2 shadow-field-line;
}

.target-sets__index {
  @apply text-xs text-muted;
}

.target-sets__reps {
  @apply text-xl font-medium text-ink tabular-nums;
}
</style>
