<script setup lang="ts">
import { useId } from "vue";
import { useI18n } from "vue-i18n";
import type { Insight } from "@/shared/api";
import { formatLocalDay, formatLocalShortDate, formatValue } from "@/shared/lib";
import { AppIcon, type IconName } from "@/shared/ui";

// measureOf names each exercise's measure, so a timed best reads m:ss (05, "Measure").
const props = withDefaults(
  defineProps<{
    insights?: readonly Insight[];
    measureOf?: (exerciseId: string) => string;
    // Lines without a headline, each about a break.
    breaks?: readonly string[];
  }>(),
  { insights: () => [], measureOf: () => "reps", breaks: () => [] },
);
const { t } = useI18n();
const idPrefix = useId();

const value = (n: number, exerciseId: string) =>
  formatValue(n, props.measureOf(exerciseId), {
    reps: (v) => v,
    time: (v) => v,
  });
const oneDecimal = (n: number | null) => (n ?? 0).toFixed(1);

function icon({ kind, headline_key }: Insight): IconName {
  if (kind === "new_pr") return "trophy";
  if (kind === "plateau") return "arrow-right";
  if (kind === "long_break") return "clock";
  return headline_key === "insight.consistency.headline_down"
    ? "trend-down"
    : "trend-up";
}

// Keys and parameters per kind: 03-analytics.md, "Insight cards".
function words({ headline_key, params: p }: Insight): {
  headline: string;
  detail: string | null;
} {
  const id = p.exercise_id ?? "";
  switch (headline_key) {
    case "insight.long_break.headline":
      return {
        headline: t("insight.long_break.headline", {
          days: p.days,
          exercise: p.exercise,
        }),
        detail: t("insight.long_break.detail", {
          last_value: value(p.last_value ?? 0, id),
        }),
      };
    case "insight.new_pr.headline":
      return {
        headline: t(
          "insight.new_pr.headline",
          { count: p.count },
          p.count ?? 0,
        ),
        detail: (p.items ?? [])
          .map((item) =>
            t("insight.new_pr.item", {
              exercise: item.exercise,
              value: value(item.value, item.exercise_id),
              local_date: formatLocalDay(item.local_date),
            }),
          )
          .join(", "),
      };
    case "insight.plateau.headline":
      return {
        headline: t("insight.plateau.headline", { exercise: p.exercise }),
        detail: null,
      };
    default: {
      const rates = {
        last4_per_week: oneDecimal(p.last4_per_week),
        prev4_per_week: oneDecimal(p.prev4_per_week),
      };
      return {
        headline:
          headline_key === "insight.consistency.headline_up"
            ? t("insight.consistency.headline_up", rates)
            : t("insight.consistency.headline_down", rates),
        detail:
          p.longest_gap_from && p.longest_gap_to
            ? t("insight.consistency.detail", {
                longest_gap_days: p.longest_gap_days,
                longest_gap_from: formatLocalShortDate(p.longest_gap_from),
                longest_gap_to: formatLocalShortDate(p.longest_gap_to),
              })
            : null,
      };
    }
  }
}
</script>

<template>
  <ul class="insight-list">
    <li
      v-for="(insight, i) in insights"
      :key="i"
      class="insight-list__item"
      :class="{
        'insight-list__item--pr': insight.kind === 'new_pr',
        'insight-list__item--trend-down':
          insight.headline_key === 'insight.consistency.headline_down',
      }"
    >
      <AppIcon class="insight-list__icon" :name="icon(insight)" :size="20" />
      <span class="insight-list__text">
        <RouterLink
          class="insight-list__headline"
          :to="{ name: insight.link.route, params: insight.link.params }"
          :aria-describedby="
            words(insight).detail ? `${idPrefix}-${i}` : undefined
          "
        >{{ words(insight).headline }}</RouterLink
        >
        <span
          v-if="words(insight).detail"
          :id="`${idPrefix}-${i}`"
          class="insight-list__detail"
        >{{ words(insight).detail }}</span
        >
      </span>
    </li>
    <li v-for="line in breaks" :key="line" class="insight-list__item">
      <AppIcon class="insight-list__icon" name="clock" :size="20" />
      <span class="insight-list__text">
        <span class="insight-list__detail">{{ line }}</span>
      </span>
    </li>
  </ul>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.insight-list {
  @apply m-0 flex list-none flex-col gap-3.5 p-0;
}

.insight-list__item {
  @apply flex gap-2.5;
}

.insight-list__icon {
  @apply box-content rounded-pill bg-fill p-2.5 text-ink;
}

.insight-list__item--pr .insight-list__icon {
  @apply bg-accent-wash text-accent;
}

.insight-list__item--trend-down .insight-list__icon {
  @apply text-ink;
}

.insight-list__text {
  @apply flex min-w-0 flex-col self-center;
}

.insight-list__headline {
  @apply relative text-sm font-medium text-ink no-underline after:absolute after:-inset-1.75;
}

.insight-list__detail {
  @apply text-xs text-muted;
}
</style>
