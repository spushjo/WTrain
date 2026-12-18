<script setup lang="ts">
import { useI18n } from "vue-i18n";
import type { DaysSince, ExerciseRef } from "@/shared/api";
import { formatLocalShortDate, formatValue } from "@/shared/lib";
import { AppBadge } from "@/shared/ui";

const props = defineProps<{
  items: readonly DaysSince[];
  notTrained: readonly ExerciseRef[];
  nextId: string | null;
  measureOf: (exerciseId: string) => string;
}>();
const { t } = useI18n();

function last(item: DaysSince): string {
  const date = formatLocalShortDate(item.last_local_date);
  return formatValue(item.last_value, props.measureOf(item.exercise_id), {
    reps: (value) => t("today.since_last", { date, value }),
    time: (value) => t("today.since_last_time", { date, value }),
  });
}
</script>

<template>
  <ul class="since-list">
    <li v-for="item in items" :key="item.exercise_id" class="since-list__item">
      <span>
        <span class="since-list__name"
          >{{ item.name }}
          <AppBadge v-if="item.exercise_id === nextId">{{
            t("today.next_badge")
          }}</AppBadge></span
        >
        <span class="since-list__last">{{ last(item) }}</span>
      </span>
      <span class="since-list__days"
        ><template v-if="item.days > 0">{{ item.days }}</template
        ><span class="since-list__days-unit">{{
          t("today.since_days", item.days)
        }}</span></span
      >
    </li>
    <li
      v-for="item in notTrained"
      :key="item.exercise_id"
      class="since-list__item"
    >
      <span>
        <span class="since-list__name">{{ item.name }}</span>
        <span class="since-list__last">{{ t("today.not_trained") }}</span>
      </span>
    </li>
  </ul>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.since-list {
  @apply m-0 flex list-none flex-col p-0;
}

.since-list__item {
  @apply flex min-h-12 items-center justify-between gap-3 border-b border-line py-2 last:border-b-0;
}

.since-list__name {
  @apply font-bold text-ink;
}

.since-list__last {
  @apply block text-sm text-muted;
}

.since-list__days {
  @apply text-right text-xl font-bold text-ink tabular-nums;
}

.since-list__days-unit {
  @apply ml-1 text-sm font-regular text-muted;
}
</style>
