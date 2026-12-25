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
  @apply flex flex-col gap-6;
}

.workout-list__month {
  @apply flex flex-col;
}

.workout-list__heading {
  @apply sticky top-0 z-10 bg-bg py-2 text-xl text-ink;
}

.workout-list__items {
  @apply m-0 flex list-none flex-col rounded-panel bg-surface px-5 py-0;

  corner-shape: superellipse(1.3);
}

.workout-list__item {
  @apply flex flex-col gap-1 border-b border-line py-3 last:border-b-0;
}

.workout-list__link {
  @apply inline-flex min-h-6 items-center self-start font-bold text-ink underline-offset-4 hover:underline;
}

.workout-list__exercises {
  @apply m-0 flex list-none flex-col gap-0.5 p-0;
}

.workout-list__exercise {
  @apply text-sm text-muted tabular-nums;
}
</style>
