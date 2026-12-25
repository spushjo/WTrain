<script setup lang="ts">
import { useId } from "vue";
import AppIcon from "../icon/AppIcon.vue";

const props = withDefaults(
  defineProps<{
    label: string;
    // The whole name where the label beside a compact control is short ("Set 1").
    spokenLabel?: string;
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
    spokenLabel: undefined,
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
const targetId = useId();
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
    <div class="stepper__label">
      <span :id="labelId">{{ label }}</span>
      <span v-if="target" :id="targetId" class="stepper__target">{{
        target
      }}</span>
    </div>
    <div class="stepper__control">
      <button
        class="stepper__button"
        type="button"
        :aria-label="decrementLabel"
        @click="change(-step)"
      >
        <AppIcon name="minus" />
      </button>
      <output
        class="stepper__value"
        role="spinbutton"
        tabindex="0"
        :aria-label="spokenLabel"
        :aria-labelledby="spokenLabel ? undefined : labelId"
        :aria-describedby="target ? targetId : undefined"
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
        <AppIcon name="plus" />
      </button>
    </div>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.stepper {
  @apply flex flex-col gap-3 pb-2;
}

.stepper__label {
  @apply flex items-baseline justify-between gap-3 text-xl font-medium text-ink;
}

.stepper__target {
  @apply text-xs font-regular text-muted;
}

.stepper__control {
  @apply flex items-center justify-between gap-2;
}

.stepper__button {
  @apply flex size-12 shrink-0 cursor-pointer items-center justify-center rounded-pill border-0 bg-fill p-0 font-body text-base leading-none font-medium text-ink hover:bg-fill-hover active:bg-fill-pressed;
}

.stepper__value {
  @apply flex min-w-40 items-baseline justify-center rounded-item text-hero font-medium text-ink tabular-nums;
}

.stepper__unit {
  @apply ml-2 text-base font-regular text-muted;
}

/* One row: the label beside the control, which moves below it when there is no room. */
.stepper--compact {
  @apply flex-row flex-wrap items-center justify-between pb-0;
}

.stepper--compact .stepper__label {
  @apply flex-1 basis-24 text-base font-regular;
}

.stepper--compact .stepper__value {
  @apply min-w-24 text-2xl;
}

.stepper--compact .stepper__unit {
  @apply ml-1;
}

/* A phone with enlarged text (05, "Accessibility"): the value gives way to its buttons. */
@media (width < 19rem) {
  .stepper .stepper__value {
    @apply min-w-0 flex-wrap;
  }
}

/* With text larger still, it stands above them. */
@media (width < 15rem) {
  .stepper__control {
    @apply flex-1 flex-wrap;
  }

  .stepper .stepper__value {
    @apply -order-1 basis-full;
  }
}
</style>
