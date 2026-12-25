<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { TargetSets } from "@/entities/analytics";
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
  // What Edit's steppers count; to read, the sets say it themselves.
  measure: string;
  // Steppers and "Add set"; load and side are kept as logged (I27-3).
  editable?: boolean;
}>();
// value is reps, or seconds for a timed exercise.
const emit = defineEmits<{ change: [id: string, value: number]; add: [] }>();
const { t } = useI18n();

// Every set has the one its exercise counts (I-06, I-07).
function value(set: WorkoutSetRow): number {
  return set.reps ?? (set.durationMs ?? 0) / 1000;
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
    <TargetSets
      v-else
      :targets="sets.map(value)"
      :positions="sets.map((s) => s.position)"
      :measure="sets.some((s) => s.durationMs !== null) ? 'time' : 'reps'"
      :label="t('workout.sets', { name })"
    />
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.workout-sets {
  @apply flex flex-col gap-3;
}

.workout-sets__add {
  @apply self-start;
}
</style>
