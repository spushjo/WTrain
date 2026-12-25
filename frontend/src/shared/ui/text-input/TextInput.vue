<script setup lang="ts">
withDefaults(
  defineProps<{
    type?: "text" | "password" | "search" | "date" | "datetime-local";
    invalid?: boolean;
    // A textarea for free text such as a workout's notes (R5-14).
    multiline?: boolean;
  }>(),
  { type: "text" },
);
const model = defineModel<string>({ required: true });
</script>

<template>
  <!-- eslint-disable vuejs-accessibility/form-control-has-label -- FormField or aria-label names it at each use -->
  <textarea
    v-if="multiline"
    v-model="model"
    class="text-input text-input--multiline"
    :class="{ 'text-input--invalid': invalid }"
    rows="4"
    :aria-invalid="invalid || undefined"
  />
  <input
    v-else
    v-model="model"
    class="text-input"
    :class="{ 'text-input--invalid': invalid }"
    :type="type"
    :aria-invalid="invalid || undefined"
  />
  <!-- eslint-enable vuejs-accessibility/form-control-has-label -->
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.text-input {
  @apply min-h-12 w-full min-w-0 rounded-field border border-field-line bg-field pr-2.75 pl-4.25 font-body text-base text-ink;
}

.text-input:disabled {
  @apply cursor-not-allowed opacity-60;
}

.text-input--multiline {
  @apply resize-y py-3;
}

.text-input--invalid {
  @apply border-2 border-negative;
}
</style>
