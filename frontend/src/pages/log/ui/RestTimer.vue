<script setup lang="ts">
import { useId, watch } from "vue";
import { useI18n } from "vue-i18n";
import { formatDuration, useAnnouncer } from "@/shared/lib";
import { AppButton } from "@/shared/ui";

const props = defineProps<{
  afterSet: number;
  remaining: number;
  done: boolean;
}>();
const emit = defineEmits<{ add: []; skip: [] }>();
const { t } = useI18n();
const { announce } = useAnnouncer();
const labelId = useId();

// Only the moment the rest ends is news; a timer that is already over when it appears is not.
watch(
  () => props.done,
  (over) => {
    if (!over) return;
    if ("vibrate" in navigator) navigator.vibrate(200);
    void announce(t("log.rest_done"));
  },
);
</script>

<template>
  <div
    class="rest-timer"
    :class="{ 'rest-timer--done': done }"
    role="timer"
    aria-live="off"
    :aria-labelledby="labelId"
  >
    <div class="rest-timer__text">
      <p :id="labelId" class="rest-timer__label">
        {{ t("log.rest_label", { n: afterSet }) }}
      </p>
      <p class="rest-timer__time">
        {{ done ? t("log.rest_done") : formatDuration(remaining) }}
      </p>
    </div>
    <div class="rest-timer__actions">
      <AppButton v-if="!done" variant="minimal" large @click="emit('add')">
        {{ t("log.rest_add") }}
      </AppButton>
      <AppButton variant="minimal" large @click="emit('skip')">
        {{ t("log.rest_skip") }}
      </AppButton>
    </div>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.rest-timer {
  @apply flex items-center gap-12 pt-8 pr-8 pb-8 pl-20 rounded-pill bg-popover shadow-floating;
}

.rest-timer__text {
  @apply flex flex-col;

  min-width: 0;

  @apply mr-auto;
}

.rest-timer__label {
  @apply text-meta font-body text-muted;
}

.rest-timer__time {
  @apply text-num-stat font-numeric text-ink tabular-nums;
}

.rest-timer__actions {
  @apply flex gap-8;
}

.rest-timer--done {
  @apply bg-accent-wash inset-ring-2 inset-ring-accent shadow-floating;
}

.rest-timer--done .rest-timer__label,
.rest-timer--done .rest-timer__time {
  @apply text-accent-wash-ink;
}

.rest-timer--done .rest-timer__time {
  @apply text-title font-body;
}
</style>
