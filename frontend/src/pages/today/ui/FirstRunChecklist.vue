<script setup lang="ts">
import { useId } from "vue";
import { useI18n } from "vue-i18n";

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
      <RouterLink
        class="checklist__task"
        :to="{ name: 'exercise-new' }"
        :aria-describedby="addStatus"
        >{{ t("today.checklist_add") }}</RouterLink
      >
      <span
        :id="addStatus"
        class="checklist__status"
        :class="{ 'checklist__status--done': hasExercises }"
        >{{
          hasExercises ? t("today.checklist_done") : t("today.checklist_todo")
        }}</span
      >
    </li>
    <li class="checklist__item">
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
  @apply flex min-h-12 items-center justify-between gap-3 border-b border-line py-2 last:border-b-0;
}

.checklist__task {
  @apply flex min-h-12 flex-1 cursor-pointer items-center rounded-sm border-0 bg-transparent p-0 text-left font-body text-base font-bold text-ink no-underline underline-offset-4 hover:underline;
}

.checklist__task:disabled {
  @apply cursor-not-allowed font-regular text-muted no-underline;
}

.checklist__status {
  @apply text-sm text-muted;
}

.checklist__status--done {
  @apply font-bold text-positive;
}
</style>
