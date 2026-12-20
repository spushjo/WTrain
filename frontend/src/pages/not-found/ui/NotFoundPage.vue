<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { AppButton, AppPanel, EmptyState, PageHeader } from "@/shared/ui";

const { t } = useI18n();
</script>

<template>
  <div class="not-found-page">
    <PageHeader :title="t('not_found.title')" />
    <AppPanel>
      <EmptyState :message="t('not_found.text')">
        <AppButton variant="primary" :to="{ name: 'today' }">
          {{ t("not_found.go_today") }}
        </AppButton>
      </EmptyState>
    </AppPanel>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.not-found-page {
  @apply flex flex-col gap-8;
}
</style>
