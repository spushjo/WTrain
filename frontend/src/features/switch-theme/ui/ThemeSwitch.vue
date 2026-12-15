<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { SegmentedControl } from "@/shared/ui";

const theme = defineModel<string>({ required: true });
const { t } = useI18n();
const options = computed(() => [
  { value: "system", label: t("theme.system") },
  { value: "light", label: t("theme.light") },
  { value: "dark", label: t("theme.dark") },
]);
</script>

<template>
  <SegmentedControl
    v-model="theme"
    :legend="t('theme.legend')"
    :options="options"
  />
</template>
