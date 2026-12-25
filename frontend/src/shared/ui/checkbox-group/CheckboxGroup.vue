<script setup lang="ts">
import { useId } from "vue";
import AppIcon from "../icon/AppIcon.vue";

export interface CheckboxOption {
  value: string;
  label: string;
}

defineProps<{
  // Left out for a single checkbox, whose own label says enough.
  legend?: string;
  options: CheckboxOption[];
  error?: string;
  disabled?: boolean;
}>();
const model = defineModel<string[]>({ required: true });
const errorId = useId();
</script>

<template>
  <component
    :is="legend ? 'fieldset' : 'div'"
    class="checkbox-group"
    :aria-describedby="error ? errorId : undefined"
    :disabled="disabled || undefined"
  >
    <legend v-if="legend" class="checkbox-group__legend">{{ legend }}</legend>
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
        /><AppIcon class="checkbox-group__tick" name="tick" :size="16" />{{
          option.label
        }}
      </label>
    </div>
    <p v-if="error" :id="errorId" class="checkbox-group__error">
      <AppIcon class="checkbox-group__icon" name="circle-cross" :size="16" />{{
        error
      }}
    </p>
  </component>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.checkbox-group {
  @apply m-0 min-w-0 border-0 p-0;
}

.checkbox-group__legend {
  @apply mb-1 p-0 text-sm text-muted;
}

.checkbox-group__options {
  @apply flex flex-col;
}

.checkbox-group__option {
  @apply relative min-h-8 cursor-pointer self-start py-1 pl-6.5 text-md text-ink;
}

.checkbox-group__input {
  @apply absolute top-1.75 left-0 m-0 size-4.5 cursor-pointer appearance-none rounded-check border border-field-line bg-check transition-colors duration-100 ease-linear checked:border-accent checked:bg-accent;
}

.checkbox-group__option:hover .checkbox-group__input {
  @apply border-accent-subtle bg-field-hover shadow-field checked:border-accent-strong checked:bg-accent-strong;
}

.checkbox-group__tick {
  @apply pointer-events-none absolute top-2 left-px hidden text-accent-ink;
}

.checkbox-group__input:checked + .checkbox-group__tick {
  @apply block;
}

.checkbox-group__error {
  @apply mt-1 flex animate-fade gap-1 text-xs text-ink;
}

.checkbox-group__icon {
  @apply mt-px text-negative;
}

.checkbox-group:disabled .checkbox-group__option {
  @apply pointer-events-none text-muted;
}

.checkbox-group__input:disabled:not(:checked) {
  @apply border-line bg-field;
}
</style>
