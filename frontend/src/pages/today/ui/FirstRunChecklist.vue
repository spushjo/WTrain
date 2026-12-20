<script setup lang="ts">
import { useId } from "vue";
import { useI18n } from "vue-i18n";
import { AppBadge } from "@/shared/ui";

defineProps<{ hasExercises: boolean }>();
const emit = defineEmits<{ start: [] }>();
const { t } = useI18n();
// The status word describes its row, so the row's name stays the task.
const addStatus = useId();
const logStatus = useId();
</script>

<template>
  <ul class="checklist">
    <li class="checklist__item" :class="{ 'checklist__item--done': hasExercises }">
      <RouterLink
        class="checklist__task"
        :to="{ name: 'exercise-new' }"
        :aria-describedby="addStatus"
      >{{ t("today.checklist_add") }}</RouterLink
      >
      <span :id="addStatus" class="checklist__status">
        <AppBadge
          :variant="hasExercises ? 'established' : 'neutral'"
          :icon="hasExercises ? 'check' : undefined"
        >{{
          hasExercises ? t("today.checklist_done") : t("today.checklist_todo")
        }}</AppBadge
        >
      </span>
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
      <span :id="logStatus" class="checklist__status">
        <AppBadge>{{ t("today.checklist_todo") }}</AppBadge>
      </span>
    </li>
  </ul>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.checklist {
  @apply flex flex-col gap-4;
}

.checklist__item {
  @apply flex items-center justify-between gap-12;

  min-height: var(--size-row);
}

.checklist__task {
  @apply inline-flex items-center;

  min-height: var(--size-target-min);

  @apply text-body font-body text-accent;
}

.checklist__task:disabled {
  opacity: var(--opacity-disabled);

  @apply cursor-not-allowed;
}

.checklist__status {
  @apply flex-none;
}

.checklist__item--done .checklist__task {
  @apply text-muted;
}
</style>
