<script setup lang="ts">
import { RadioGroupItem, RadioGroupRoot } from "reka-ui";
import { useId } from "vue";

export interface SegmentedOption {
  value: string;
  label: string;
}

defineProps<{ legend: string; options: SegmentedOption[] }>();
const model = defineModel<string>({ required: true });
const legendId = useId();
</script>

<template>
  <fieldset class="segmented">
    <legend :id="legendId" class="segmented__legend">{{ legend }}</legend>
    <RadioGroupRoot
      v-model="model"
      class="segmented__options"
      orientation="horizontal"
      :aria-labelledby="legendId"
    >
      <RadioGroupItem
        v-for="option in options"
        :key="option.value"
        :value="option.value"
        class="segmented__option"
        :class="{ 'segmented__option--selected': option.value === model }"
      >
        {{ option.label }}
      </RadioGroupItem>
    </RadioGroupRoot>
  </fieldset>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.segmented {
  @apply flex flex-col gap-2;
}

.segmented__legend {
  @apply text-sm font-bold text-muted;
}

.segmented__options {
  @apply grid auto-cols-fr grid-flow-col gap-1 rounded-pill bg-fill p-1;
}

.segmented__option {
  @apply flex min-h-12 cursor-pointer items-center justify-center rounded-pill border-0 bg-transparent font-body text-base font-medium text-muted;
}

.segmented__option--selected {
  @apply bg-surface text-ink shadow-raised;
}
</style>
