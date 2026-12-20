<script setup lang="ts">
withDefaults(
  defineProps<{
    type?: "text" | "password" | "search" | "date" | "datetime-local";
    invalid?: boolean;
    // A textarea for free text such as a workout's notes (R5-14).
    multiline?: boolean;
    // Room at the end for a control drawn over the field, such as Show on a password.
    trailing?: boolean;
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
    :class="{
      'text-input--invalid': invalid,
      'text-input--trailing': trailing,
    }"
    rows="4"
    :aria-invalid="invalid || undefined"
  />
  <input
    v-else
    v-model="model"
    class="text-input"
    :class="{
      'text-input--invalid': invalid,
      'text-input--trailing': trailing,
    }"
    :type="type"
    :aria-invalid="invalid || undefined"
  />
  <!-- eslint-enable vuejs-accessibility/form-control-has-label -->
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.text-input {
  @apply w-full;

  min-width: 0;
  height: var(--size-control-xl);
  padding: 0 var(--spacing-20);
  border: var(--border-1) solid var(--wt-control);

  @apply rounded-pill bg-field text-ink text-body font-body;

  transition-property: background-color, border-color, box-shadow;
  transition-duration: var(--duration-fast);
  transition-timing-function: var(--easing-linear);
}

.text-input::placeholder {
  @apply text-muted;
}

.text-input:focus-visible {
  @apply outline-none;
}

.text-input:focus {
  @apply border-accent bg-field-focus inset-ring-1 inset-ring-accent ring-3 ring-focus-halo;
}

.text-input:disabled {
  opacity: var(--opacity-disabled);

  @apply cursor-not-allowed;
}

.text-input--invalid {
  @apply border-negative inset-ring-1 inset-ring-negative;
}

@media (prefers-reduced-motion: reduce) {
  .text-input {
    transition: none;
  }
}

.text-input--trailing {
  padding-right: calc(var(--spacing-20) + var(--size-control-s) * 2);
}

.text-input--multiline {
  height: auto;
  min-height: var(--size-textarea-min);

  @apply py-12 px-20 rounded-island;

  resize: vertical;
}
</style>
