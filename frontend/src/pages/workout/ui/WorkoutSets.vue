<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { formatDuration, icons } from "@/shared/lib";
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
  <div class="workout-sets" :class="{ 'workout-sets--editing': editable }">
    <ul
      v-if="editable"
      class="workout-sets__list"
      :aria-label="t('workout.sets', { name })"
    >
      <template v-if="measure === 'time'">
        <li v-for="set in sets" :key="set.id">
          <NumberStepper
            :model-value="(set.durationMs ?? 0) / 1000"
            :label="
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
        </li>
      </template>
      <template v-else>
        <li v-for="set in sets" :key="set.id">
          <NumberStepper
            :model-value="set.reps ?? 0"
            :label="t('workout.stepper_label', { name, n: set.position + 1 })"
            :unit="t('workout.reps_unit')"
            :value-text="t('workout.reps', set.reps ?? 0)"
            :decrement-label="t('workout.decrement')"
            :increment-label="t('workout.increment')"
            compact
            @update:model-value="emit('change', set.id, $event)"
          />
        </li>
      </template>
    </ul>
    <AppButton
      v-if="editable"
      class="workout-sets__add"
      variant="minimal"
      @click="emit('add')"
    >
      <svg
        class="workout-sets__icon"
        viewBox="0 0 24 24"
        width="20"
        height="20"
        fill="none"
        stroke="currentColor"
        stroke-width="2.3"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
      >
        <path v-for="d in icons.plus" :key="d" :d="d" />
      </svg>
      {{ t("workout.add_set") }}
    </AppButton>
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

.workout-sets__icon {
  @apply block flex-none;
}

.workout-sets {
  @apply flex flex-col gap-8;
}

.workout-sets__list {
  @apply flex flex-wrap gap-8;
}

.workout-sets__item {
  @apply inline-flex items-center gap-6;

  height: var(--size-chip-reaction);
  padding: 0 var(--spacing-10);

  @apply rounded-pill bg-sunken;
}

.workout-sets__index {
  @apply text-meta font-body text-muted;
}

.workout-sets__value {
  @apply text-num-small font-numeric text-ink tabular-nums;
}

.workout-sets--editing .workout-sets__list {
  @apply flex-col flex-nowrap gap-12;
}

.workout-sets__add {
  @apply self-start;
}
</style>
