<script setup lang="ts">
import { useId } from "vue";
import { useI18n } from "vue-i18n";
import type { Insight } from "@/shared/api";
import { formatLocalShortDate, formatValue } from "@/shared/lib";

// measureOf names each exercise's measure, so a timed best reads m:ss (05, "Measure").
const props = defineProps<{
  insights: readonly Insight[];
  measureOf: (exerciseId: string) => string;
}>();
const { t } = useI18n();
const idPrefix = useId();

const value = (n: number, exerciseId: string) =>
  formatValue(n, props.measureOf(exerciseId), {
    reps: (v) => v,
    time: (v) => v,
  });
const oneDecimal = (n: number | null) => (n ?? 0).toFixed(1);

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
              local_date: formatLocalShortDate(item.local_date),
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
      <svg
        class="insight-list__icon"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="1.8"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
      >
        <template v-if="insight.kind === 'new_pr'">
          <path d="M8 4h8v5a4 4 0 0 1-8 0z" />
          <path
            d="M8 6H5a3 3 0 0 0 3 4M16 6h3a3 3 0 0 1-3 4M12 13v4M8.5 20h7"
          />
        </template>
        <template v-else-if="insight.kind === 'plateau'">
          <path d="M3 12h15" />
          <path d="M15 8l4 4-4 4" />
        </template>
        <template v-else-if="insight.kind === 'long_break'">
          <circle cx="12" cy="12" r="8.5" />
          <path d="M12 7v5l3 2" />
        </template>
        <template
          v-else-if="
            insight.headline_key === 'insight.consistency.headline_down'
          "
        >
          <path d="M3 7l6 6 4-4 8 8" />
          <path d="M21 12v5h-5" />
        </template>
        <template v-else>
          <path d="M3 17l6-6 4 4 8-8" />
          <path d="M21 12V7h-5" />
        </template>
      </svg>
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
  </ul>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.insight-list {
  @apply m-0 flex list-none flex-col gap-0 p-0;
}

.insight-list__item {
  @apply flex gap-3 border-b border-line py-3 first:pt-0 last:border-b-0 last:pb-0;
}

.insight-list__icon {
  @apply mt-0.5 size-5 shrink-0 text-muted;
}

.insight-list__item--pr .insight-list__icon {
  @apply text-accent;
}

.insight-list__item--trend-down .insight-list__icon {
  @apply text-caution;
}

.insight-list__text {
  @apply flex flex-col gap-1;
}

.insight-list__headline {
  @apply font-bold text-ink underline-offset-4 hover:underline;
}

.insight-list__detail {
  @apply text-sm text-muted;
}
</style>
