<script setup lang="ts">
import { RadioGroupItem, RadioGroupRoot } from "reka-ui";
import { useId } from "vue";
import AppIcon from "../icon/AppIcon.vue";

export interface SegmentedOption {
  value: string;
  label: string;
}

defineProps<{
  legend: string;
  options: SegmentedOption[];
  // Six short options on one row of a phone.
  tight?: boolean;
  // Why the choice can't change; it locks the options.
  locked?: string;
}>();
const model = defineModel<string>({ required: true });
const legendId = useId();
const hintId = useId();
</script>

<template>
  <fieldset class="segmented" :class="{ 'segmented--tight': tight }">
    <legend :id="legendId" class="segmented__legend">{{ legend }}</legend>
    <RadioGroupRoot
      v-model="model"
      class="segmented__options"
      orientation="horizontal"
      :aria-labelledby="legendId"
      :aria-describedby="locked && hintId"
      :disabled="!!locked"
    >
      <RadioGroupItem
        v-for="option in options"
        :key="option.value"
        :value="option.value"
        class="segmented__option"
        :class="{ 'segmented__option--selected': option.value === model }"
      >
        <AppIcon
          v-if="option.value === model"
          class="segmented__tick"
          name="tick"
          :size="16"
        /><span class="segmented__label">{{ option.label }}</span>
      </RadioGroupItem>
    </RadioGroupRoot>
    <p v-if="locked" :id="hintId" class="segmented__hint">{{ locked }}</p>
  </fieldset>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.segmented {
  @apply m-0 flex min-w-0 flex-col border-0 p-0;
}

.segmented__legend {
  @apply mb-2 p-0 text-sm text-muted;
}

.segmented__options {
  @apply flex flex-wrap gap-2;
}

.segmented__option {
  @apply flex min-h-12 min-w-14 cursor-pointer items-center justify-center rounded-pill border-0 bg-fill px-5 font-body text-base leading-none font-medium text-ink transition-colors duration-100 ease-linear hover:bg-fill-hover active:bg-fill-pressed;
}

/* Room above and below a long name that wraps; one line keeps the height of the option. */
.segmented__label {
  @apply min-w-0 py-1.75 leading-5;
}

.segmented__option--selected {
  @apply bg-accent-fill text-accent-ink hover:bg-accent-fill-hover active:bg-accent-fill-pressed;
}

.segmented__option[disabled] {
  @apply pointer-events-none opacity-50;
}

.segmented__hint {
  @apply mt-1 text-xs text-muted;
}

.segmented--tight .segmented__options {
  @apply max-sm:justify-between max-sm:gap-x-0.5;
}

.segmented--tight .segmented__option {
  @apply max-sm:min-w-12 max-sm:px-1;
}

.segmented--tight .segmented__option--selected {
  @apply max-sm:px-2.5;
}

.segmented__tick {
  @apply mr-1;
}
</style>
