<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { WorkoutSummary, WorkoutSummaryExercise } from "@/shared/api";
import {
  formatLocalLongDate,
  formatLocalMonth,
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
          <RouterLink
            :id="linkId(w.id)"
            class="workout-list__link"
            :to="{ name: 'workout', params: { id: w.id } }"
          >{{ formatLocalLongDate(w.local_date) }}</RouterLink
          >
          <ul class="workout-list__exercises">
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
  @apply flex flex-col gap-2;
}

.workout-list__month {
  @apply flex flex-col;
}

.workout-list__heading {
  @apply sticky top-15 z-10 flex h-14 items-center bg-surface px-4 text-base font-medium text-ink shadow-line sm:rounded-t-panel sm:px-5;

  corner-shape: superellipse(1.3);
}

.workout-list__items {
  @apply m-0 flex list-none flex-col gap-px p-0;
}

.workout-list__item {
  @apply flex flex-col gap-3 bg-surface p-4 sm:p-5 sm:last:rounded-b-panel;

  corner-shape: superellipse(1.3);
}

/* A focused link scrolls clear of the month above it, which sticks under the header. */
.workout-list__link {
  @apply scroll-mt-16 self-start text-xl font-medium text-ink no-underline;
}

.workout-list__exercises {
  @apply m-0 flex list-none flex-col p-0;
}

.workout-list__exercise {
  @apply text-base text-ink tabular-nums;
}
</style>
