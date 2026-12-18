<script setup lang="ts">
import { computed, ref, useId } from "vue";
import { useI18n } from "vue-i18n";
import type { GapEvent, SeriesPoint } from "@/shared/api";
import { formatLocalShortDate, formatValue } from "@/shared/lib";

const props = defineProps<{
  name: string;
  measure: string;
  series: readonly SeriesPoint[];
  gaps: readonly GapEvent[];
  skipped: number;
}>();
const { t } = useI18n();
const titleId = useId();

// The mockup's geometry (docs/mockups/build_mockups.py, progress_chart): one view box per width.
const variants = [
  { key: "narrow", width: 340, height: 220 },
  { key: "wide", width: 520, height: 260 },
] as const;
const [left, right, top, bottom] = [34, 40, 14, 28];
// 05 asks for grid steps of 5; a wider range takes a coarser step so labels never collide.
const steps = [5, 10, 15, 30, 60, 120, 300, 600];
const maxIntervals = 6;
// Dots stay focusable below 60 points; beyond that the table is the keyboard path (05).
const maxFocusablePoints = 60;

const day = (localDate: string) => Date.parse(localDate) / 86_400_000;
const value = (v: number) =>
  formatValue(v, props.measure, { reps: (s) => s, time: (s) => s });
const shortDate = formatLocalShortDate;

function valueScale(values: number[]) {
  const min = Math.min(...values);
  const max = Math.max(...values);
  for (const step of steps) {
    const lo = step * Math.floor(min / step);
    const hi = Math.max(step * Math.ceil(max / step), lo + step);
    if ((hi - lo) / step <= maxIntervals || step === steps.at(-1))
      return { lo, hi, step };
  }
  throw new Error("unreachable: the last step always returns");
}

// The first session, then the first of every later month; the first goes if a tick crowds it.
function monthTicks(first: string, last: string): string[] {
  const ticks = [first];
  let [year, month] = first.split("-").map(Number) as [number, number];
  for (;;) {
    month = (month % 12) + 1;
    if (month === 1) year++;
    const tick = `${year}-${String(month).padStart(2, "0")}-01`;
    if (tick > last) break;
    ticks.push(tick);
  }
  if (ticks.length > 1 && day(ticks[1]!) - day(ticks[0]!) < 10) ticks.shift();
  return ticks;
}

const pointTitle = (p: SeriesPoint) => {
  const params = { date: shortDate(p.local_date), value: value(p.value) };
  const time = props.measure === "time";
  if (p.is_pr)
    return time
      ? t("exercise_progress.chart_point_pr_time", params)
      : t("exercise_progress.chart_point_pr", params);
  return time
    ? t("exercise_progress.chart_point_time", params)
    : t("exercise_progress.chart_point", params);
};

const summary = computed(() => {
  const first = props.series[0];
  const last = props.series.at(-1);
  if (!first || !last) return "";
  const params = {
    name: props.name,
    from: shortDate(first.local_date),
    to: shortDate(last.local_date),
    first: value(first.value),
    last: value(last.value),
    n: props.series.length,
  };
  return props.measure === "time"
    ? t("exercise_progress.chart_summary_time", params, props.series.length)
    : t("exercise_progress.chart_summary", params, props.series.length);
});

const plots = computed(() => {
  const series = props.series;
  const first = series[0];
  const last = series.at(-1);
  if (!first || !last) return [];
  const { lo, hi, step } = valueScale(series.map((p) => p.value));
  const x0 = day(first.local_date);
  const span = day(last.local_date) - x0;
  return variants.map(({ key, width, height }) => {
    const plotWidth = width - left - right;
    const plotHeight = height - top - bottom;
    const x = (localDate: string) =>
      span === 0
        ? left + plotWidth / 2
        : left + (plotWidth * (day(localDate) - x0)) / span;
    const y = (v: number) => top + (plotHeight * (hi - v)) / (hi - lo);
    const dots = series.map((p) => ({
      key: p.workout_id,
      cx: x(p.local_date),
      cy: y(p.value),
      pr: p.is_pr,
      title: pointTitle(p),
    }));
    return {
      key,
      width,
      height,
      plotTop: top,
      plotHeight,
      gridFrom: left,
      gridTo: left + plotWidth,
      grid: Array.from({ length: (hi - lo) / step + 1 }, (_, i) => ({
        y: y(lo + i * step),
        label: value(lo + i * step),
      })),
      months: monthTicks(first.local_date, last.local_date).map((m) => ({
        key: m,
        x: x(m),
        label: shortDate(m),
      })),
      bands: props.gaps.map((g) => ({
        key: g.from,
        x: x(g.from),
        width: x(g.to) - x(g.from),
        title: t("exercise_progress.chart_gap", {
          days: g.days,
          from: shortDate(g.from),
          to: shortDate(g.to),
        }),
      })),
      line: dots.map((d) => `${d.cx},${d.cy}`).join(" "),
      dots,
      label: {
        x: x(last.local_date) + 10,
        y: y(last.value) + 5,
        text: value(last.value),
      },
    };
  });
});

const focusable = computed(() => props.series.length < maxFocusablePoints);
const active = ref<{ plot: string; index: number } | null>(null);
// Hover shows each dot's own <title>; focus has no native tooltip, so the chart draws one.
function show(plot: string, event: Event) {
  const index = (event.target as Element).getAttribute("data-point");
  active.value = index === null ? null : { plot, index: Number(index) };
}
const hide = () => (active.value = null);
</script>

<template>
  <figure class="chart">
    <div class="chart__legend" aria-hidden="true">
      <span class="chart__key"
        ><span class="chart__swatch"></span
        >{{ t("exercise_progress.legend_total") }}</span
      >
      <span class="chart__key"
        ><span class="chart__swatch chart__swatch--pr"></span
        >{{ t("exercise_progress.legend_pr") }}</span
      >
      <span class="chart__key"
        ><span class="chart__swatch chart__swatch--gap"></span
        >{{ t("exercise_progress.legend_gap") }}</span
      >
    </div>
    <div
      v-for="plot in plots"
      :key="plot.key"
      class="chart__plot"
      :class="{
        'chart__plot--narrow': plot.key === 'narrow',
        'chart__plot--wide': plot.key === 'wide',
      }"
    >
      <svg
        class="chart__svg"
        :viewBox="`0 0 ${plot.width} ${plot.height}`"
        role="img"
        :aria-labelledby="`${titleId}-${plot.key}`"
        @focusin="show(plot.key, $event)"
        @focusout="hide"
      >
        <title :id="`${titleId}-${plot.key}`">{{ summary }}</title>
        <rect
          v-for="band in plot.bands"
          :key="band.key"
          class="chart__gap"
          :x="band.x"
          :y="plot.plotTop"
          :width="band.width"
          :height="plot.plotHeight"
          rx="4"
        >
          <title>{{ band.title }}</title>
        </rect>
        <g v-for="line in plot.grid" :key="line.y">
          <line
            class="chart__grid"
            :x1="plot.gridFrom"
            :x2="plot.gridTo"
            :y1="line.y"
            :y2="line.y"
          />
          <text
            class="chart__axis"
            :x="plot.gridFrom - 8"
            :y="line.y + 4"
            text-anchor="end"
          >
            {{ line.label }}
          </text>
        </g>
        <text
          v-for="month in plot.months"
          :key="month.key"
          class="chart__axis"
          :x="month.x"
          :y="plot.height - 6"
          text-anchor="middle"
        >
          {{ month.label }}
        </text>
        <polyline class="chart__line" :points="plot.line" />
        <circle
          v-for="(dot, i) in plot.dots"
          :key="dot.key"
          class="chart__dot"
          :class="{ 'chart__dot--pr': dot.pr }"
          :cx="dot.cx"
          :cy="dot.cy"
          :r="dot.pr ? 5 : 4"
          :tabindex="focusable ? 0 : undefined"
          :data-point="i"
        >
          <title>{{ dot.title }}</title>
        </circle>
        <text class="chart__label" :x="plot.label.x" :y="plot.label.y">
          {{ plot.label.text }}
        </text>
      </svg>
      <template v-for="(dot, i) in plot.dots" :key="dot.key">
        <p
          v-if="active?.plot === plot.key && active.index === i"
          class="chart__tooltip"
          :class="{
            'chart__tooltip--start': dot.cx < plot.width * 0.3,
            'chart__tooltip--end': dot.cx > plot.width * 0.7,
          }"
          :style="{
            '--x': `${(100 * dot.cx) / plot.width}%`,
            '--y': `${(100 * dot.cy) / plot.height}%`,
          }"
          aria-hidden="true"
        >
          {{ dot.title }}
        </p>
      </template>
    </div>
    <p v-if="skipped > 0" class="chart__note">
      {{ t("exercise_progress.skipped", { n: skipped }, skipped) }}
    </p>
  </figure>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.chart {
  @apply m-0 flex flex-col gap-3;
}

.chart__plot {
  @apply relative;
}

.chart__plot--wide {
  @apply hidden;
}

@media (width >= 48rem) {
  .chart__plot--narrow {
    @apply hidden;
  }

  .chart__plot--wide {
    @apply block;
  }
}

.chart__svg {
  @apply block h-auto w-full overflow-visible;
}

.chart__grid {
  @apply stroke-line;

  stroke-width: 1;
}

.chart__axis {
  @apply fill-muted text-xs tabular-nums;
}

.chart__line {
  @apply fill-none stroke-accent;

  stroke-width: 2;
  stroke-linejoin: round;
  stroke-linecap: round;
}

.chart__dot {
  @apply fill-accent stroke-surface;

  stroke-width: 2;
}

.chart__dot--pr {
  @apply fill-surface stroke-accent;

  stroke-width: 2.5;
}

.chart__gap {
  @apply fill-sunken;
}

.chart__label {
  @apply fill-ink text-sm font-bold;
}

.chart__legend {
  @apply flex flex-wrap items-center gap-4 text-sm text-muted;
}

.chart__key {
  @apply inline-flex items-center gap-2;
}

.chart__swatch {
  @apply inline-block size-3 rounded-md border-2 border-accent bg-accent;
}

.chart__swatch--pr {
  @apply bg-surface;
}

.chart__swatch--gap {
  @apply rounded-sm border-0 bg-sunken;
}

.chart__tooltip {
  @apply pointer-events-none absolute m-0 rounded-md border border-line bg-surface px-2 py-1 text-xs font-bold whitespace-nowrap text-ink shadow-raised;

  left: var(--x);
  top: var(--y);
  translate: -50% calc(-100% - 0.5rem);
}

.chart__tooltip--start {
  translate: -0.75rem calc(-100% - 0.5rem);
}

.chart__tooltip--end {
  translate: calc(-100% + 0.75rem) calc(-100% - 0.5rem);
}

.chart__note {
  @apply text-sm text-muted;
}
</style>
