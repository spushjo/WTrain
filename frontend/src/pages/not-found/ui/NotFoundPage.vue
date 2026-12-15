<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { PageHeader } from "@/shared/ui";

const { t } = useI18n();
</script>

<template>
  <div class="not-found-page">
    <PageHeader :title="t('not_found.title')" />
    <p class="not-found-page__text">{{ t("not_found.text") }}</p>
    <RouterLink class="not-found-page__link" :to="{ name: 'today' }">
      {{ t("not_found.go_today") }}
    </RouterLink>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.not-found-page {
  @apply flex flex-col items-start gap-4;
}

.not-found-page__text {
  @apply text-muted;
}

.not-found-page__link {
  @apply font-bold text-accent underline-offset-4 hover:underline;
}
</style>
