<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { basePath } from "@/shared/lib";
import { AppButton, AppPanel, PageHeader, RowList } from "@/shared/ui";

const { t } = useI18n();

// The server names each file and sends it as an attachment (02-export.md, "Export").
const exportUrl = (file: string) => `${basePath()}api/v1/export/${file}`;
const exports = computed(() => [
  {
    id: "sets-csv",
    name: t("data.sets_csv_hint"),
    action: t("data.sets_csv"),
    href: exportUrl("sets.csv"),
  },
  {
    id: "full-json",
    name: t("data.full_json_hint"),
    action: t("data.full_json"),
    href: exportUrl("full.json"),
  },
]);
const backup = computed(() => [
  {
    id: "backup",
    name: t("data.backup_hint"),
    action: t("data.backup"),
    href: `${basePath()}api/v1/backup`,
  },
]);
</script>

<template>
  <div class="data-page">
    <PageHeader :title="t('data.title')" />
    <AppPanel joined :title="t('data.exports_title')">
      <RowList stacked :items="exports">
        <template #action="{ item, describedBy }">
          <AppButton :href="item.href" download :aria-describedby="describedBy">
            {{ item.action }}
          </AppButton>
        </template>
      </RowList>
    </AppPanel>
    <AppPanel :title="t('data.backup_title')">
      <RowList stacked :items="backup">
        <template #action="{ item, describedBy }">
          <AppButton :href="item.href" download :aria-describedby="describedBy">
            {{ item.action }}
          </AppButton>
        </template>
      </RowList>
    </AppPanel>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.data-page {
  @apply flex flex-col gap-2;
}
</style>
