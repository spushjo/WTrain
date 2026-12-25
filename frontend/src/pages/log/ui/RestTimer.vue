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
    role="timer"
    aria-live="off"
    :aria-labelledby="labelId"
  >
    <div>
      <p :id="labelId" class="rest-timer__label">
        {{ t("log.rest_label", { n: afterSet }) }}
      </p>
      <p class="rest-timer__time" :class="{ 'rest-timer__time--over': done }">
        {{ done ? t("log.rest_done") : formatDuration(remaining) }}
      </p>
    </div>
    <div class="rest-timer__actions">
      <button class="rest-timer__button" type="button" @click="emit('add')">
        {{ t("log.rest_add") }}
      </button>
      <button class="rest-timer__button" type="button" @click="emit('skip')">
        {{ done ? t("log.rest_close") : t("log.rest_skip") }}
      </button>
    </div>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.rest-timer {
  @apply flex flex-wrap items-center justify-between gap-x-3 gap-y-2;
}

.rest-timer__label {
  @apply text-xs text-muted;
}

.rest-timer__time {
  @apply text-2xl leading-none font-medium whitespace-nowrap text-ink tabular-nums;
}

/* A phone may not vibrate, so the end of the rest also has to be seen. */
.rest-timer__time--over {
  @apply text-accent;
}

.rest-timer__actions {
  @apply flex flex-wrap gap-2;
}

.rest-timer__button {
  @apply flex h-12 cursor-pointer items-center justify-center rounded-pill border-0 bg-fill px-4 font-body text-base leading-none font-medium whitespace-nowrap text-ink hover:bg-fill-hover active:bg-fill-pressed;
}
</style>
