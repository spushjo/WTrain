<script setup lang="ts">
import { useI18n } from "vue-i18n";
import type { Exercise } from "@/shared/api";
import { AppButton, AppDialog } from "@/shared/ui";
import { byDaysSince } from "../model/order";

const props = defineProps<{ exercises: readonly Exercise[] }>();
const open = defineModel<boolean>("open", { required: true });
const emit = defineEmits<{ pick: [exercise: Exercise] }>();
const { t } = useI18n();

function pick(exercise: Exercise) {
  open.value = false;
  emit("pick", exercise);
}
</script>

<template>
  <div class="exercise-picker">
    <AppDialog v-model:open="open" :title="t('pick_exercise.title')">
      <ul class="exercise-picker__list">
        <li
          v-for="exercise in byDaysSince(props.exercises)"
          :key="exercise.id"
          class="exercise-picker__item"
        >
          <button
            type="button"
            class="exercise-picker__option"
            @click="pick(exercise)"
          >
            {{ exercise.name }}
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
  @apply contents;
}

.exercise-picker__list {
  @apply flex flex-col divide-y divide-line;
}

.exercise-picker__item {
  @apply list-none;
}

.exercise-picker__option {
  @apply flex min-h-12 w-full items-center rounded-pill px-3 text-left text-base text-ink;
}

.exercise-picker__option:hover {
  @apply bg-selected;
}
</style>
