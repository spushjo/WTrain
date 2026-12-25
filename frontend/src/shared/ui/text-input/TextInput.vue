<script setup lang="ts">
import { computed, useTemplateRef } from "vue";

const props = withDefaults(
  defineProps<{
    type?: "text" | "password" | "search" | "date" | "datetime-local";
    invalid?: boolean;
    // A textarea for free text such as a workout's notes (R5-14).
    multiline?: boolean;
    // The label of a button inside the field, such as "Show" or "Copy".
    action?: string;
  }>(),
  { type: "text", action: undefined },
);
// The id, the description and the native attributes belong to the control, not to the frame.
defineOptions({ inheritAttrs: false });
defineEmits<{ action: [] }>();
const model = defineModel<string>({ required: true });
const empty = computed(() => props.type.startsWith("date") && !model.value);

const control = useTemplateRef<HTMLInputElement | HTMLTextAreaElement>(
  "control",
);
defineExpose({
  focus: () => control.value?.focus(),
  select: () => control.value?.select(),
});
</script>

<template>
  <div
    class="text-input"
    :class="{
      'text-input--multiline': multiline,
      'text-input--invalid': invalid,
      'text-input--empty': empty,
    }"
  >
    <!-- eslint-disable vuejs-accessibility/form-control-has-label -- FormField or aria-label names it at each use -->
    <textarea
      v-if="multiline"
      v-bind="$attrs"
      ref="control"
      v-model="model"
      class="text-input__input"
      :aria-invalid="invalid || undefined"
    />
    <input
      v-else
      v-bind="$attrs"
      ref="control"
      v-model="model"
      class="text-input__input"
      :type="type"
      :aria-invalid="invalid || undefined"
    />
    <!-- eslint-enable vuejs-accessibility/form-control-has-label -->
    <button
      v-if="action"
      class="text-input__action"
      type="button"
      @click="$emit('action')"
    >
      {{ action }}
    </button>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.text-input {
  @apply flex w-full items-center rounded-field border border-field-line bg-field pr-2.75 pl-4.25 text-base transition-colors duration-100 ease-linear focus-within:bg-field-hover focus-within:shadow-field hover:border-accent-subtle hover:bg-field-hover hover:shadow-field;
}

/* After the hover rules, so the pointer resting on a field does not hide these borders. */
.text-input:focus-within {
  @apply border-accent;
}

.text-input--invalid {
  @apply border-negative bg-field-hover hover:border-negative;
}

.text-input:has(.text-input__input:disabled) {
  @apply pointer-events-none bg-field-disabled;
}

.text-input__input {
  @apply m-0 h-10.5 w-full min-w-0 flex-1 resize-none border-0 bg-transparent p-0 font-body text-base leading-none text-ink outline-transparent placeholder:text-muted;
}

/* The browser writes "mm/dd/yyyy" into an empty date, so it must look like a placeholder. */
.text-input--empty .text-input__input {
  @apply text-muted;
}

.text-input__input:disabled {
  @apply text-muted;
}

.text-input__input::-webkit-calendar-picker-indicator {
  @apply opacity-60;
}

.text-input--multiline .text-input__input {
  @apply h-17 py-2 leading-6.5;
}

/* 22 px to look at, 44 px to hit. */
.text-input__action {
  @apply relative ml-2 cursor-pointer border-0 bg-transparent p-0 pr-1 font-body text-sm font-medium text-ink after:absolute after:-inset-x-2 after:-inset-y-2.75;
}
</style>
