<script setup lang="ts">
import { useId, watch } from "vue";
import { useI18n } from "vue-i18n";
import { formatDuration, useAnnouncer } from "@/shared/lib";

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
    <div>
      <p :id="labelId" class="rest-timer__label">
        {{ t("log.rest_label", { n: afterSet }) }}
      </p>
      <p class="rest-timer__time">
        {{ done ? t("log.rest_done") : formatDuration(remaining) }}
      </p>
    </div>
    <div class="rest-timer__actions">
      <button class="rest-timer__button" type="button" @click="emit('add')">
        {{ t("log.rest_add") }}
      </button>
      <button class="rest-timer__button" type="button" @click="emit('skip')">
        {{ t("log.rest_skip") }}
      </button>
    </div>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.rest-timer {
  @apply flex items-center justify-between gap-3 rounded-lg bg-ink px-4 py-3 text-bg;
}

.rest-timer__label {
  @apply text-sm;
}

.rest-timer__time {
  @apply text-2xl font-bold tabular-nums;
}

.rest-timer__actions {
  @apply flex gap-2;
}

.rest-timer__button {
  @apply min-h-11 cursor-pointer rounded-md border border-muted bg-transparent px-3 font-body text-sm font-bold text-bg;
}

.rest-timer--done {
  @apply bg-positive text-surface;
}
</style>
