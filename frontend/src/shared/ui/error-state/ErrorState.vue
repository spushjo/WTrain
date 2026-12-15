<script setup lang="ts">
import { useI18n } from "vue-i18n";
import AppButton from "../button/AppButton.vue";

defineProps<{ message: string; busy?: boolean }>();
defineEmits<{ retry: [] }>();
const { t } = useI18n();
</script>

<template>
  <div class="error-state">
    <p class="error-state__message">{{ message }}</p>
    <AppButton :busy="busy" @click="$emit('retry')">
      {{ t("common.retry") }}
    </AppButton>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.error-state {
  @apply flex flex-col items-start gap-3;
}

.error-state__message {
  @apply font-bold text-negative;
}
</style>
