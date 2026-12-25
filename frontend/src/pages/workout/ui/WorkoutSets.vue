<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { formatDuration } from "@/shared/lib";
import { AppButton, NumberStepper } from "@/shared/ui";

export interface WorkoutSetRow {
  id: string;
  position: number;
  reps: number | null;
  durationMs: number | null;
}

defineProps<{
  name: string;
  sets: WorkoutSetRow[];
  measure: string;
  // Steppers and "Add set"; load and side are kept as logged (I27-3).
  editable?: boolean;
}>();
// value is reps, or seconds for a timed exercise.
const emit = defineEmits<{ change: [id: string, value: number]; add: [] }>();
const { t } = useI18n();

function value(set: WorkoutSetRow): string {
  if (set.reps !== null) return t("workout.reps", set.reps);
  return set.durationMs === null ? "" : formatDuration(set.durationMs / 1000);
}
</script>

<template>
  <div class="workout-sets">
    <template v-if="editable && measure === 'time'">
      <NumberStepper
        v-for="set in sets"
        :key="set.id"
        :model-value="(set.durationMs ?? 0) / 1000"
        :label="t('workout.set_index', { n: set.position + 1 })"
        :spoken-label="
          t('workout.stepper_label_time', { name, n: set.position + 1 })
        "
        :display="formatDuration((set.durationMs ?? 0) / 1000)"
        :value-text="formatDuration((set.durationMs ?? 0) / 1000)"
        :step="5"
        :max="86_400"
        :decrement-label="t('workout.decrement_time')"
        :increment-label="t('workout.increment_time')"
        compact
        @update:model-value="emit('change', set.id, $event)"
      />
    </template>
    <template v-else-if="editable">
      <NumberStepper
        v-for="set in sets"
        :key="set.id"
        :model-value="set.reps ?? 0"
        :label="t('workout.set_index', { n: set.position + 1 })"
        :spoken-label="t('workout.stepper_label', { name, n: set.position + 1 })"
        :unit="t('workout.reps_unit')"
        :value-text="t('workout.reps', set.reps ?? 0)"
        :decrement-label="t('workout.decrement')"
        :increment-label="t('workout.increment')"
        compact
        @update:model-value="emit('change', set.id, $event)"
      />
    </template>
    <AppButton
      v-if="editable"
      class="workout-sets__add"
      variant="secondary"
      @click="emit('add')"
    >{{ t("workout.add_set") }}</AppButton
    >
    <ol
      v-else
      class="workout-sets__list"
      :aria-label="t('workout.sets', { name })"
    >
      <li v-for="set in sets" :key="set.id" class="workout-sets__item">
        <span class="workout-sets__index">{{
          t("workout.set_index", { n: set.position + 1 })
        }}</span>
        <span class="workout-sets__value">{{ value(set) }}</span>
      </li>
    </ol>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.workout-sets {
  @apply flex flex-col gap-4;
}

.workout-sets__list {
  @apply flex flex-col divide-y divide-line;
}

.workout-sets__item {
  @apply flex items-baseline justify-between gap-4 py-3;
}

.workout-sets__index {
  @apply text-sm font-medium text-muted;
}

.workout-sets__value {
  @apply text-xl font-medium text-ink tabular-nums;
}

.workout-sets__add {
  @apply self-start;
}
</style>
