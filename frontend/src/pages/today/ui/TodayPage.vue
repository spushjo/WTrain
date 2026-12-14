<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { PageHeader } from "@/shared/ui";

const { t } = useI18n();
</script>

<template>
  <main class="today-page">
    <PageHeader :title="t('today.title')" />
    <p class="today-page__placeholder">{{ t("common.coming_soon") }}</p>
  </main>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.today-page {
  @apply mx-auto flex max-w-5xl flex-col gap-4 p-4;
}

.today-page__placeholder {
  @apply text-muted;
}
</style>
