<script setup lang="ts">
import { computed, useId } from "vue";
import { useI18n } from "vue-i18n";
import type { WeekWorkouts } from "@/shared/api";
import { formatLocalShortDate } from "@/shared/lib";
import { DataTable } from "@/shared/ui";

const props = defineProps<{
  weeks: readonly WeekWorkouts[];
  table?: boolean;
}>();
const { t } = useI18n();
const titleId = useId();

// The mockup's geometry (docs/mockups/generator/screens.py, week_svg): a 340 × 170 view box.
const width = 340;
const height = 170;
const [left, right, top, bottom] = [26, 8, 10, 26];
const plotWidth = width - left - right;
const plotHeight = height - top - bottom;

const chart = computed(() => {
  const weeks = props.weeks;
  const high = Math.max(0, ...weeks.map((w) => w.workouts)) + 1;
  const slot = plotWidth / Math.max(weeks.length, 1);
  const barWidth = Math.min(24, slot * 0.6);
  const y = (v: number) => top + (plotHeight * (high - v)) / high;
  const base = y(0);
  return {
    ticks: Array.from({ length: high + 1 }, (_, v) => ({ v, y: y(v) })),
    bars: weeks.map((w, i) => {
      const cx = left + slot * (i + 0.5);
      const x = cx - barWidth / 2;
      const top = y(w.workouts);
      const r = Math.min(4, base - top);
      const d =
        `M${x},${base} V${top + r} Q${x},${top} ${x + r},${top} ` +
        `H${x + barWidth - r} Q${x + barWidth},${top} ${x + barWidth},${top + r} V${base} Z`;
      const week = formatLocalShortDate(w.monday);
      return {
        key: w.week,
        cx,
        d,
        complete: w.complete,
        label: i % 2 === weeks.length % 2 ? week : null,
        title: w.complete
          ? t("today.weekly_bar", { week, n: w.workouts }, w.workouts)
          : t("today.weekly_bar_so_far", { week, n: w.workouts }, w.workouts),
      };
    }),
  };
});

const first = computed(() => props.weeks[0]);
const last = computed(() => props.weeks.at(-1));
const summary = computed(() =>
  first.value && last.value
    ? t("today.weekly_chart", {
        from: formatLocalShortDate(first.value.monday),
        to: formatLocalShortDate(last.value.monday),
        first: first.value.workouts,
        last: last.value.workouts,
      })
    : "",
);

const columns = computed(() => [
  { key: "week", label: t("today.weekly_week"), date: true },
  { key: "workouts", label: t("today.weekly_workouts"), numeric: true },
]);
const rows = computed(() =>
  props.weeks.map((w) => ({
    id: w.week,
    cells: {
      week: t("today.week_of", { date: formatLocalShortDate(w.monday) }),
      workouts: w.workouts,
    },
  })),
);
</script>

<template>
  <div class="week-bars">
    <DataTable v-if="table" :columns="columns" :rows="rows" />
    <template v-else>
      <svg
        class="week-bars__svg"
        :viewBox="`0 0 ${width} ${height}`"
        role="img"
        :aria-labelledby="titleId"
      >
        <title :id="titleId">{{ summary }}</title>
        <g v-for="tick in chart.ticks" :key="tick.v">
          <line
            class="week-bars__grid"
            :x1="left"
            :x2="left + plotWidth"
            :y1="tick.y"
            :y2="tick.y"
          />
          <text
            class="week-bars__axis"
            :x="left - 8"
            :y="tick.y + 4"
            text-anchor="end"
          >
            {{ tick.v }}
          </text>
        </g>
        <g v-for="bar in chart.bars" :key="bar.key">
          <path
            class="week-bars__bar"
            :class="{ 'week-bars__bar--incomplete': !bar.complete }"
            :d="bar.d"
          >
            <title>{{ bar.title }}</title>
          </path>
          <text
            v-if="bar.label"
            class="week-bars__axis"
            :x="bar.cx"
            :y="height - 6"
            text-anchor="middle"
          >
            {{ bar.label }}
          </text>
        </g>
      </svg>
      <p v-if="last" class="week-bars__note">
        {{ t("today.weekly_note", { n: last.workouts }) }}
      </p>
    </template>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.week-bars {
  @apply flex flex-col gap-8;
}

.week-bars__svg {
  @apply block w-full;

  height: auto;
  overflow: visible;
}

.week-bars__grid {
  @apply stroke-line;

  stroke-width: var(--border-1);
}

.week-bars__axis {
  @apply fill-muted text-num-meta font-numeric;
}

.week-bars__bar {
  @apply fill-accent;

  rx: var(--radius-xs);
}

.week-bars__bar--incomplete {
  @apply fill-surface stroke-accent;

  stroke-width: var(--border-2);
  stroke-dasharray: var(--spacing-4) var(--spacing-2);
}

.week-bars__value {
  @apply fill-ink text-num-meta font-numeric;
}

.week-bars__note {
  @apply text-meta font-body text-muted;
}
</style>
