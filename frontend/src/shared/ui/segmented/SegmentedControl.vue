<script setup lang="ts">
import { RadioGroupItem, RadioGroupRoot } from "reka-ui";
import { useId } from "vue";
import { icons } from "@/shared/lib";

export interface SegmentedOption {
  value: string;
  label: string;
}

defineProps<{
  legend: string;
  options: SegmentedOption[];
  // The joined track of equal segments (the RIR control).
  track?: boolean;
  hint?: string;
  disabled?: boolean;
}>();
const model = defineModel<string>({ required: true });
const legendId = useId();
const hintId = useId();
</script>

<template>
  <fieldset class="segmented" :class="{ 'segmented--track': track }">
    <legend :id="legendId" class="segmented__legend">{{ legend }}</legend>
    <RadioGroupRoot
      v-model="model"
      class="segmented__options"
      orientation="horizontal"
      :disabled="disabled"
      :aria-labelledby="legendId"
      :aria-describedby="hint ? hintId : undefined"
    >
      <RadioGroupItem
        v-for="option in options"
        :key="option.value"
        :value="option.value"
        class="segmented__option"
        :class="{ 'segmented__option--selected': option.value === model }"
      >
        <!-- Selection is a check and a ring as well as a colour (05, "Accessibility"). -->
        <svg
          class="segmented__check"
          viewBox="0 0 24 24"
          width="16"
          height="16"
          fill="none"
          stroke="currentColor"
          stroke-width="2.1"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        >
          <path v-for="d in icons.check" :key="d" :d="d" />
        </svg>
        {{ option.label }}
      </RadioGroupItem>
    </RadioGroupRoot>
    <p v-if="hint" :id="hintId" class="segmented__hint">{{ hint }}</p>
  </fieldset>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.segmented {
  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
}

.segmented__legend {
  @apply mb-8;

  padding: 0;

  @apply text-label font-body text-ink;
}

.segmented__options {
  @apply flex flex-wrap gap-8;
}

.segmented__option {
  @apply inline-flex items-center justify-center gap-6;

  height: var(--size-control-xl);
  padding: 0 var(--spacing-16);
  border: 0;

  @apply rounded-pill bg-sunken text-ink text-button-m font-body cursor-pointer;
}

.segmented__option:hover {
  @apply bg-sunken-hover;
}

.segmented__option:active {
  @apply bg-sunken-pressed;
}

.segmented__check {
  @apply hidden text-accent;
}

.segmented__option--selected {
  @apply bg-accent-wash text-accent-wash-ink inset-ring-2 inset-ring-accent;
}

.segmented__option--selected:hover {
  @apply bg-accent-wash;
}

.segmented__option--selected .segmented__check {
  @apply inline-flex;
}

.segmented__option[disabled],
.segmented__option[data-disabled] {
  opacity: var(--opacity-disabled);

  @apply cursor-not-allowed;
}

.segmented__hint {
  @apply mt-8 text-meta font-body text-muted;
}

.segmented--track .segmented__options {
  @apply grid;

  grid-auto-columns: minmax(0, 1fr);
  grid-auto-flow: column;
  gap: 0;

  @apply rounded-pill bg-sunken;
}

.segmented--track .segmented__option {
  min-width: 0;
  padding: 0;

  @apply bg-transparent;
}

.segmented--track .segmented__option:hover {
  @apply bg-sunken-hover;
}

.segmented--track .segmented__option--selected,
.segmented--track .segmented__option--selected:hover {
  @apply bg-accent-wash;
}

.segmented--track .segmented__check {
  @apply hidden;
}
</style>
