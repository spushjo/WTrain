<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { WorkoutSummary, WorkoutSummaryExercise } from "@/shared/api";
import {
  formatLocalLongDate,
  formatLocalMonth,
  formatTime,
  formatValue,
} from "@/shared/lib";

const props = defineProps<{
  workouts: WorkoutSummary[];
  // Each exercise's measure by id, so a timed total reads m:ss (05, "Measure").
  measures: Record<string, string>;
}>();
const { t } = useI18n();

// The list is newest first, so each month's workouts are already together.
const months = computed(() => {
  const groups: Array<{ month: string; workouts: WorkoutSummary[] }> = [];
  for (const w of props.workouts) {
    const month = w.local_date.slice(0, 7);
    if (groups.at(-1)?.month !== month) groups.push({ month, workouts: [] });
    groups.at(-1)?.workouts.push(w);
  }
  return groups;
});

function total(e: WorkoutSummaryExercise): string {
  if (e.session_value === null) return e.name;
  return formatValue(e.session_value, props.measures[e.exercise_id] ?? "", {
    reps: (value) => t("history.total", { name: e.name, value }),
    time: (value) => t("history.total_time", { name: e.name, value }),
  });
}

const dayOf = (w: WorkoutSummary) => Number(w.local_date.slice(8, 10));
const names = (w: WorkoutSummary) => w.exercises.map((e) => e.name).join(" \u00b7 ");

const linkId = (id: string) => `workout-list-${id}`;

// Load more puts focus on the first workout it brought, where the button was.
defineExpose({
  focusWorkout: (id: string) => document.getElementById(linkId(id))?.focus(),
});
</script>

<template>
  <div class="workout-list">
    <section
      v-for="m in months"
      :key="m.month"
      class="workout-list__month"
      :aria-labelledby="`workout-list-${m.month}`"
    >
      <h2 :id="`workout-list-${m.month}`" class="workout-list__heading">
        {{ formatLocalMonth(`${m.month}-01`) }}
      </h2>
      <ol class="workout-list__items">
        <li v-for="w in m.workouts" :key="w.id" class="workout-list__item">
          <div class="workout-list__author">
            <span class="workout-list__day" aria-hidden="true">{{ dayOf(w) }}</span>
            <span class="workout-list__when">
              <RouterLink
                :id="linkId(w.id)"
                class="workout-list__link"
                :to="{ name: 'workout', params: { id: w.id } }"
              >{{ formatLocalLongDate(w.local_date) }}</RouterLink
              >
              <span class="workout-list__time">{{
                formatTime(w.started_at, w.time_zone)
              }}</span>
            </span>
          </div>
          <h3 class="workout-list__exercises">{{ names(w) }}</h3>
          <ul>
            <li
              v-for="(e, i) in w.exercises"
              :key="`${e.exercise_id}-${i}`"
              class="workout-list__exercise"
            >
              {{ total(e) }}
            </li>
          </ul>
        </li>
      </ol>
    </section>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.workout-list {
  @apply flex flex-col gap-8;
}

.workout-list__month {
  @apply flex flex-col gap-8;
}

.workout-list__heading {
  @apply sticky;

  top: var(--size-header);
  z-index: var(--z-feed);

  @apply flex items-center;

  height: var(--size-navbar);
  padding: 0 var(--spacing-20);

  @apply bg-bg text-heading font-body text-ink;
}

.workout-list__items {
  @apply flex flex-col gap-8;
}

.workout-list__item {
  @apply relative flex flex-col gap-12 rounded-island bg-surface p-20;

  corner-shape: superellipse(1.3);
}

.workout-list__author {
  @apply flex items-center gap-12;
}

.workout-list__day {
  @apply grid place-items-center flex-none;

  width: var(--size-avatar);
  height: var(--size-avatar);

  @apply rounded-full bg-sunken text-num-body font-numeric text-ink;
}

.workout-list__when {
  @apply flex flex-col;

  min-width: 0;
}

.workout-list__link {
  @apply text-label font-body text-ink;
}

.workout-list__link::after {
  content: "";

  @apply absolute;

  inset: 0;
  border-radius: inherit;
}

.workout-list__link:focus-visible {
  @apply outline-none;
}

.workout-list__link:focus-visible::after {
  outline: var(--border-2) solid var(--wt-focus);
  outline-offset: var(--border-2);
}

.workout-list__time {
  @apply text-meta font-body text-muted;
}

.workout-list__exercises {
  @apply text-title font-body text-ink;
}

.workout-list__exercise {
  @apply text-body-small font-body text-ink;
}

@container shell (width < 640px) {
  .workout-list__item {
    border-radius: 0;

    @apply p-16;
  }

  .workout-list__heading {
    padding: 0 var(--spacing-16);
  }
}
</style>
