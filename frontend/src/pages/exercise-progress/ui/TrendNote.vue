<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { Trend } from "@/shared/api";
import { formatSigned } from "@/shared/lib";
import { AppBadge, VisuallyHidden } from "@/shared/ui";

const props = defineProps<{
  trend: Trend;
  measure: string;
  // Sessions with a value so far, for the "you have {n}" of a trend not shown yet.
  sessions: number;
}>();
const { t } = useI18n();

const rate = (perWeek: number | null) => formatSigned(perWeek ?? 0, 1);
// Only a constant series has every pairwise slope at zero (03-analytics.md, M-03).
const flat = computed(
  () =>
    props.trend.slope_per_week === 0 &&
    props.trend.p25_per_week === 0 &&
    props.trend.p75_per_week === 0,
);
const established = computed(() => props.trend.reliability === "established");
</script>

<template>
  <div class="trend-note">
    <p v-if="!trend.shown" class="trend-note__text">
      {{ t("exercise_progress.trend_insufficient", { n: sessions }) }}
    </p>
    <p v-else-if="flat" class="trend-note__text">
      {{ t("exercise_progress.trend_flat", { n: trend.sessions }) }}
    </p>
    <template v-else>
      <i18n-t
        keypath="exercise_progress.trend"
        tag="p"
        class="trend-note__text"
      >
        <template #trend>{{ rate(trend.slope_per_week) }}</template>
        <template #unit>{{
          measure === "time"
            ? t("exercise_progress.seconds")
            : t("exercise_progress.reps")
        }}</template>
        <template #p25>{{ rate(trend.p25_per_week) }}</template>
        <template #p75>{{ rate(trend.p75_per_week) }}</template>
      </i18n-t>
      <p class="trend-note__meta">
        <i18n-t keypath="exercise_progress.trend_basis">
          <template #reliability
          ><AppBadge>{{
            established
              ? t("exercise_progress.established")
              : t("exercise_progress.tentative")
          }}</AppBadge><VisuallyHidden>{{ ":" }}</VisuallyHidden></template
          >
          <template #n>{{ trend.sessions }}</template>
        </i18n-t>
        {{
          established
            ? t("exercise_progress.trend_established_note")
            : t("exercise_progress.trend_tentative_note")
        }}
      </p>
    </template>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.trend-note {
  @apply flex flex-col gap-2 border-t border-line pt-4;
}

.trend-note__text {
  @apply text-base text-ink;
}

.trend-note__meta {
  @apply text-xs text-muted;
}
</style>
