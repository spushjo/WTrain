<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { dashboardQuery, InsightList, NextTarget } from "@/entities/analytics";
import { exercisesQuery } from "@/entities/exercise";
import { profileQuery } from "@/entities/owner";
import { activeWorkoutQuery } from "@/entities/workout";
import { ExercisePicker } from "@/features/pick-exercise";
import { useStartWorkout } from "@/features/start-workout";
import { messageKeyOf } from "@/shared/api";
import { formatLocalLongDate, formatTime, useShellRail } from "@/shared/lib";
import {
  AppButton,
  AppPanel,
  AppSkeleton,
  EmptyState,
  ErrorState,
  FormMessage,
  PageHeader,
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
const rail = useShellRail();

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
    <AppPanel
      v-else-if="firstRun && data"
      hero
      :title="t('today.checklist_title')"
    >
      <FirstRunChecklist
        :has-exercises="data.first_run.has_exercises"
        @start="picking = true"
      />
      <FormMessage v-if="error">{{ t(messageKeyOf(error)) }}</FormMessage>
    </AppPanel>
    <template v-else>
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
        <NextTarget hero :next="next" :measure="measureOf(next.exercise_id)" />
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
      <AppPanel v-else-if="items.length > 0" hero :title="t('today.pick_title')">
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
        v-if="data && data.insights.length > 0"
        :title="t('today.changed_title')"
      >
        <InsightList :insights="data.insights" :measure-of="measureOf" />
      </AppPanel>
      <!-- From 1240 px these two stand in the shell's rail; below it they follow the feed. -->
      <Teleport v-if="data" :to="rail.to" :disabled="rail.disabled" defer>
        <AppPanel
          v-if="data.days_since.length > 0 || (next?.not_trained_yet.length ?? 0) > 0"
          rail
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
        <AppPanel rail :title="t('today.weekly_title')">
          <template #link>
            <AppButton variant="ghost" small @click="weeklyTable = !weeklyTable">
              {{ weeklyTable ? t("today.show_chart") : t("today.show_table") }}
            </AppButton>
          </template>
          <WeekBars :weeks="data.weekly" :table="weeklyTable" />
        </AppPanel>
      </Teleport>
    </template>
    <ExercisePicker
      v-model:open="picking"
      :exercises="items"
      :time-zone="profile.data.value?.time_zone"
      @pick="start"
    />
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.today-page {
  @apply flex flex-col gap-8;
}

.today-page__meta {
  @apply text-body-small font-body text-muted;
}

.today-page__action {
  @apply self-start;
}

.today-page__link {
  @apply inline-flex items-center;

  min-height: var(--size-target-min);
}
</style>
