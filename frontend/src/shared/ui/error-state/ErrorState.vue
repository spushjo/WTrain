<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { isNetworkError, messageKeyOf } from "@/shared/api";
import AppButton from "../button/AppButton.vue";
import AppIcon from "../icon/AppIcon.vue";

// A read that failed: the envelope's message, or offline with nothing cached (05, "Screens").
const props = defineProps<{ error: unknown; busy?: boolean }>();
defineEmits<{ retry: [] }>();
const { t } = useI18n();
const message = computed(() =>
  isNetworkError(props.error)
    ? t("common.offline_uncached")
    : t(messageKeyOf(props.error)),
);
</script>

<template>
  <div class="error-state">
    <p class="error-state__message">
      <AppIcon class="error-state__icon" name="circle-cross" />{{ message }}
    </p>
    <AppButton :busy="busy" @click="$emit('retry')">
      {{ t("common.retry") }}
    </AppButton>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.error-state {
  @apply flex flex-col items-start gap-4;
}

.error-state__message {
  @apply flex gap-2.5 text-base text-ink;
}

.error-state__icon {
  @apply mt-px text-negative;
}
</style>
