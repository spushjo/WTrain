<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { GapEvent, SeriesPoint } from "@/shared/api";
import { formatLocalShortDate, formatValue } from "@/shared/lib";
import { type ChartPoint, LineChart } from "@/shared/ui";

const props = defineProps<{
  name: string;
  measure: string;
  series: readonly SeriesPoint[];
  // What "Sessions" notes about each session of the series, "" for nothing.
  notes: readonly string[];
  gaps: readonly GapEvent[];
  skipped: number;
}>();
const { t } = useI18n();

const day = (localDate: string) => Date.parse(localDate) / 86_400_000;
const value = (v: number) =>
  formatValue(v, props.measure, { reps: (s) => s, time: (s) => s });

const span = computed(() => {
  const from = day(props.series[0]!.local_date);
  return { from, days: day(props.series.at(-1)!.local_date) - from };
});
// By date; a single day stands in the middle.
const x = (localDate: string) =>
  span.value.days === 0
    ? 50
    : (100 * (day(localDate) - span.value.from)) / span.value.days;

const points = computed(() =>
  props.series.map(
    (p, i): ChartPoint => ({
      key: p.workout_id,
      x: x(p.local_date),
      value: p.value,
      date: [formatLocalShortDate(p.local_date), props.notes[i]]
        .filter(Boolean)
        .join(" · "),
      text: formatValue(p.value, props.measure, {
        reps: (s) => t("exercise_progress.chart_value", { value: s }),
        time: (s) => s,
      }),
      best: p.is_pr,
      dashed:
        p.local_date !== props.series[i - 1]?.local_date &&
        props.gaps.some((g) => g.to === p.local_date),
    }),
  ),
);

// Steps of 5; a range that needs more than six takes the first coarser step that fits (05).
const ticks = computed(() => {
  const values = props.series.map((p) => p.value);
  const [min, max] = [Math.min(...values), Math.max(...values)];
  const steps = [5, 10, 15, 30, 60, 120, 300, 600];
  const low = (step: number) => step * Math.floor(min / step);
  const count = (step: number) =>
    Math.max(1, Math.ceil((max - low(step)) / step));
  const step = steps.find((s) => count(s) <= 6) ?? steps.at(-1)!;
  return Array.from({ length: count(step) + 1 }, (_, i) => {
    const v = low(step) + i * step;
    return { value: v, text: value(v) };
  });
});

// The first of each month; over a longer time, of every second or third one, so they stay apart.
const labels = computed(() => {
  const last = props.series.at(-1)!.local_date;
  const months: string[] = [];
  let [year, month] = props.series[0]!.local_date.split("-").map(Number) as [
    number,
    number,
  ];
  for (;;) {
    month = (month % 12) + 1;
    if (month === 1) year++;
    const first = `${year}-${String(month).padStart(2, "0")}-01`;
    if (first > last) break;
    months.push(first);
  }
  const every = Math.ceil(months.length / 6);
  return months
    .filter((_, i) => i % every === 0)
    .map((m) => ({ x: x(m), text: formatLocalShortDate(m) }));
});

const summary = computed(() => {
  const [first, last] = [props.series[0]!, props.series.at(-1)!];
  const n = props.series.length;
  const params = {
    name: props.name,
    from: formatLocalShortDate(first.local_date),
    to: formatLocalShortDate(last.local_date),
    first: value(first.value),
    last: value(last.value),
    n,
  };
  return props.measure === "time"
    ? t("exercise_progress.chart_summary_time", params, n)
    : t("exercise_progress.chart_summary", params, n);
});
</script>

<template>
  <LineChart
    :name="summary"
    :points="points"
    :ticks="ticks"
    :labels="labels"
    tall
  />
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
