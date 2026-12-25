<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { formatChange, formatValue } from "@/shared/lib";
import { AppBadge, StatValue } from "@/shared/ui";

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

function change(row: SessionSummaryRow): string | undefined {
  if (row.delta === null) return undefined;
  return t("workout.summary_change", {
    delta: formatChange(row.delta, row.measure),
  });
}
</script>

<template>
  <ul class="session-summary">
    <li v-for="row in rows" :key="row.id" class="session-summary__item">
      <StatValue
        :label="row.name"
        :value="
          formatValue(row.value, row.measure, { reps: (n) => n, time: (s) => s })
        "
        :unit="row.measure === 'time' ? undefined : t('workout.reps_unit')"
        :delta="change(row)"
      />
      <AppBadge v-if="row.isPR" class="session-summary__badge" pr>{{
        t("workout.new_best")
      }}</AppBadge>
      <AppBadge
        v-else-if="row.delta === null"
        class="session-summary__badge"
      >{{ t("workout.first_session") }}</AppBadge
      >
    </li>
  </ul>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.session-summary {
  @apply m-0 grid list-none grid-cols-2 gap-x-4 gap-y-5 p-0;
}

.session-summary__item {
  @apply flex min-w-0 flex-col;
}

.session-summary__badge {
  @apply mt-2 self-start;
}
</style>
