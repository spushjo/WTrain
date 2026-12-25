<script setup lang="ts">
import { useId } from "vue";
import { useI18n } from "vue-i18n";
import { AppIcon } from "@/shared/ui";

defineProps<{ hasExercises: boolean }>();
const emit = defineEmits<{ start: [] }>();
const { t } = useI18n();
// The status word describes its row, so the row's name stays the task.
const addStatus = useId();
const logStatus = useId();
</script>

<template>
  <ul class="checklist">
    <li class="checklist__item">
      <AppIcon
        class="checklist__icon"
        :class="{ 'checklist__icon--done': hasExercises }"
        :name="hasExercises ? 'circle-tick' : 'radio-off'"
      />
      <RouterLink
        class="checklist__task"
        :to="{ name: 'exercise-new' }"
        :aria-describedby="addStatus"
      >{{ t("today.checklist_add") }}</RouterLink
      >
      <span :id="addStatus" class="checklist__status">{{
        hasExercises ? t("today.checklist_done") : t("today.checklist_todo")
      }}</span
      >
    </li>
    <li class="checklist__item">
      <AppIcon class="checklist__icon" name="radio-off" />
      <button
        type="button"
        class="checklist__task"
        :disabled="!hasExercises"
        :aria-describedby="logStatus"
        @click="emit('start')"
      >
        {{ t("today.checklist_log") }}
      </button>
      <span :id="logStatus" class="checklist__status">{{
        t("today.checklist_todo")
      }}</span>
    </li>
  </ul>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.checklist {
  @apply m-0 flex list-none flex-col p-0;
}

.checklist__item {
  @apply flex h-12 items-center;
}

.checklist__icon {
  @apply mr-3 text-check;
}

.checklist__icon--done {
  @apply text-positive;
}

.checklist__task {
  @apply flex h-12 flex-1 cursor-pointer items-center border-0 bg-transparent p-0 font-body text-base text-ink no-underline;
}

.checklist__status {
  @apply text-sm text-muted;
}

.checklist__task:disabled {
  @apply cursor-not-allowed text-muted;
}
</style>
