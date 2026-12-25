<script setup lang="ts">
import { ref, watch } from "vue";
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

// Only the tick of a set saved while the screen is open pops in, not those it opened with (05, "Motion").
const savedHere = ref(new Set<number>());
watch(
  () => props.rows.map((r) => r.status),
  (now, before) =>
    now.forEach((status, i) => {
      const { position } = props.rows[i]!;
      if (status !== "saved") savedHere.value.delete(position);
      else if (before[i] === "pending" || before[i] === "failed")
        savedHere.value.add(position);
    }),
);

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
        'set-list__item--logged': logged(row),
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
          :class="{
            'set-list__icon--saved': row.status === 'saved',
            'set-list__icon--new':
              row.status === 'saved' && savedHere.has(row.position),
          }"
          :name="icons[row.status]"
        />
        <span class="set-list__index">{{
          t("log.set_index", { n: row.position + 1 })
        }}</span>
        <span class="set-list__result">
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
  @apply m-0 flex list-none flex-col p-0;
}

.set-list__item {
  @apply flex min-h-12 items-center rounded-pill px-2;
}

/* A tap opens a logged set for correction. */
.set-list__item--logged {
  @apply hover:bg-selected active:bg-selected;
}

.set-list__row {
  @apply flex min-w-0 flex-1 items-center self-stretch rounded-pill border-0 bg-transparent p-0 text-left font-body text-base;
}

.set-list__item--logged .set-list__row {
  @apply cursor-pointer;
}

.set-list__item--current {
  @apply bg-selected;
}

.set-list__icon {
  @apply mr-3 shrink-0 text-muted;
}

.set-list__icon--saved {
  @apply text-positive;
}

.set-list__icon--new {
  @apply animate-pop;
}

.set-list__item--current .set-list__icon {
  @apply text-accent;
}

.set-list__index {
  @apply w-16 min-w-12 text-ink;
}

/* A load and a side go below the value when the row is too narrow. */
.set-list__result {
  @apply flex min-w-min flex-1 flex-wrap items-baseline gap-x-3 whitespace-nowrap;
}

.set-list__value {
  @apply font-medium text-ink tabular-nums;
}

.set-list__unit {
  @apply ml-1 text-sm font-regular text-muted;
}

.set-list__detail {
  @apply text-sm text-muted tabular-nums;
}

.set-list__status {
  @apply mx-2 text-sm text-ink;
}

.set-list__item--upcoming .set-list__icon {
  @apply text-check;
}

.set-list__item--upcoming .set-list__value {
  @apply font-regular text-muted;
}

.set-list__item--failed .set-list__icon {
  @apply text-negative;
}

/* A phone with its text enlarged to about 150 % or more: "Now" goes below what does not fit beside it. */
@media (width < 15rem) {
  .set-list__item,
  .set-list__row {
    @apply flex-wrap;
  }

  .set-list__icon {
    @apply mr-2;
  }

  .set-list__status {
    @apply mx-0;
  }
}
</style>
