<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { WeekWorkouts } from "@/shared/api";
import { formatLocalShortDate } from "@/shared/lib";
import { type ChartPoint, LineChart } from "@/shared/ui";

const props = defineProps<{ weeks: readonly WeekWorkouts[] }>();
const { t } = useI18n();

const x = (i: number) => (100 * i) / Math.max(props.weeks.length - 1, 1);
const points = computed(() =>
  props.weeks.map((w, i): ChartPoint => {
    const n = w.workouts;
    return {
      key: w.week,
      x: x(i),
      value: n,
      date: t("today.week_of", { date: formatLocalShortDate(w.monday) }),
      text: w.complete
        ? t("today.weekly_value", { n }, n)
        : t("today.weekly_value_so_far", { n }, n),
      dashed: !w.complete,
    };
  }),
);
// Whole workouts from 0, in at most four steps.
const ticks = computed(() => {
  const most = Math.max(1, ...props.weeks.map((w) => w.workouts));
  const step = Math.ceil(most / 4);
  return Array.from({ length: Math.ceil(most / step) + 1 }, (_, i) => ({
    value: i * step,
    text: String(i * step),
  }));
});
const labels = computed(() =>
  props.weeks.flatMap((w, i) =>
    i % 4 === 0 ? [{ x: x(i), text: formatLocalShortDate(w.monday) }] : [],
  ),
);
const summary = computed(() => {
  const [first, last] = [props.weeks[0]!, props.weeks.at(-1)!];
  return t("today.weekly_chart", {
    from: formatLocalShortDate(first.monday),
    to: formatLocalShortDate(last.monday),
    first: first.workouts,
    last: last.workouts,
  });
});
</script>

<template>
  <LineChart
    :name="summary"
    :points="points"
    :ticks="ticks"
    :labels="labels"
  />
</template>
