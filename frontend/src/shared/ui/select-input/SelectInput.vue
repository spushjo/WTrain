<script setup lang="ts">
import { icons } from "@/shared/lib";

export interface SelectOption {
  value: string;
  label: string;
}

defineProps<{ id?: string; options: SelectOption[]; describedBy?: string }>();
const model = defineModel<string>({ required: true });
</script>

<template>
  <div class="select-input">
    <!-- eslint-disable-next-line vuejs-accessibility/form-control-has-label -- FormField or aria-label names it at each use -->
    <select
      :id="id"
      v-model="model"
      class="select-input__input"
      :aria-describedby="describedBy"
    >
      <option
        v-for="option in options"
        :key="option.value"
        :value="option.value"
      >
        {{ option.label }}
      </option>
    </select>
    <svg
      class="select-input__chevron"
      viewBox="0 0 24 24"
      width="20"
      height="20"
      fill="none"
      stroke="currentColor"
      stroke-width="2.3"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      <path v-for="d in icons['chevron-down']" :key="d" :d="d" />
    </svg>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.select-input {
  @apply relative;

  max-width: var(--layout-field-max);
}

.select-input__input {
  @apply w-full;

  height: var(--size-control-xl);
  padding: 0 var(--size-control-xl) 0 var(--space-20);
  border: var(--border-1) solid var(--wt-control);

  @apply rounded-pill bg-field text-ink text-body font-body appearance-none;

  transition-property: background-color, border-color, box-shadow;
  transition-duration: var(--duration-fast);
  transition-timing-function: var(--easing-linear);
}

.select-input__input:focus-visible {
  @apply outline-none;
}

.select-input__input:focus {
  @apply border-accent bg-field-focus inset-ring-1 inset-ring-accent ring-3 ring-focus-halo;
}

.select-input__chevron {
  @apply absolute right-16;

  top: 50%;
  transform: translateY(-50%);

  @apply text-muted pointer-events-none;
}

.select-input__content {
  @apply mt-8 p-8 rounded-island bg-popover shadow-floating;

  max-height: var(--size-popover-max);

  @apply overflow-auto;

  animation: wt-popover-in var(--duration-popover) var(--easing-emphasized-out);
  transform-origin: top center;
  corner-shape: superellipse(1.3);
}

.select-input__option {
  @apply flex items-center justify-between gap-8;

  min-height: var(--size-target-min);
  padding: 0 var(--space-12);

  @apply rounded-pill text-body-small font-body text-ink cursor-pointer;
}

.select-input__option:hover,
.select-input__option[data-highlighted] {
  @apply bg-sunken;
}

.select-input__option[data-state="checked"] {
  @apply text-label font-body;
}

.select-input__option[data-state="checked"] .select-input__icon {
  @apply text-accent;
}

.select-input__empty {
  @apply p-12 text-body-small font-body text-muted;
}

@media (prefers-reduced-motion: reduce) {
  .select-input__input {
    transition: none;
  }

  .select-input__content {
    animation: none;
  }
}
</style>
