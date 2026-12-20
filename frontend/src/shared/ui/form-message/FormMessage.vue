<script setup lang="ts">
import { ref } from "vue";
import { icons } from "@/shared/lib";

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
    <!-- An icon as well as a wash, so the state is not told by colour alone (05, "Accessibility"). -->
    <svg
      class="form-message__icon"
      viewBox="0 0 24 24"
      width="20"
      height="20"
      fill="none"
      stroke="currentColor"
      stroke-width="2.3"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      <path
        v-for="d in variant === 'error' ? icons.alert : icons.check"
        :key="d"
        :d="d"
      />
    </svg>
    <span class="form-message__text"><slot /></span>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.form-message {
  @apply flex items-start gap-10 py-12 px-16 rounded-md text-ink text-label font-body;
}

.form-message__icon {
  @apply block flex-none;
}

.form-message__text {
  min-width: 0;
}

.form-message--error {
  @apply bg-negative-wash;
}

.form-message--error .form-message__icon {
  @apply text-negative;
}

.form-message--success {
  @apply bg-positive-wash;
}

.form-message--success .form-message__icon {
  @apply text-positive;
}
</style>
