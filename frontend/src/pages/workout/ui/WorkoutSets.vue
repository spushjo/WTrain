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
  // Steppers and "Add set" for a reps exercise; timed and loaded sets wait for F-027 (I19-4).
  editable?: boolean;
}>();
const emit = defineEmits<{ change: [id: string, reps: number]; add: [] }>();
const { t } = useI18n();

function value(set: WorkoutSetRow): string {
  if (set.reps !== null) return t("workout.reps", set.reps);
  return set.durationMs === null ? "" : formatDuration(set.durationMs / 1000);
}
</script>

<template>
  <div class="workout-sets">
    <template v-if="editable">
      <NumberStepper
        v-for="set in sets"
        :key="set.id"
        :model-value="set.reps ?? 0"
        :label="t('workout.stepper_label', { name, n: set.position + 1 })"
        :unit="t('workout.reps_unit')"
        :value-text="t('workout.reps', set.reps ?? 0)"
        :decrement-label="t('workout.decrement')"
        :increment-label="t('workout.increment')"
        compact
        @update:model-value="emit('change', set.id, $event)"
      />
      <AppButton
        class="workout-sets__add"
        variant="secondary"
        @click="emit('add')"
        >{{ t("workout.add_set") }}</AppButton
      >
    </template>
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
  @apply text-sm font-semibold text-muted;
}

.workout-sets__value {
  @apply font-display text-xl text-ink tabular-nums;
}

.workout-sets__add {
  @apply self-start;
}
</style>
