<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { VisuallyHidden } from "@/shared/ui";

export interface SetRow {
  position: number;
  reps: number | null;
  status: "saved" | "pending" | "current" | "upcoming";
}

defineProps<{ rows: SetRow[] }>();
const emit = defineEmits<{ select: [position: number] }>();
const { t } = useI18n();
</script>

<template>
  <ol class="set-list" :aria-label="t('log.sets')">
    <li
      v-for="row in rows"
      :key="row.position"
      class="set-list__item"
      :class="{
        'set-list__item--current': row.status === 'current',
        'set-list__item--pending': row.status === 'pending',
        'set-list__item--upcoming': row.status === 'upcoming',
      }"
      :aria-current="row.status === 'current' ? 'step' : undefined"
    >
      <component
        :is="
          row.status === 'saved' || row.status === 'pending' ? 'button' : 'div'
        "
        class="set-list__row"
        :type="
          row.status === 'saved' || row.status === 'pending'
            ? 'button'
            : undefined
        "
        @click="emit('select', row.position)"
      >
        <span class="set-list__index">{{
          t("log.set_index", { n: row.position + 1 })
        }}</span>
        <span class="set-list__value"
          ><template v-if="row.reps !== null"
            >{{ row.reps
            }}<span class="set-list__unit">{{
              t("log.reps_unit")
            }}</span></template
          ></span
        >
        <span v-if="row.status === 'saved'" class="set-list__status">
          <svg
            class="set-list__icon"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <path d="M5 12.5 10 17l9-10" />
          </svg>
          <VisuallyHidden>{{ t("log.status_saved") }}</VisuallyHidden>
        </span>
        <span v-else-if="row.status === 'pending'" class="set-list__status">{{
          t("log.status_pending")
        }}</span>
        <span v-else-if="row.status === 'current'" class="set-list__status">{{
          t("log.status_now")
        }}</span>
      </component>
    </li>
  </ol>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.set-list {
  @apply m-0 flex list-none flex-col p-0;
}

.set-list__item {
  @apply border-b border-line;
}

.set-list__row {
  @apply flex min-h-14 w-full items-center gap-4 border-0 bg-transparent py-2 text-left font-body;
}

.set-list__row:enabled {
  @apply cursor-pointer;
}

.set-list__index {
  @apply w-14 text-sm text-muted;
}

.set-list__value {
  @apply flex-1 text-xl font-bold text-ink tabular-nums;
}

.set-list__unit {
  @apply ml-1 text-sm font-regular text-muted;
}

.set-list__status {
  @apply flex items-center text-sm text-positive;
}

.set-list__icon {
  @apply size-5;
}

.set-list__item--pending .set-list__status {
  @apply text-caution;
}

.set-list__item--upcoming .set-list__value {
  @apply font-regular text-muted;
}

.set-list__item--current {
  @apply -mx-3 rounded-md border-b-0 bg-accent-wash px-3;
}

.set-list__item--current .set-list__status {
  @apply font-bold text-accent-strong;
}
</style>
