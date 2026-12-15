<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { PageHeader } from "@/shared/ui";

const { t } = useI18n();
</script>

<template>
  <div class="exercises-page">
    <PageHeader :title="t('exercises.title')" />
    <p class="exercises-page__placeholder">{{ t("common.coming_soon") }}</p>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.exercises-page {
  @apply flex flex-col gap-6;
}

.exercises-page__placeholder {
  @apply text-muted;
}
</style>
