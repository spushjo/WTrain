<script setup lang="ts">
import { useId } from "vue";
import AppIcon from "../icon/AppIcon.vue";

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
      <AppIcon class="checkbox-group__icon" name="circle-cross" :size="16" />{{
        error
      }}
    </p>
  </fieldset>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.checkbox-group {
  @apply m-0 flex min-w-0 flex-col gap-2 border-0 p-0;
}

.checkbox-group__legend {
  @apply mb-2 p-0 text-sm font-bold text-ink;
}

.checkbox-group__options {
  @apply flex flex-col gap-1;
}

.checkbox-group__option {
  @apply flex min-h-12 cursor-pointer items-center gap-3 rounded-item px-2 text-base text-ink hover:bg-sunken;
}

.checkbox-group__input {
  @apply size-5 shrink-0 cursor-pointer accent-accent;
}

.checkbox-group__error {
  @apply flex gap-1 text-sm font-bold text-ink;
}

.checkbox-group__icon {
  @apply mt-0.75 text-negative;
}

.checkbox-group:disabled .checkbox-group__option {
  @apply cursor-not-allowed opacity-60;
}
</style>
