<script setup lang="ts">
import { useI18n } from "vue-i18n";

// The sessions the chart leaves out, as they have no total.
defineProps<{ skipped: number }>();
const { t } = useI18n();
</script>

<template>
  <div class="chart-legend" aria-hidden="true">
    <span class="chart-legend__key"
    ><span class="chart-legend__best" />{{
      t("exercise_progress.legend_pr")
    }}</span
    >
    <span class="chart-legend__key"
    ><span class="chart-legend__break" />{{
      t("exercise_progress.legend_gap")
    }}</span
    >
  </div>
  <p v-if="skipped > 0" class="chart-legend">
    {{ t("exercise_progress.skipped", { n: skipped }, skipped) }}
  </p>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.chart-legend {
  @apply flex flex-wrap items-center gap-4 text-xs text-muted;
}

.chart-legend__key {
  @apply inline-flex items-center gap-2;
}

.chart-legend__best {
  @apply inline-block size-2.5 rounded-pill border-2 border-accent bg-surface;
}

.chart-legend__break {
  @apply inline-block w-4 border-t-2 border-dotted border-accent;
}
</style>
