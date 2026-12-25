<script setup lang="ts">
import { ref } from "vue";
import AppIcon from "../icon/AppIcon.vue";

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
    <AppIcon
      class="form-message__icon"
      :name="variant === 'error' ? 'circle-cross' : 'circle-tick'"
    />
    <p class="form-message__text"><slot /></p>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.form-message {
  @apply flex animate-fade items-start gap-2.5 rounded-alert bg-popover p-2.5 text-sm text-ink shadow-floating;
}

.form-message__text {
  @apply self-center;
}

.form-message--error .form-message__icon {
  @apply text-negative;
}

.form-message--success .form-message__icon {
  @apply text-positive;
}
</style>
