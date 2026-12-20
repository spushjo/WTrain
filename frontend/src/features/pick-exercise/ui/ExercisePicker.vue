<script setup lang="ts">
import { useI18n } from "vue-i18n";
import type { Exercise } from "@/shared/api";
import { daysSinceLocalDate } from "@/shared/lib";
import { AppButton, AppDialog } from "@/shared/ui";
import { byDaysSince } from "../model/order";

const props = withDefaults(
  defineProps<{ exercises: readonly Exercise[]; timeZone?: string }>(),
  { timeZone: "UTC" },
);
const open = defineModel<boolean>("open", { required: true });
const emit = defineEmits<{ pick: [exercise: Exercise] }>();
const { t } = useI18n();

function pick(exercise: Exercise) {
  open.value = false;
  emit("pick", exercise);
}

// Days since the exercise was last trained, or null when it never was.
function daysSince(exercise: Exercise): number | null {
  return exercise.last_trained_local_date === null
    ? null
    : daysSinceLocalDate(exercise.last_trained_local_date, props.timeZone);
}
</script>

<template>
  <div class="exercise-picker">
    <AppDialog
      v-model:open="open"
      :title="t('pick_exercise.title')"
      :close-label="t('pick_exercise.cancel')"
    >
      <ul class="exercise-picker__list">
        <li v-for="exercise in byDaysSince(props.exercises)" :key="exercise.id">
          <button
            type="button"
            class="exercise-picker__item"
            @click="pick(exercise)"
          >
            <span class="exercise-picker__days" aria-hidden="true">{{
              daysSince(exercise) ?? "\u2014"
            }}</span>
            <span class="exercise-picker__text">
              <span class="exercise-picker__name">{{ exercise.name }}</span>
              <span class="exercise-picker__meta">{{
                daysSince(exercise) === null
                  ? t("exercises.never_trained")
                  : t("exercises.days_since", daysSince(exercise) ?? 0)
              }}</span>
            </span>
          </button>
        </li>
      </ul>
      <template #actions>
        <AppButton variant="ghost" @click="open = false">
          {{ t("pick_exercise.cancel") }}
        </AppButton>
      </template>
    </AppDialog>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.exercise-picker {
  display: contents;
}

.exercise-picker__list {
  @apply flex flex-col gap-4;
}

.exercise-picker__item {
  @apply flex items-center gap-12 w-full;

  min-height: var(--size-row);

  @apply pt-8 pr-12 pb-8 pl-8;

  border: 0;

  @apply rounded-pill bg-transparent text-ink text-left cursor-pointer;
}

.exercise-picker__item:hover {
  @apply bg-sunken;
}

.exercise-picker__item:active {
  @apply bg-sunken-pressed;
}

.exercise-picker__days {
  @apply grid place-items-center flex-none;

  width: var(--size-avatar-sm);
  height: var(--size-avatar-sm);

  @apply rounded-full bg-sunken text-num-meta font-numeric text-ink;
}

.exercise-picker__item:hover .exercise-picker__days {
  @apply bg-surface;
}

.exercise-picker__text {
  @apply flex flex-col;

  min-width: 0;
}

.exercise-picker__name {
  @apply text-label font-body;
}

.exercise-picker__meta {
  @apply text-meta font-body text-muted;
}
</style>
