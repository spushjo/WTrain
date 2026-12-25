<script setup lang="ts">
import { computed, useId } from "vue";
import AppIcon from "../icon/AppIcon.vue";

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
  <div class="form-field">
    <label class="form-field__label" :for="id">{{ label }}</label>
    <slot :id="id" :described-by="describedBy" :invalid="!!error" />
    <p v-if="hint" :id="hintId" class="form-field__hint">{{ hint }}</p>
    <p v-if="error" :id="errorId" class="form-field__error">
      <AppIcon class="form-field__icon" name="circle-cross" :size="16" />{{
        error
      }}
    </p>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.form-field {
  @apply flex min-w-0 flex-col;
}

.form-field__label {
  @apply mb-2 text-sm text-muted;
}

.form-field__hint {
  @apply mt-1 text-xs text-muted;
}

/* An open list lies over the hint and would cut it in half. */
.form-field:has([aria-expanded="true"]) .form-field__hint {
  @apply invisible;
}

.form-field__error {
  @apply mt-1 flex animate-fade gap-1 text-xs text-ink;
}

.form-field__icon {
  @apply mt-px text-negative;
}
</style>
