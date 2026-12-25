<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { NextSession } from "@/shared/api";
import { formatValue } from "@/shared/lib";
import { StatValue } from "@/shared/ui";
import TargetSets from "./TargetSets.vue";

const props = defineProps<{
  next: NextSession;
  measure: string;
  // The one large number of Today; without it the target stands in a right column.
  hero?: boolean;
  label?: string;
}>();
const { t } = useI18n();

// 05, "Today": the target, its unit and the reason line, in m:ss for a timed exercise.
const target = computed(() => {
  const sets = props.next.per_set.length;
  return formatValue(props.next.target_total, props.measure, {
    reps: (value) => ({ value, unit: t("today.target_unit", { sets }) }),
    time: (value) => ({ value, unit: t("today.target_unit_time", { sets }) }),
  });
});

const reason = computed(() => {
  const last = formatValue(props.next.last_value, props.measure, {
    reps: (v) => v,
    time: (v) => v,
  });
  switch (props.next.reason_key) {
    case "ns.reason.best_of_last3":
      return t("ns.reason.best_of_last3", { last });
    case "ns.reason.reentry":
      return t("ns.reason.reentry", { last });
    default:
      return props.measure === "time"
        ? t("ns.reason.last_plus_one_time", { last })
        : t("ns.reason.last_plus_one", { last });
  }
});
</script>

<template>
  <div class="next-target">
    <StatValue
      :hero="hero"
      :aside="!hero"
      :label="label ?? t('today.target_label')"
      :value="target.value"
      :unit="target.unit"
      :delta="reason"
    />
    <TargetSets :targets="next.per_set" :measure="measure" />
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.next-target {
  @apply flex flex-col gap-3;
}
</style>
