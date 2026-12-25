<script setup lang="ts">
import { useI18n } from "vue-i18n";
import type { Exercise } from "@/shared/api";
import { AppDialog } from "@/shared/ui";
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
    <AppDialog
      v-model:open="open"
      :title="t('pick_exercise.title')"
      :close-label="t('pick_exercise.cancel')"
    >
      <ul class="exercise-picker__list">
        <li v-for="exercise in byDaysSince(props.exercises)" :key="exercise.id">
          <button
            type="button"
            class="exercise-picker__option"
            @click="pick(exercise)"
          >
            <span class="exercise-picker__name">{{ exercise.name }}</span>
          </button>
        </li>
      </ul>
    </AppDialog>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.exercise-picker {
  @apply contents;
}

.exercise-picker__list {
  @apply -mx-2 my-0 flex list-none flex-col p-0;
}

.exercise-picker__option {
  @apply flex min-h-12 w-full cursor-pointer items-center rounded-pill border-0 bg-transparent px-2 text-left font-body text-base text-ink hover:bg-selected;
}

/* Room above and below a long name that wraps; one line keeps the height of the row. */
.exercise-picker__name {
  @apply py-1.75;
}
</style>
