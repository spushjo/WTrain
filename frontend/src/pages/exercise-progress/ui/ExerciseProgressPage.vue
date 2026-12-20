<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, nextTick, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute } from "vue-router";
import { exerciseAnalyticsQuery, NextTarget } from "@/entities/analytics";
import { useStartWorkout } from "@/features/start-workout";
import { type ExerciseAnalytics, messageKeyOf } from "@/shared/api";
import {
  formatChange,
  formatLocalShortDate,
  formatSigned,
  formatValue,
  icons,
  useShellRail,
} from "@/shared/lib";
import {
  ActionBar,
  AppButton,
  AppPanel,
  AppSkeleton,
  DataTable,
  EmptyState,
  ErrorState,
  FormMessage,
  PageHeader,
  StatGrid,
  StatValue,
} from "@/shared/ui";
import ProgressChart from "./ProgressChart.vue";
import TrendNote from "./TrendNote.vue";

const { t } = useI18n();
const route = useRoute();
const exerciseId = computed(() => String(route.params.id));
const analytics = useQuery(
  computed(() => exerciseAnalyticsQuery(exerciseId.value)),
);
const { start, busy, error } = useStartWorkout();
const rail = useShellRail();
const chartHidden = ref(false);
const sessionsTable = ref<{ $el: HTMLElement } | null>(null);

const data = computed(() => analytics.data.value);
const series = computed(() => data.value?.series ?? []);
const measure = computed(() => data.value?.exercise.measure ?? "reps");
const timed = computed(() => measure.value === "time");
const value = (v: number) =>
  formatValue(v, measure.value, { reps: (s) => s, time: (s) => s });
const reps = (v: number) =>
  formatValue<{ value: string; unit?: string }>(v, measure.value, {
    reps: (s) => ({ value: s, unit: t("exercise_progress.reps") }),
    time: (s) => ({ value: s, unit: undefined }),
  });
const signed = (delta: number) => formatChange(delta, measure.value);

const meta = computed(() => {
  const e = data.value?.exercise;
  if (!e) return undefined;
  const side =
    e.laterality === "unilateral"
      ? t("exercise_progress.per_side")
      : t("exercise_progress.both_sides");
  const counted = timed.value
    ? t("exercise_progress.counted_time")
    : t("exercise_progress.counted_reps");
  const first = series.value[0];
  if (!first) return t("exercise_progress.meta", { side, measure: counted });
  const n = series.value.length;
  return t(
    "exercise_progress.meta_sessions",
    { side, measure: counted, n, date: formatLocalShortDate(first.local_date) },
    n,
  );
});

// 05, "Exercise progress": the four stats of the header.
const lastVsPrevious = computed(() => {
  const [previous, last] = series.value.slice(-2);
  if (!previous || !last) return null;
  const delta = last.value - previous.value;
  if (delta === 0)
    return { text: t("exercise_progress.same_as_previous"), trend: undefined };
  return {
    text: t("exercise_progress.vs_previous", { delta: signed(delta) }),
    trend: delta > 0 ? ("positive" as const) : ("negative" as const),
  };
});

const reliabilityWord = (a: ExerciseAnalytics) =>
  a.trend.reliability === "established"
    ? t("exercise_progress.established")
    : t("exercise_progress.tentative");

const columns = computed(() => [
  { key: "date", label: t("exercise_progress.col_date"), date: true },
  { key: "sets", label: t("exercise_progress.col_sets"), numeric: true },
  {
    key: "total",
    label: timed.value
      ? t("exercise_progress.col_total_time")
      : t("exercise_progress.col_total"),
    numeric: true,
  },
  { key: "change", label: t("exercise_progress.col_change"), numeric: true },
  { key: "note", label: t("exercise_progress.col_note") },
]);
const rows = computed(() => {
  const gaps = data.value?.gaps.events ?? [];
  return series.value.map((p, i) => {
    const gap = gaps.find((g) => g.to === p.local_date);
    const notes = [
      ...(i === 0 ? [t("exercise_progress.note_first")] : []),
      ...(p.is_pr ? [t("exercise_progress.note_pr")] : []),
      ...(gap ? [t("exercise_progress.note_gap", { days: gap.days })] : []),
    ];
    const previous = series.value[i - 1];
    return {
      id: p.workout_id,
      gap: Boolean(gap),
      cells: {
        date: formatLocalShortDate(p.local_date),
        sets: p.work_sets,
        total: value(p.value),
        change: previous ? signed(p.value - previous.value) : "",
        note: notes.join(" · "),
      },
    };
  });
});

// 03-analytics.md, M-08: this exercise's long gaps, then the pooled aggregate or why there is none.
const breaks = computed(() => {
  const a = data.value;
  if (!a) return [];
  const exercise = a.exercise.name.toLocaleLowerCase();
  const lines = a.gaps.events.map((g) => {
    const params = {
      days: g.days,
      exercise,
      before: value(g.value_before),
      after: value(g.value_after),
    };
    if (g.delta > 0) return t("exercise_progress.gap_beat", params);
    if (g.delta < 0) return t("exercise_progress.gap_dropped", params);
    return t("exercise_progress.gap_matched", params);
  });
  const aggregate = a.gaps.aggregate;
  lines.push(
    aggregate
      ? t("exercise_progress.gap_aggregate", {
          long: formatSigned(aggregate.median_pct_after_long_gap ?? 0, 1),
          normal: formatSigned(aggregate.median_pct_after_normal_gap ?? 0, 1),
        })
      : t(
          "exercise_progress.gap_too_few",
          { count: a.gaps.event_count },
          a.gaps.event_count,
        ),
  );
  return lines;
});

async function toggleTable() {
  chartHidden.value = !chartHidden.value;
  if (!chartHidden.value) return;
  await nextTick();
  sessionsTable.value?.$el.focus();
}
</script>

<template>
  <div class="exercise-progress-page">
    <PageHeader
      :title="data?.exercise.name ?? t('exercise_progress.title')"
      :eyebrow="t('exercises.title')"
      :meta="meta"
    >
      <template v-if="data && series.length === 0" #actions>
        <AppButton
          variant="secondary"
          :to="{ name: 'exercise-edit', params: { id: data.exercise.id } }"
          :aria-label="t('exercises.edit_label', { name: data.exercise.name })"
        >
          {{ t("exercises.edit") }}
        </AppButton>
      </template>
    </PageHeader>
    <AppPanel v-if="analytics.isPending.value">
      <AppSkeleton />
    </AppPanel>
    <AppPanel v-else-if="!data">
      <ErrorState
        :error="analytics.error.value"
        :busy="analytics.isFetching.value"
        @retry="analytics.refetch()"
      />
    </AppPanel>
    <AppPanel v-else-if="series.length === 0">
      <EmptyState :message="t('exercise_progress.no_sessions')">
        <AppButton variant="primary" :busy="busy" @click="start(data.exercise)">
          {{ t("exercise_progress.log_now") }}
        </AppButton>
      </EmptyState>
      <FormMessage v-if="error">{{ t(messageKeyOf(error)) }}</FormMessage>
    </AppPanel>
    <template v-else>
      <ActionBar above-tabbar>
        <template #secondary>
          <AppButton variant="secondary" large @click="toggleTable">
            <svg
              class="exercise-progress-page__icon"
              viewBox="0 0 24 24"
              width="20"
              height="20"
              fill="none"
              stroke="currentColor"
              stroke-width="2.3"
              stroke-linecap="round"
              stroke-linejoin="round"
              aria-hidden="true"
            >
              <path
                v-for="d in icons[chartHidden ? 'chart' : 'table']"
                :key="d"
                :d="d"
              />
            </svg>
            {{
              chartHidden
                ? t("exercise_progress.show_chart")
                : t("exercise_progress.show_table")
            }}
          </AppButton>
          <AppButton
            variant="secondary"
            large
            :to="{ name: 'exercise-edit', params: { id: data.exercise.id } }"
            :aria-label="
              t('exercises.edit_label', { name: data.exercise.name })
            "
          >
            <svg
              class="exercise-progress-page__icon"
              viewBox="0 0 24 24"
              width="20"
              height="20"
              fill="none"
              stroke="currentColor"
              stroke-width="2.3"
              stroke-linecap="round"
              stroke-linejoin="round"
              aria-hidden="true"
            >
              <path v-for="d in icons.edit" :key="d" :d="d" />
            </svg>
            {{ t("exercises.edit") }}
          </AppButton>
        </template>
      </ActionBar>
      <AppPanel>
        <StatGrid>
          <StatValue
            v-if="data.prs.current"
            :label="t('exercise_progress.best_session')"
            :value="reps(data.prs.current.value).value"
            :unit="reps(data.prs.current.value).unit"
            :delta="formatLocalShortDate(data.prs.current.local_date)"
          />
          <StatValue
            :label="t('exercise_progress.last_session')"
            :value="reps(series.at(-1)!.value).value"
            :unit="reps(series.at(-1)!.value).unit"
            :delta="lastVsPrevious?.text"
            :trend="lastVsPrevious?.trend"
          />
          <StatValue
            :label="t('exercise_progress.days_since')"
            :value="data.days_since ?? 0"
            :delta="formatLocalShortDate(series.at(-1)!.local_date)"
          />
          <StatValue
            v-if="data.trend.shown"
            :label="t('exercise_progress.typical_change')"
            :value="formatSigned(data.trend.slope_per_week ?? 0, 1)"
            :unit="t('exercise_progress.a_week')"
            :delta="reliabilityWord(data)"
          />
          <StatValue
            v-else
            :label="t('exercise_progress.typical_change')"
            :value="t('exercise_progress.not_enough_data')"
            :delta="t('exercise_progress.needs_sessions')"
          />
        </StatGrid>
      </AppPanel>
      <AppPanel :title="t('exercise_progress.chart_title')">
        <ProgressChart
          v-if="!chartHidden"
          :name="data.exercise.name"
          :measure="measure"
          :series="series"
          :gaps="data.gaps.events"
          :skipped="data.skipped_sessions"
        />
        <TrendNote
          :trend="data.trend"
          :measure="measure"
          :sessions="series.length"
        />
      </AppPanel>
      <AppPanel :title="t('exercise_progress.sessions_title')">
        <DataTable
          ref="sessionsTable"
          tabindex="-1"
          :aria-label="t('exercise_progress.sessions_title')"
          :columns="columns"
          :rows="rows"
        />
      </AppPanel>
      <!-- From 1240 px these two stand in the shell's rail; below it they follow the feed. -->
      <Teleport :to="rail.to" :disabled="rail.disabled" defer>
        <AppPanel
          v-if="data.next_target"
          rail
          :title="t('exercise_progress.next_title')"
        >
          <NextTarget
            :next="data.next_target"
            :measure="measure"
            :label="t('exercise_progress.target_label')"
          />
        </AppPanel>
        <AppPanel rail :title="t('exercise_progress.breaks_title')">
          <ul class="exercise-progress-page__breaks">
            <li
              v-for="(line, i) in breaks"
              :key="line"
              class="exercise-progress-page__break"
              :class="{
                'exercise-progress-page__break--meta': i === breaks.length - 1,
              }"
            >
              {{ line }}
            </li>
          </ul>
        </AppPanel>
      </Teleport>
    </template>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.exercise-progress-page {
  @apply flex flex-col gap-8;
}

.exercise-progress-page__icon {
  @apply block flex-none;
}

.exercise-progress-page__breaks {
  @apply flex flex-col gap-8;
}

.exercise-progress-page__break {
  @apply text-body font-body text-ink;
}

.exercise-progress-page__break--meta {
  @apply text-meta font-body text-muted;
}

/* The action pill floats above the tab bar under 925 px; keep the last island clear of it. */
@container shell (width < 925px) {
  .exercise-progress-page {
    padding-bottom: calc(var(--size-control-xl) + var(--spacing-24));
  }
}
</style>
