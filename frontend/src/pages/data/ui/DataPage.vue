<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { basePath } from "@/shared/lib";
import { AppButton, AppPanel, PageHeader } from "@/shared/ui";

const { t } = useI18n();

// The server names each file and sends it as an attachment (02-export.md, "Export").
const exportUrl = (file: string) => `${basePath()}api/v1/export/${file}`;
const backupUrl = `${basePath()}api/v1/backup`;
</script>

<template>
  <div class="data-page">
    <PageHeader :title="t('data.title')" />
    <AppPanel joined :title="t('data.exports_title')">
      <ul class="data-page__downloads">
        <li class="data-page__download">
          <p id="data-sets-csv-hint" class="data-page__hint">
            {{ t("data.sets_csv_hint") }}
          </p>
          <AppButton
            class="data-page__button"
            :href="exportUrl('sets.csv')"
            download
            aria-describedby="data-sets-csv-hint"
          >
            {{ t("data.sets_csv") }}
          </AppButton>
        </li>
        <li class="data-page__download">
          <p id="data-full-json-hint" class="data-page__hint">
            {{ t("data.full_json_hint") }}
          </p>
          <AppButton
            class="data-page__button"
            :href="exportUrl('full.json')"
            download
            aria-describedby="data-full-json-hint"
          >
            {{ t("data.full_json") }}
          </AppButton>
        </li>
      </ul>
    </AppPanel>
    <AppPanel :title="t('data.backup_title')">
      <div class="data-page__download">
        <p id="data-backup-hint" class="data-page__hint">
          {{ t("data.backup_hint") }}
        </p>
        <AppButton
          class="data-page__button"
          :href="backupUrl"
          download
          aria-describedby="data-backup-hint"
        >
          {{ t("data.backup") }}
        </AppButton>
      </div>
    </AppPanel>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.data-page {
  @apply flex flex-col gap-2;
}

.data-page__downloads {
  @apply m-0 flex list-none flex-col gap-6 p-0;
}

.data-page__download {
  @apply flex flex-col gap-3;
}

.data-page__hint {
  @apply m-0 text-muted;
}

.data-page__button {
  @apply self-start;
}
</style>
