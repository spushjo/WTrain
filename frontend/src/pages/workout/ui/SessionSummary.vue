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
      <span class="session-summary__text">
        <span class="session-summary__name">{{ row.name }}</span>
        <span class="session-summary__change">{{ line(row) }}</span>
      </span>
      <AppBadge
        v-if="row.isPR"
        class="session-summary__badge"
        variant="pr"
        icon="new-best"
      >{{ t("workout.new_best") }}</AppBadge
      >
      <AppBadge v-else-if="row.delta === null" class="session-summary__badge">{{
        t("workout.first_session")
      }}</AppBadge>
    </li>
  </ul>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.session-summary {
  @apply flex flex-col gap-12;
}

.session-summary__item {
  @apply flex items-center justify-between gap-12;

  min-height: var(--size-row);
}

.session-summary__text {
  @apply flex flex-col;

  min-width: 0;
}

.session-summary__name {
  @apply text-body font-body text-ink;
}

.session-summary__change {
  @apply text-meta font-body text-muted;
}

.session-summary__badge {
  @apply flex-none;
}
</style>
