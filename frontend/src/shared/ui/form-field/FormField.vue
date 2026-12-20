<script setup lang="ts">
import { computed, useId } from "vue";
import { icons } from "@/shared/lib";

const props = defineProps<{
  label: string;
  hint?: string;
  error?: string;
}>();
const id = useId();
const hintId = `${id}-hint`;
const errorId = `${id}-error`;
const describedBy = computed(
  () =>
    [props.hint && hintId, props.error && errorId].filter(Boolean).join(" ") ||
    undefined,
);
</script>

<template>
  <div class="form-field" :class="{ 'form-field--invalid': !!error }">
    <label class="form-field__label" :for="id">{{ label }}</label>
    <slot :id="id" :described-by="describedBy" :invalid="!!error" />
    <p v-if="hint" :id="hintId" class="form-field__hint">{{ hint }}</p>
    <p v-if="error" :id="errorId" class="form-field__error">
      <svg
        class="form-field__icon"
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
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.form-field__icon {
  @apply block flex-none;
}

.form-field {
  @apply flex flex-col gap-8;

  max-width: var(--layout-field-max);
}

.form-field__label {
  @apply text-label font-body text-ink;
}

.form-field__hint {
  @apply text-meta font-body text-muted;
}

.form-field__error {
  @apply flex items-center gap-6 text-meta-strong font-body text-negative;
}

.form-field--invalid .form-field__label {
  @apply text-ink;
}
</style>
