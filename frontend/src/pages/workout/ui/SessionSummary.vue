<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { formatChange, formatValue } from "@/shared/lib";
import { AppBadge } from "@/shared/ui";

// One exercise of the workout against its session before (M-10); delta is null for a first session.
export interface SessionSummaryRow {
  id: string;
  name: string;
  measure: string;
  value: number;
  delta: number | null;
  isPR: boolean;
}

defineProps<{ rows: SessionSummaryRow[] }>();
const { t } = useI18n();

function value(row: SessionSummaryRow): string {
  return formatValue(row.value, row.measure, {
    reps: () => t("workout.reps", row.value),
    time: (s) => s,
  });
}

function line(row: SessionSummaryRow): string {
  if (row.delta === null) return value(row);
  return t("workout.summary_change", {
    value: value(row),
    delta: formatChange(row.delta, row.measure),
  });
}
</script>

<template>
  <ul class="session-summary">
    <li v-for="row in rows" :key="row.id" class="session-summary__item">
      <span class="session-summary__name">{{ row.name }}</span>
      <span class="session-summary__change">{{ line(row) }}</span>
      <AppBadge v-if="row.isPR" class="session-summary__badge" variant="pr">{{
        t("workout.new_best")
      }}</AppBadge>
      <AppBadge
        v-else-if="row.delta === null"
        class="session-summary__badge"
        variant="neutral"
        >{{ t("workout.first_session") }}</AppBadge
      >
    </li>
  </ul>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.session-summary {
  @apply m-0 flex list-none flex-col p-0;
}

.session-summary__item {
  @apply flex flex-wrap items-baseline gap-x-3 gap-y-1 border-b border-line py-3 first:pt-0 last:border-b-0 last:pb-0;
}

.session-summary__name {
  @apply w-full font-bold text-ink;
}

.session-summary__change {
  @apply text-ink tabular-nums;
}

.session-summary__badge {
  @apply self-center;
}
</style>
