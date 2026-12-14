<script setup lang="ts">
withDefaults(
  defineProps<{
    type?: "text" | "password" | "search";
    invalid?: boolean;
  }>(),
  { type: "text" },
);
const model = defineModel<string>({ required: true });
</script>

<template>
  <!-- eslint-disable-next-line vuejs-accessibility/form-control-has-label -- FormField or aria-label names it at each use -->
  <input
    v-model="model"
    class="text-input"
    :class="{ 'text-input--invalid': invalid }"
    :type="type"
    :aria-invalid="invalid || undefined"
  />
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.text-input {
  @apply min-h-12 w-full min-w-0 rounded-md border border-control bg-surface px-4 font-body text-base text-ink;
}

.text-input:disabled {
  @apply cursor-not-allowed opacity-60;
}

.text-input--invalid {
  @apply border-2 border-negative;
}
</style>
