<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { basePath, icons } from "@/shared/lib";
import { AppButton, AppPanel, PageHeader } from "@/shared/ui";

const { t } = useI18n();

// The server names each file and sends it as an attachment (02-export.md, "Export").
const exportUrl = (file: string) => `${basePath()}api/v1/export/${file}`;
const backupUrl = `${basePath()}api/v1/backup`;
</script>

<template>
  <div class="data-page">
    <PageHeader :title="t('data.title')" />
    <AppPanel :title="t('data.exports_title')">
      <ul class="data-page__list">
        <li class="data-page__item">
          <span class="data-page__text">
            <span class="data-page__name">{{ t("data.sets_csv") }}</span>
            <span id="data-sets-csv-hint" class="data-page__detail">{{
              t("data.sets_csv_hint")
            }}</span>
          </span>
          <AppButton
            icon
            :href="exportUrl('sets.csv')"
            download
            :aria-label="t('data.sets_csv')"
            aria-describedby="data-sets-csv-hint"
          >
            <svg class="data-page__icon" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2.3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path v-for="d in icons.download" :key="d" :d="d" />
            </svg>
          </AppButton>
        </li>
        <li class="data-page__item">
          <span class="data-page__text">
            <span class="data-page__name">{{ t("data.full_json") }}</span>
            <span id="data-full-json-hint" class="data-page__detail">{{
              t("data.full_json_hint")
            }}</span>
          </span>
          <AppButton
            icon
            :href="exportUrl('full.json')"
            download
            :aria-label="t('data.full_json')"
            aria-describedby="data-full-json-hint"
          >
            <svg class="data-page__icon" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2.3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path v-for="d in icons.download" :key="d" :d="d" />
            </svg>
          </AppButton>
        </li>
      </ul>
    </AppPanel>
    <AppPanel :title="t('data.backup_title')">
      <ul class="data-page__list">
        <li class="data-page__item">
          <span class="data-page__text">
            <span class="data-page__name">{{ t("data.backup") }}</span>
            <span id="data-backup-hint" class="data-page__detail">{{
              t("data.backup_hint")
            }}</span>
          </span>
          <AppButton
            icon
            :href="backupUrl"
            download
            :aria-label="t('data.backup')"
            aria-describedby="data-backup-hint"
          >
            <svg class="data-page__icon" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2.3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path v-for="d in icons.download" :key="d" :d="d" />
            </svg>
          </AppButton>
        </li>
      </ul>
    </AppPanel>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.data-page {
  @apply flex flex-col gap-16;
}

.data-page__list {
  @apply flex flex-col;
}

.data-page__item {
  @apply flex items-center justify-between gap-12;

  padding: var(--spacing-12) 0;
  border-bottom: var(--border-1) solid var(--wt-line);
}

.data-page__item:last-child {
  border-bottom: 0;
}

.data-page__text {
  @apply flex flex-col gap-2;

  min-width: 0;
}

.data-page__name {
  @apply text-label font-body text-ink;
}

.data-page__detail {
  @apply text-meta font-body text-muted;
}

.data-page__icon {
  @apply block flex-none;
}
</style>
