<script setup lang="ts">
import { ref } from "vue";

withDefaults(defineProps<{ variant?: "error" | "success" }>(), {
  variant: "error",
});
const root = ref<HTMLElement>();
// A form that fails moves focus here, so the message is read first (05, "Accessibility").
defineExpose({ focus: () => root.value?.focus() });
</script>

<template>
  <div
    ref="root"
    class="form-message"
    :class="{
      'form-message--error': variant === 'error',
      'form-message--success': variant === 'success',
    }"
    :role="variant === 'error' ? 'alert' : 'status'"
    tabindex="-1"
  >
    <slot />
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.form-message {
  @apply rounded-alert border bg-popover px-4 py-3 text-base font-bold text-ink;
}

.form-message--error {
  @apply border-negative;
}

.form-message--success {
  @apply border-positive;
}
</style>
