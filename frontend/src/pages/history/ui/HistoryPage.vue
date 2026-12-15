<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { PageHeader } from "@/shared/ui";

const { t } = useI18n();
</script>

<template>
  <div class="history-page">
    <PageHeader :title="t('history.title')" />
    <p class="history-page__placeholder">{{ t("common.coming_soon") }}</p>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.history-page {
  @apply flex flex-col gap-6;
}

.history-page__placeholder {
  @apply text-muted;
}
</style>
