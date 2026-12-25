<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { formatValue } from "@/shared/lib";

defineProps<{ targets: readonly number[]; measure: string }>();
const { t } = useI18n();

const value = (n: number, measure: string) =>
  formatValue(n, measure, { reps: (v) => v, time: (v) => v });
</script>

<template>
  <ol class="target-sets" :aria-label="t('target_sets.label')">
    <li v-for="(target, i) in targets" :key="i" class="target-sets__set">
      <span class="target-sets__index">{{
        t("target_sets.set", { n: i + 1 })
      }}</span>
      <span class="target-sets__reps">{{ value(target, measure) }}</span>
    </li>
  </ol>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.target-sets {
  @apply m-0 flex list-none flex-wrap gap-2 p-0;
}

.target-sets__set {
  @apply flex min-w-12 flex-col items-center rounded-field border border-field-line bg-field px-3 py-1.5;
}

.target-sets__index {
  @apply text-xs text-muted;
}

.target-sets__reps {
  @apply text-xl font-bold text-ink tabular-nums;
}
</style>
