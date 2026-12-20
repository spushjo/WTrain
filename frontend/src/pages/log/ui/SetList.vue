<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { formatDuration, formatMass, icons } from "@/shared/lib";
import { AppButton, VisuallyHidden } from "@/shared/ui";
import type { SetRow } from "../model/prefill";

const props = defineProps<{
  rows: SetRow[];
  measure: string;
  loadMode: string;
  unitSystem: string;
}>();
const emit = defineEmits<{
  select: [position: number];
  retry: [position: number];
}>();
const { t } = useI18n();

// An external load is the whole weight; a bodyweight one is added to the body, so it reads "+".
function load(grams: number | null): string | null {
  const external = props.loadMode === "external";
  if (grams === null || (!external && grams === 0)) return null;
  const value = formatMass(grams, props.unitSystem);
  if (props.unitSystem === "imperial")
    return external
      ? t("log.load_imperial", { value })
      : t("log.added_load_imperial", { value });
  return external
    ? t("log.load_metric", { value })
    : t("log.added_load_metric", { value });
}

// A logged row opens the set for correction, whatever became of its write.
function logged(row: SetRow): boolean {
  return row.status !== "current" && row.status !== "upcoming";
}

function side(row: SetRow): string | null {
  if (row.side === "left") return t("log.side_left");
  return row.side === "right" ? t("log.side_right") : null;
}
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
        'set-list__item--failed': row.status === 'failed',
      }"
      :aria-current="row.status === 'current' ? 'step' : undefined"
    >
      <component
        :is="logged(row) ? 'button' : 'div'"
        class="set-list__row"
        :type="logged(row) ? 'button' : undefined"
        @click="emit('select', row.position)"
      >
        <span class="set-list__index">{{
          t("log.set_index", { n: row.position + 1 })
        }}</span>
        <span class="set-list__main">
          <span class="set-list__value"
          ><template v-if="row.value !== null && measure === 'time'">{{
            formatDuration(row.value)
          }}</template
          ><template v-else-if="row.value !== null"
          >{{ row.value
          }}<span class="set-list__unit">{{
            t("log.reps_unit")
          }}</span></template
          ></span
          >
          <span v-if="load(row.loadG)" class="set-list__detail">{{
            load(row.loadG)
          }}</span>
          <span v-if="side(row)" class="set-list__detail">{{ side(row) }}</span>
        </span>
        <span v-if="row.status === 'saved'" class="set-list__status">
          <svg
            class="set-list__icon"
            viewBox="0 0 24 24"
            width="16"
            height="16"
            fill="none"
            stroke="currentColor"
            stroke-width="2.1"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <path v-for="d in icons.check" :key="d" :d="d" />
          </svg>
          <VisuallyHidden>{{ t("log.status_saved") }}</VisuallyHidden>
        </span>
        <span v-else-if="row.status === 'pending'" class="set-list__status">
          <svg
            class="set-list__icon"
            viewBox="0 0 24 24"
            width="16"
            height="16"
            fill="none"
            stroke="currentColor"
            stroke-width="2.1"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <path v-for="d in icons.sync" :key="d" :d="d" />
          </svg>
          {{ t("log.status_pending") }}
        </span>
        <span v-else-if="row.status === 'failed'" class="set-list__status">
          <svg
            class="set-list__icon"
            viewBox="0 0 24 24"
            width="16"
            height="16"
            fill="none"
            stroke="currentColor"
            stroke-width="2.1"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <path v-for="d in icons.alert" :key="d" :d="d" />
          </svg>
          {{ t("log.status_failed") }}
        </span>
        <span v-else-if="row.status === 'current'" class="set-list__status">{{
          t("log.status_now")
        }}</span>
      </component>
      <AppButton
        v-if="row.status === 'failed'"
        class="set-list__action"
        variant="secondary"
        small
        :aria-label="t('log.retry_set', { n: row.position + 1 })"
        @click="emit('retry', row.position)"
      >{{ t("log.retry") }}</AppButton
      >
    </li>
  </ol>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.set-list {
  @apply flex flex-col gap-4;
}

.set-list__item {
  @apply flex items-center gap-8;
}

.set-list__row {
  @apply grid flex-1;

  grid-template-columns: var(--size-control-xl) minmax(0, 1fr) auto;

  @apply items-center gap-8 w-full;

  min-height: var(--size-target-workout);
  padding: 0 var(--spacing-16);
  border: 0;

  @apply rounded-pill bg-transparent text-ink text-left text-body font-body;
}

.set-list__row[type="button"] {
  @apply cursor-pointer;
}

.set-list__row[type="button"]:hover {
  @apply bg-sunken;
}

.set-list__row[type="button"]:active {
  @apply bg-sunken-pressed;
}

.set-list__main {
  @apply flex flex-wrap items-baseline;

  min-width: 0;
}

.set-list__index {
  @apply text-meta font-body text-muted;
}

.set-list__value {
  @apply text-num-body font-numeric tabular-nums;
}

.set-list__unit {
  @apply ml-4 text-body-small font-body text-muted;
}

.set-list__detail {
  @apply ml-8 text-meta font-body text-muted;
}

.set-list__status {
  @apply inline-flex items-center gap-6 text-meta-strong font-body text-muted;
}

.set-list__icon {
  @apply text-positive;
}

.set-list__item--current .set-list__row,
.set-list__item--current .set-list__row[type="button"]:hover {
  @apply bg-accent-wash inset-ring-2 inset-ring-accent;
}

.set-list__item--current .set-list__status,
.set-list__item--current .set-list__index,
.set-list__item--current .set-list__unit,
.set-list__item--current .set-list__detail {
  @apply text-accent-wash-ink;
}

.set-list__item--pending .set-list__status,
.set-list__item--pending .set-list__icon {
  @apply text-caution;
}

.set-list__item--upcoming .set-list__value,
.set-list__item--upcoming .set-list__index {
  @apply text-muted font-regular;
}

.set-list__item--failed .set-list__status,
.set-list__item--failed .set-list__icon {
  @apply text-negative;
}

.set-list__action {
  @apply flex-none;
}
</style>
