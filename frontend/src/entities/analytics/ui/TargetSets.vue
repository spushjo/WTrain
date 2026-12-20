<script setup lang="ts">
import { useId } from "vue";
import { useI18n } from "vue-i18n";
import { formatValue } from "@/shared/lib";

defineProps<{ targets: readonly number[]; measure: string }>();
const { t } = useI18n();
const labelId = useId();

const value = (n: number, measure: string) =>
  formatValue(n, measure, { reps: (v) => v, time: (v) => v });
</script>

<template>
  <div class="target-sets">
    <span :id="labelId" class="target-sets__label">{{
      t("target_sets.label")
    }}</span>
    <ol class="target-sets__list" :aria-labelledby="labelId">
      <li v-for="(target, i) in targets" :key="i" class="target-sets__set">
        <span class="target-sets__index">{{
          t("target_sets.set", { n: i + 1 })
        }}</span>
        <span class="target-sets__reps">{{ value(target, measure) }}</span>
      </li>
    </ol>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.target-sets {
  @apply flex flex-col gap-8;
}

.target-sets__label {
  @apply text-meta font-body text-muted;
}

.target-sets__list {
  @apply flex flex-wrap gap-8;
}

.target-sets__set {
  @apply inline-flex items-center gap-6;

  height: var(--size-chip-reaction);
  padding: 0 var(--spacing-10);

  @apply rounded-pill bg-sunken;
}

.target-sets__index {
  @apply text-meta font-body text-muted;
}

.target-sets__reps {
  @apply text-num-small font-numeric text-ink tabular-nums;
}
</style>
