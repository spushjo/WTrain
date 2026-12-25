<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { formatDuration, formatMass } from "@/shared/lib";
import {
  AppButton,
  AppIcon,
  type IconName,
  VisuallyHidden,
} from "@/shared/ui";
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

const icons: Record<SetRow["status"], IconName> = {
  saved: "circle-tick",
  pending: "clock",
  failed: "circle-cross",
  current: "radio-on",
  upcoming: "radio-off",
};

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
        <AppIcon
          class="set-list__icon"
          :class="{ 'set-list__icon--saved': row.status === 'saved' }"
          :name="icons[row.status]"
        />
        <span class="set-list__index">{{
          t("log.set_index", { n: row.position + 1 })
        }}</span>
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
        <span v-if="row.status === 'saved'" class="set-list__status">
          <VisuallyHidden>{{ t("log.status_saved") }}</VisuallyHidden>
        </span>
        <span v-else-if="row.status === 'pending'" class="set-list__status">{{
          t("log.status_pending")
        }}</span>
        <span v-else-if="row.status === 'failed'" class="set-list__status">{{
          t("log.status_failed")
        }}</span>
        <span v-else-if="row.status === 'current'" class="set-list__status">{{
          t("log.status_now")
        }}</span>
      </component>
      <AppButton
        v-if="row.status === 'failed'"
        class="set-list__action"
        variant="secondary"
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
  @apply m-0 flex list-none flex-col p-0;
}

.set-list__item {
  @apply border-b border-line;
}

.set-list__row {
  @apply flex min-h-14 w-full items-center gap-3 border-0 bg-transparent py-2 text-left font-body;
}

.set-list__row:enabled {
  @apply cursor-pointer;
}

.set-list__index {
  @apply w-14 text-sm text-ink;
}

.set-list__value {
  @apply flex-1 text-xl font-bold text-ink tabular-nums;
}

.set-list__unit {
  @apply ml-1 text-sm font-regular text-muted;
}

.set-list__detail {
  @apply text-sm text-muted tabular-nums;
}

.set-list__status {
  @apply flex items-center text-sm text-ink;
}

.set-list__icon {
  @apply text-muted;
}

.set-list__icon--saved {
  @apply text-positive;
}

.set-list__item--current .set-list__icon {
  @apply text-accent;
}

.set-list__item--upcoming .set-list__icon {
  @apply text-check;
}

.set-list__item--failed .set-list__icon {
  @apply text-negative;
}

.set-list__item--failed {
  @apply flex items-center gap-3;
}

.set-list__item--failed .set-list__status {
  @apply font-bold text-ink;
}

.set-list__action {
  @apply shrink-0;
}

.set-list__item--upcoming .set-list__value {
  @apply font-regular text-muted;
}

.set-list__item--current {
  @apply -mx-3 rounded-pill border-b-0 bg-selected px-3;
}

.set-list__item--current .set-list__status {
  @apply font-bold text-ink;
}
</style>
