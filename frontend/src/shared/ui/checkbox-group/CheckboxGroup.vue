<script setup lang="ts">
import { useId } from "vue";
import { icons } from "@/shared/lib";

export interface CheckboxOption {
  value: string;
  label: string;
}

defineProps<{
  legend: string;
  options: CheckboxOption[];
  error?: string;
  disabled?: boolean;
}>();
const model = defineModel<string[]>({ required: true });
const errorId = useId();
</script>

<template>
  <fieldset
    class="checkbox-group"
    :class="{ 'checkbox-group--invalid': !!error }"
    :aria-describedby="error ? errorId : undefined"
    :disabled="disabled"
  >
    <legend class="checkbox-group__legend">{{ legend }}</legend>
    <div class="checkbox-group__options">
      <label
        v-for="option in options"
        :key="option.value"
        class="checkbox-group__option"
      >
        <input
          v-model="model"
          class="checkbox-group__input"
          type="checkbox"
          :value="option.value"
        />
        {{ option.label }}
      </label>
    </div>
    <p v-if="error" :id="errorId" class="checkbox-group__error">
      <svg
        class="checkbox-group__icon"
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
        <path v-for="d in icons.alert" :key="d" :d="d" />
      </svg>
      {{ error }}
    </p>
  </fieldset>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.checkbox-group__icon {
  @apply block flex-none;
}

.checkbox-group {
  @apply flex flex-col;

  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
}

.checkbox-group__legend {
  @apply mb-8;

  padding: 0;

  @apply text-label font-body text-ink;
}

.checkbox-group__options {
  @apply flex flex-col gap-4;
}

.checkbox-group__option {
  @apply flex items-center gap-12;

  min-height: var(--size-target-min);
  padding: 0 var(--spacing-12);

  @apply rounded-pill text-body-small font-body text-ink cursor-pointer;
}

.checkbox-group__option:hover {
  @apply bg-sunken;
}

.checkbox-group__input {
  @apply relative flex-none;

  width: var(--size-checkbox);
  height: var(--size-checkbox);
  margin: 0;
  border: var(--border-1) solid var(--wt-control);

  @apply rounded-sm bg-field appearance-none cursor-pointer;

  transition: background-color var(--duration-fast) var(--easing-linear);
}

.checkbox-group__input:checked {
  @apply border-accent bg-accent;
}

.checkbox-group__input:checked::after {
  content: "";

  @apply absolute;

  left: 30%;
  top: 10%;
  width: 30%;
  height: 55%;
  border: solid var(--wt-accent-ink);
  border-width: 0 var(--border-2) var(--border-2) 0;
  transform: rotate(45deg);
}

@media (prefers-reduced-motion: reduce) {
  .checkbox-group__input {
    transition: none;
  }
}

.checkbox-group__error {
  @apply flex items-center gap-6 mt-8 text-meta-strong font-body text-negative;
}

.checkbox-group--invalid .checkbox-group__input {
  @apply border-negative;
}

.checkbox-group:disabled .checkbox-group__option {
  opacity: var(--opacity-disabled);

  @apply cursor-not-allowed;
}
</style>
