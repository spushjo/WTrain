<script setup lang="ts">
import { useId } from "vue";
import { icons } from "@/shared/lib";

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
        <svg
          viewBox="0 0 24 24"
          :width="compact ? 24 : 28"
          :height="compact ? 24 : 28"
          fill="none"
          stroke="currentColor"
          :stroke-width="compact ? 2 : 1.63"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        >
          <path v-for="d in icons.minus" :key="d" :d="d" />
        </svg>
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
        <svg
          viewBox="0 0 24 24"
          :width="compact ? 24 : 28"
          :height="compact ? 24 : 28"
          fill="none"
          stroke="currentColor"
          :stroke-width="compact ? 2 : 1.63"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        >
          <path v-for="d in icons.plus" :key="d" :d="d" />
        </svg>
      </button>
    </div>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.stepper {
  @apply flex flex-col gap-8;
}

.stepper__label {
  @apply flex items-baseline justify-between gap-8 text-label font-body text-ink;
}

.stepper__target {
  @apply text-body-small font-body text-muted;
}

.stepper__control {
  @apply grid;

  grid-template-columns: minmax(var(--size-control-xl), 1fr) auto minmax(var(--size-control-xl), 1fr);

  @apply items-center gap-16;
}

.stepper__button {
  @apply grid place-items-center;

  height: var(--size-control-xl);
  border: 0;

  @apply rounded-pill bg-sunken text-ink cursor-pointer;
}

.stepper__button:hover {
  @apply bg-sunken-hover;
}

.stepper__button:active {
  @apply bg-sunken-pressed;
}

.stepper__button[disabled] {
  opacity: var(--opacity-disabled);

  @apply cursor-not-allowed;
}

.stepper__value {
  @apply flex flex-col items-center justify-center;

  padding: 0 var(--spacing-12);

  @apply rounded-island text-num-hero font-numeric text-ink tabular-nums;
}

.stepper__unit {
  @apply text-meta font-body text-muted;
}

.stepper--compact .stepper__control {
  grid-template-columns: var(--size-control-xl) minmax(0, 1fr) var(--size-control-xl);

  @apply gap-8;
}

.stepper--compact .stepper__button {
  height: var(--size-control-xl);
}

.stepper--compact .stepper__value {
  @apply text-num-stat font-numeric;
}
</style>
