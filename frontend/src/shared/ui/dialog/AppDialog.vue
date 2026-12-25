<script setup lang="ts">
import {
  DialogClose,
  DialogContent,
  DialogOverlay,
  DialogRoot,
  DialogTitle,
} from "reka-ui";
import AppIcon from "../icon/AppIcon.vue";

// closeLabel names the round button, in the words of the dialog's Cancel.
defineProps<{ title: string; closeLabel: string }>();
const open = defineModel<boolean>("open", { required: true });
</script>

<template>
  <!-- No portal: the dialog stays inside its themed subtree; the fixed overlay covers the page. -->
  <div class="dialog">
    <DialogRoot v-model:open="open">
      <DialogOverlay class="dialog__overlay">
        <DialogContent class="dialog__content" :aria-describedby="undefined">
          <div class="dialog__header">
            <DialogTitle class="dialog__title">{{ title }}</DialogTitle>
            <DialogClose class="dialog__close" :aria-label="closeLabel">
              <AppIcon name="cross" :size="22" />
            </DialogClose>
          </div>
          <div class="dialog__body"><slot /></div>
          <div v-if="$slots.actions" class="dialog__actions">
            <slot name="actions" />
          </div>
        </DialogContent>
      </DialogOverlay>
    </DialogRoot>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.dialog {
  @apply contents;
}

/* A sheet from the bottom edge on a phone, a window in the middle from sm. */
.dialog__overlay {
  @apply fixed inset-0 z-30 grid animate-fade grid-cols-1 grid-rows-1 items-end bg-overlay pt-15 backdrop-blur-overlay sm:items-center sm:justify-items-center sm:p-4;
}

.dialog__content {
  @apply flex max-h-full w-full animate-sheet flex-col rounded-t-panel bg-surface sm:max-w-130 sm:animate-dialog sm:rounded-panel;

  corner-shape: superellipse(1.3);
}

.dialog__header {
  @apply flex h-18 shrink-0 items-center justify-between gap-4 px-4 sm:px-5;
}

.dialog__title {
  @apply text-lg font-medium text-ink;
}

/* 32 px to look at, 48 px to hit. */
.dialog__close {
  @apply relative flex size-8 shrink-0 cursor-pointer items-center justify-center rounded-pill border-0 bg-round p-0 text-round-ink after:absolute after:-inset-2;
}

.dialog__body {
  @apply overflow-y-auto px-4 pb-4 sm:px-5 sm:pb-5;
}

.dialog__actions {
  @apply flex flex-wrap gap-2 px-4 pb-4 sm:px-5 sm:pb-5;
}
</style>
