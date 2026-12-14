<script setup lang="ts">
import { computed, useId } from "vue";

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
    <p v-if="error" :id="errorId" class="form-field__error">{{ error }}</p>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.form-field {
  @apply flex flex-col gap-2;
}

.form-field__label {
  @apply text-sm font-bold text-ink;
}

.form-field__hint {
  @apply text-sm text-muted;
}

.form-field__error {
  @apply text-sm font-bold text-negative;
}

.form-field--invalid .form-field__label {
  @apply text-negative;
}
</style>
