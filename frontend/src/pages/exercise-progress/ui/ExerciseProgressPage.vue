<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { PageHeader } from "@/shared/ui";

const { t } = useI18n();
</script>

<template>
  <div class="exercise-progress-page">
    <PageHeader :title="t('exercise_progress.title')" />
    <p class="exercise-progress-page__placeholder">
      {{ t("common.coming_soon") }}
    </p>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.exercise-progress-page {
  @apply flex flex-col gap-6;
}

.exercise-progress-page__placeholder {
  @apply text-muted;
}
</style>
