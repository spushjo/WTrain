<script setup lang="ts">
import { DialogContent, DialogOverlay, DialogRoot, DialogTitle } from "reka-ui";

defineProps<{ title: string }>();
const open = defineModel<boolean>("open", { required: true });
</script>

<template>
  <!-- No portal: the dialog stays inside its themed subtree; the fixed layer covers the page. -->
  <div class="dialog">
    <DialogRoot v-model:open="open">
      <div v-if="open" class="dialog__layer">
        <DialogOverlay class="dialog__overlay" />
        <DialogContent class="dialog__content" :aria-describedby="undefined">
          <DialogTitle class="dialog__title">{{ title }}</DialogTitle>
          <div class="dialog__body"><slot /></div>
          <div v-if="$slots.actions" class="dialog__actions">
            <slot name="actions" />
          </div>
        </DialogContent>
      </div>
    </DialogRoot>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.dialog {
  @apply contents;
}

.dialog__layer {
  @apply fixed inset-0 z-40 flex items-start justify-center overflow-y-auto px-4 py-16;
}

.dialog__overlay {
  @apply fixed inset-0 bg-overlay;
}

.dialog__content {
  @apply relative flex w-full max-w-md flex-col gap-4 rounded-lg border border-line bg-surface p-5 text-ink shadow-overlay;
}

.dialog__title {
  @apply font-display text-2xl font-semibold;
}

.dialog__body {
  @apply flex flex-col gap-2;
}

.dialog__actions {
  @apply flex flex-wrap justify-end gap-2;
}
</style>
