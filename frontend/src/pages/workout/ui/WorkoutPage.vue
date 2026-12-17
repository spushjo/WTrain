<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute } from "vue-router";
import { profileQuery } from "@/entities/owner";
import { workoutQuery } from "@/entities/workout";
import { messageKeyOf } from "@/shared/api";
import {
  formatDuration,
  formatLongDate,
  formatTime,
  massValue,
} from "@/shared/lib";
import { AppPanel, AppSkeleton, ErrorState, PageHeader } from "@/shared/ui";

const { t } = useI18n();
const route = useRoute();

const workoutId = computed(() => String(route.params.id));
const workout = useQuery(computed(() => workoutQuery(workoutId.value)));
const profile = useQuery(profileQuery);
const queries = [workout, profile];
const units = computed(() => profile.data.value?.unit_system ?? "metric");

// The workout's own zone dates it; the zone is named when it is not the profile's (05, "Workout").
const title = computed(() => {
  const w = workout.data.value;
  return w ? formatLongDate(w.started_at, w.time_zone) : t("workout.eyebrow");
});
const meta = computed(() => {
  const w = workout.data.value;
  const zone = profile.data.value?.time_zone;
  if (!w || !zone) return undefined;
  const time = formatTime(w.started_at, w.time_zone);
  return w.time_zone === zone
    ? time
    : t("workout.time_in_zone", { time, zone: w.time_zone });
});

const bodyweight = computed(() => {
  const g = workout.data.value?.bodyweight_g;
  if (g == null) return t("workout.no_bodyweight");
  const value = new Intl.NumberFormat("en-US", {
    maximumFractionDigits: 1,
  }).format(massValue(g, units.value));
  return units.value === "imperial"
    ? t("workout.mass_imperial", { value })
    : t("workout.mass_metric", { value });
});

// Timed sets show m:ss until F-027 brings their full format.
function setValue(reps: number | null, durationMs: number | null): string {
  if (reps !== null) return t("workout.reps", reps);
  return durationMs === null ? "" : formatDuration(durationMs / 1000);
}
</script>

<template>
  <div class="workout-page">
    <PageHeader :eyebrow="t('workout.eyebrow')" :title="title" :meta="meta" />
    <AppSkeleton v-if="queries.some((q) => q.isPending.value)" />
    <ErrorState
      v-else-if="queries.some((q) => q.isError.value)"
      :message="
        t(messageKeyOf(queries.find((q) => q.isError.value)?.error.value))
      "
      :busy="queries.some((q) => q.isFetching.value)"
      @retry="queries.forEach((q) => q.refetch())"
    />
    <template v-else-if="workout.data.value">
      <AppPanel
        v-for="entry in workout.data.value.exercises"
        :key="entry.id"
        :title="entry.exercise_name"
      >
        <ol
          class="workout-page__sets"
          :aria-label="t('workout.sets', { name: entry.exercise_name })"
        >
          <li v-for="set in entry.sets" :key="set.id" class="workout-page__set">
            <span class="workout-page__index">{{
              t("workout.set_index", { n: set.position + 1 })
            }}</span>
            <span class="workout-page__value">{{
              setValue(set.reps, set.duration_ms)
            }}</span>
          </li>
        </ol>
      </AppPanel>
      <AppPanel :title="t('workout.details')">
        <dl class="workout-page__details">
          <dt class="workout-page__term">{{ t("workout.notes") }}</dt>
          <dd class="workout-page__notes">
            {{ workout.data.value.notes || t("workout.no_notes") }}
          </dd>
          <dt class="workout-page__term">{{ t("workout.bodyweight") }}</dt>
          <dd class="workout-page__description">{{ bodyweight }}</dd>
        </dl>
      </AppPanel>
    </template>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.workout-page {
  @apply flex flex-col gap-6;
}

.workout-page__sets {
  @apply flex flex-col divide-y divide-line;
}

.workout-page__set {
  @apply flex items-baseline justify-between gap-4 py-3;
}

.workout-page__index {
  @apply text-sm font-semibold text-muted;
}

.workout-page__value {
  @apply font-display text-xl text-ink tabular-nums;
}

.workout-page__details {
  @apply flex flex-col gap-1;
}

.workout-page__term {
  @apply text-sm font-bold text-ink;
}

.workout-page__term + .workout-page__description,
.workout-page__term + .workout-page__notes {
  @apply mb-3;
}

.workout-page__description {
  @apply text-ink;
}

.workout-page__notes {
  @apply whitespace-pre-line text-ink;
}
</style>
