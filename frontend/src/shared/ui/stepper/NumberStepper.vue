<script setup lang="ts">
import { useId } from "vue";

const props = withDefaults(
  defineProps<{
    label: string;
    // Left out where the value carries its own format (m:ss).
    unit?: string;
    decrementLabel: string;
    incrementLabel: string;
    target?: string;
    valueText?: string;
    // Shown in place of the number, for values with their own format (m:ss).
    display?: string;
    min?: number;
    max?: number;
    step?: number;
    compact?: boolean;
  }>(),
  {
    unit: undefined,
    target: undefined,
    valueText: undefined,
    display: undefined,
    min: 0,
    max: 1000,
    step: 1,
  },
);
const model = defineModel<number>({ required: true });
const labelId = useId();
// Digits typed in a row build one number; focus or any other key starts a new one.
let typing = false;

function set(value: number): void {
  model.value = Math.min(props.max, Math.max(props.min, value));
}

function change(by: number): void {
  set(model.value + by);
}

// The spinbutton keys of 05, "Accessibility": arrows one step, Page keys five, Home and End the bounds.
function onKey(event: KeyboardEvent): void {
  const keys: Record<string, () => void> = {
    ArrowUp: () => change(props.step),
    ArrowDown: () => change(-props.step),
    PageUp: () => change(5 * props.step),
    PageDown: () => change(-5 * props.step),
    Home: () => set(props.min),
    End: () => set(props.max),
    Backspace: () => set(Math.floor(model.value / 10)),
  };
  if (/^\d$/.test(event.key)) {
    set((typing ? model.value * 10 : 0) + Number(event.key));
    typing = true;
  } else if (keys[event.key]) {
    keys[event.key]!();
    typing = event.key === "Backspace";
  } else return;
  event.preventDefault();
}
</script>

<template>
  <div class="stepper" :class="{ 'stepper--compact': compact }">
    <span :id="labelId" class="stepper__label">
      {{ label }}
      <span v-if="target" class="stepper__target">{{ target }}</span>
    </span>
    <div class="stepper__control">
      <button
        class="stepper__button"
        type="button"
        :aria-label="decrementLabel"
        @click="change(-step)"
      >
        −
      </button>
      <output
        class="stepper__value"
        role="spinbutton"
        tabindex="0"
        :aria-labelledby="labelId"
        :aria-valuenow="model"
        :aria-valuemin="min"
        :aria-valuemax="max"
        :aria-valuetext="valueText"
        @focus="typing = false"
        @keydown="onKey"
      >{{ display ?? model
      }}<span v-if="unit" class="stepper__unit">{{ unit }}</span></output
      >
      <button
        class="stepper__button"
        type="button"
        :aria-label="incrementLabel"
        @click="change(step)"
      >
        +
      </button>
    </div>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.stepper {
  @apply flex flex-col gap-2;
}

.stepper__label {
  @apply flex items-baseline justify-between text-sm font-bold text-muted;
}

.stepper__target {
  @apply font-regular;
}

.stepper__control {
  @apply grid grid-cols-3 items-stretch overflow-hidden rounded-field border border-line bg-surface;
}

.stepper__button {
  @apply flex min-h-20 cursor-pointer items-center justify-center border-0 bg-fill font-body text-2xl font-bold text-ink hover:bg-fill-hover active:bg-fill-pressed;
}

.stepper__value {
  @apply flex flex-col items-center justify-center text-hero font-bold text-ink tabular-nums;
}

.stepper__unit {
  @apply -mt-2 text-sm font-regular text-muted;
}

.stepper--compact .stepper__button {
  @apply min-h-12 text-xl;
}

.stepper--compact .stepper__value {
  @apply text-2xl;
}
</style>
