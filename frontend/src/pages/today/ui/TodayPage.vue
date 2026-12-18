<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { exercisesQuery } from "@/entities/exercise";
import { profileQuery } from "@/entities/owner";
import { activeWorkoutQuery } from "@/entities/workout";
import { byDaysSince, ExercisePicker } from "@/features/pick-exercise";
import { useStartWorkout } from "@/features/start-workout";
import { messageKeyOf } from "@/shared/api";
import { formatTime } from "@/shared/lib";
import {
  AppButton,
  AppPanel,
  AppSkeleton,
  EmptyState,
  ErrorState,
  FormMessage,
  PageHeader,
} from "@/shared/ui";

const { t } = useI18n();
const active = useQuery(activeWorkoutQuery);
const exercises = useQuery(exercisesQuery(false));
const profile = useQuery(profileQuery);
const { start, busy, error } = useStartWorkout();
const picking = ref(false);

// Until F-042 brings the dashboard's suggestion, the hero offers the picker's first exercise.
const first = computed(() => byDaysSince(exercises.data.value?.items ?? [])[0]);
const workout = computed(() => active.data.value?.workout ?? null);
// Resume needs only the active workout, so it shows offline without the exercise list (ADR-0007).
const loading = computed(
  () => active.isPending.value || (!workout.value && exercises.isPending.value),
);
const failed = computed(
  () => active.error.value ?? (workout.value ? null : exercises.error.value),
);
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
}
</script>

<template>
  <div class="today-page">
    <PageHeader :title="t('today.title')" />
    <AppPanel v-if="loading" hero>
      <AppSkeleton />
    </AppPanel>
    <AppPanel v-else-if="failed" hero>
      <ErrorState
        :error="failed"
        :busy="active.isFetching.value || exercises.isFetching.value"
        @retry="retry"
      />
    </AppPanel>
    <AppPanel v-else-if="workout" hero :title="t('today.active_title')">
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
    <AppPanel v-else-if="first" hero :title="t('today.pick_title')">
      <FormMessage v-if="error">{{ t(messageKeyOf(error)) }}</FormMessage>
      <div class="today-page__actions">
        <AppButton variant="primary" large :busy="busy" @click="start(first)">
          {{ t("today.start", { name: first.name.toLocaleLowerCase() }) }}
        </AppButton>
        <AppButton variant="secondary" large @click="picking = true">
          {{ t("today.choose_another") }}
        </AppButton>
      </div>
      <ExercisePicker
        v-model:open="picking"
        :exercises="exercises.data.value?.items ?? []"
        @pick="start"
      />
    </AppPanel>
    <AppPanel v-else hero>
      <EmptyState :message="t('today.no_exercises')">
        <AppButton variant="primary" :to="{ name: 'exercise-new' }">
          {{ t("exercises.new") }}
        </AppButton>
      </EmptyState>
    </AppPanel>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.today-page {
  @apply flex flex-col gap-6;
}

.today-page__meta {
  @apply text-muted;
}

.today-page__action {
  @apply self-start;
}

.today-page__actions {
  @apply flex flex-wrap gap-3;
}
</style>
