<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { isNetworkError, messageKeyOf } from "@/shared/api";
import { icons } from "@/shared/lib";
import AppButton from "../button/AppButton.vue";

// A read that failed: the envelope's message, or offline with nothing cached (05, "Screens").
const props = defineProps<{ error: unknown; busy?: boolean }>();
defineEmits<{ retry: [] }>();
const { t } = useI18n();
const offline = computed(() => isNetworkError(props.error));
const message = computed(() =>
  offline.value
    ? t("common.offline_uncached")
    : t(messageKeyOf(props.error)),
);
</script>

<template>
  <div class="error-state">
    <p class="error-state__message">
      <svg
        class="error-state__icon"
        viewBox="0 0 24 24"
        width="20"
        height="20"
        fill="none"
        stroke="currentColor"
        stroke-width="2.3"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
      >
        <path
          v-for="d in offline ? icons.offline : icons.alert"
          :key="d"
          :d="d"
        />
      </svg>
      {{ message }}
    </p>
    <AppButton :busy="busy" @click="$emit('retry')">
      {{ t("common.retry") }}
    </AppButton>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.error-state__icon {
  @apply block flex-none;
}

.error-state {
  @apply flex flex-col items-start gap-12;
}

.error-state__message {
  @apply flex gap-8 text-body font-body text-ink;
}

.error-state__message .error-state__icon {
  @apply mt-2 text-negative;
}
</style>
