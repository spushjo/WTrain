<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { dashboardQuery, InsightList, TargetSets } from "@/entities/analytics";
import { exercisesQuery } from "@/entities/exercise";
import { profileQuery } from "@/entities/owner";
import { activeWorkoutQuery } from "@/entities/workout";
import { ExercisePicker } from "@/features/pick-exercise";
import { useStartWorkout } from "@/features/start-workout";
import { type NextSession, messageKeyOf } from "@/shared/api";
import { formatLocalLongDate, formatTime, formatValue } from "@/shared/lib";
import {
  AppButton,
  AppPanel,
  AppSkeleton,
  EmptyState,
  ErrorState,
  FormMessage,
  PageHeader,
  StatValue,
} from "@/shared/ui";
import FirstRunChecklist from "./FirstRunChecklist.vue";
import SinceList from "./SinceList.vue";
import WeekBars from "./WeekBars.vue";

const { t } = useI18n();
const active = useQuery(activeWorkoutQuery);
const exercises = useQuery(exercisesQuery(false));
const profile = useQuery(profileQuery);
const dashboard = useQuery(dashboardQuery);
const { start, busy, error } = useStartWorkout();
const picking = ref(false);
const weeklyTable = ref(false);

const workout = computed(() => active.data.value?.workout ?? null);
const items = computed(() => exercises.data.value?.items ?? []);
const data = computed(() => dashboard.data.value);
// Resume needs only the active workout, so it shows offline without the rest (ADR-0007).
const loading = computed(
  () =>
    active.isPending.value ||
    (!workout.value &&
      (exercises.isPending.value || dashboard.isPending.value)),
);
const failed = computed(
  () =>
    active.error.value ??
    (workout.value ? null : (dashboard.error.value ?? exercises.error.value)),
);
const firstRun = computed(
  () => !workout.value && data.value?.first_run.has_workouts === false,
);
const next = computed(() => data.value?.next_session ?? null);
const nextExercise = computed(() =>
  items.value.find((e) => e.id === next.value?.exercise_id),
);

const measureOf = (exerciseId: string) =>
  items.value.find((e) => e.id === exerciseId)?.measure ?? "reps";

const activeMeta = computed(() => {
  const w = workout.value;
  const zone = profile.data.value?.time_zone;
  if (!w || !zone) return "";
  return t("today.active_meta", {
    time: formatTime(w.started_at, zone),
    exercises: w.exercises.map((e) => e.exercise_name).join(", "),
  });
});

// 05, "Today": the hero number, its unit and the reason line, in m:ss for a timed exercise.
function target(n: NextSession) {
  const sets = n.per_set.length;
  return formatValue(n.target_total, measureOf(n.exercise_id), {
    reps: (value) => ({ value, unit: t("today.target_unit", { sets }) }),
    time: (value) => ({ value, unit: t("today.target_unit_time", { sets }) }),
  });
}

function reason(n: NextSession): string {
  const measure = measureOf(n.exercise_id);
  const last = formatValue(n.last_value, measure, {
    reps: (v) => v,
    time: (v) => v,
  });
  switch (n.reason_key) {
    case "ns.reason.best_of_last3":
      return t("ns.reason.best_of_last3", { last });
    case "ns.reason.reentry":
      return t("ns.reason.reentry", { last });
    default:
      return measure === "time"
        ? t("ns.reason.last_plus_one_time", { last })
        : t("ns.reason.last_plus_one", { last });
  }
}

function retry() {
  void active.refetch();
  void exercises.refetch();
  void dashboard.refetch();
}
</script>

<template>
  <div class="today-page">
    <PageHeader
      :title="t('today.title')"
      :eyebrow="data ? formatLocalLongDate(data.local_date) : undefined"
    />
    <AppPanel v-if="loading" hero>
      <AppSkeleton />
    </AppPanel>
    <AppPanel v-else-if="failed" hero>
      <ErrorState
        :error="failed"
        :busy="
          active.isFetching.value ||
          exercises.isFetching.value ||
          dashboard.isFetching.value
        "
        @retry="retry"
      />
    </AppPanel>
    <AppPanel v-else-if="firstRun && data" :title="t('today.checklist_title')">
      <FirstRunChecklist
        :has-exercises="data.first_run.has_exercises"
        @start="picking = true"
      />
      <FormMessage v-if="error">{{ t(messageKeyOf(error)) }}</FormMessage>
    </AppPanel>
    <div v-else class="today-page__columns">
      <div class="today-page__column today-page__column--wide">
        <AppPanel v-if="workout" hero :title="t('today.active_title')">
          <p class="today-page__meta">{{ activeMeta }}</p>
          <AppButton
            class="today-page__action"
            variant="primary"
            large
            :to="{ name: 'log', params: { id: workout.id } }"
          >
            {{ t("today.resume") }}
          </AppButton>
        </AppPanel>
        <AppPanel
          v-else-if="next && nextExercise"
          hero
          :title="t('today.next_title', { name: next.name })"
          :meta="
            t(
              'today.days_since_meta',
              { days: next.days_since_last },
              next.days_since_last,
            )
          "
        >
          <StatValue
            hero
            :label="t('today.target_label')"
            :value="target(next).value"
            :unit="target(next).unit"
            :delta="reason(next)"
          />
          <TargetSets
            :targets="next.per_set"
            :measure="measureOf(next.exercise_id)"
          />
          <FormMessage v-if="error">{{ t(messageKeyOf(error)) }}</FormMessage>
          <template #footer>
            <AppButton
              variant="primary"
              large
              :busy="busy"
              @click="start(nextExercise)"
            >
              {{ t("today.start", { name: next.name.toLocaleLowerCase() }) }}
            </AppButton>
            <AppButton variant="secondary" large @click="picking = true">
              {{ t("today.choose_another") }}
            </AppButton>
          </template>
        </AppPanel>
        <AppPanel
          v-else-if="items.length > 0"
          hero
          :title="t('today.pick_title')"
        >
          <FormMessage v-if="error">{{ t(messageKeyOf(error)) }}</FormMessage>
          <AppButton
            class="today-page__action"
            variant="secondary"
            large
            @click="picking = true"
          >
            {{ t("today.choose_another") }}
          </AppButton>
        </AppPanel>
        <AppPanel v-else hero>
          <EmptyState :message="t('today.no_exercises')">
            <AppButton variant="primary" :to="{ name: 'exercise-new' }">
              {{ t("exercises.new") }}
            </AppButton>
          </EmptyState>
        </AppPanel>
        <AppPanel v-if="dashboard.error.value && !data">
          <ErrorState
            :error="dashboard.error.value"
            :busy="dashboard.isFetching.value"
            @retry="dashboard.refetch()"
          />
        </AppPanel>
        <AppPanel
          v-if="
            data &&
            (data.days_since.length > 0 ||
              (next?.not_trained_yet.length ?? 0) > 0)
          "
          :title="t('today.since_title')"
        >
          <template #link>
            <RouterLink class="today-page__link" :to="{ name: 'exercises' }">
              {{ t("today.all_exercises") }}
            </RouterLink>
          </template>
          <SinceList
            :items="data.days_since"
            :not-trained="next?.not_trained_yet ?? []"
            :next-id="next?.exercise_id ?? null"
            :measure-of="measureOf"
          />
        </AppPanel>
      </div>
      <div v-if="data" class="today-page__column today-page__column--narrow">
        <AppPanel
          v-if="data.insights.length > 0"
          :title="t('today.changed_title')"
        >
          <InsightList :insights="data.insights" :measure-of="measureOf" />
        </AppPanel>
        <AppPanel :title="t('today.weekly_title')">
          <template #link>
            <button
              type="button"
              class="today-page__link"
              @click="weeklyTable = !weeklyTable"
            >
              {{ weeklyTable ? t("today.show_chart") : t("today.show_table") }}
            </button>
          </template>
          <WeekBars :weeks="data.weekly" :table="weeklyTable" />
        </AppPanel>
      </div>
    </div>
    <ExercisePicker v-model:open="picking" :exercises="items" @pick="start" />
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.today-page {
  @apply flex flex-col gap-6;
}

.today-page__columns {
  @apply grid items-start gap-6;
}

.today-page__column {
  @apply flex min-w-0 flex-col gap-6;
}

@media (width >= 64rem) {
  .today-page__columns {
    @apply grid-cols-12;
  }

  .today-page__column--wide {
    @apply col-span-7;
  }

  .today-page__column--narrow {
    @apply col-span-5;
  }
}

.today-page__meta {
  @apply text-muted;
}

.today-page__action {
  @apply self-start;
}

.today-page__link {
  @apply inline-flex min-h-6 cursor-pointer items-center;
}
</style>
