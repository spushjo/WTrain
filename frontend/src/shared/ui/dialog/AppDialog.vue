<script setup lang="ts">
import {
  DialogClose,
  DialogContent,
  DialogOverlay,
  DialogRoot,
  DialogTitle,
} from "reka-ui";
import { icons } from "@/shared/lib";

// closeLabel names the icon-only close button; callers pass their own "Cancel".
defineProps<{ title: string; closeLabel: string }>();
const open = defineModel<boolean>("open", { required: true });
</script>

<template>
  <!-- No portal: the dialog stays inside its themed subtree; the fixed layer covers the page. -->
  <div class="dialog">
    <DialogRoot v-model:open="open">
      <div v-if="open" class="dialog__layer">
        <DialogOverlay class="dialog__overlay" />
        <DialogContent class="dialog__content" :aria-describedby="undefined">
          <div class="dialog__header">
            <DialogTitle class="dialog__title">{{ title }}</DialogTitle>
            <DialogClose class="dialog__close" :aria-label="closeLabel">
              <svg
                viewBox="0 0 24 24"
                width="16"
                height="16"
                fill="none"
                stroke="currentColor"
                stroke-width="2.1"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
              >
                <path v-for="d in icons.close" :key="d" :d="d" />
              </svg>
            </DialogClose>
          </div>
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
  display: contents;
}

.dialog__layer {
  @apply fixed;

  inset: 0;
  z-index: var(--z-overlay);

  @apply flex items-center justify-center;

  padding: var(--layout-overlay-top) var(--spacing-16) var(--spacing-16);

  @apply overflow-y-auto;
}

.dialog__overlay {
  @apply fixed;

  inset: 0;

  @apply bg-overlay;

  backdrop-filter: var(--blur-overlay);
  animation: wt-fade-in var(--duration-overlay) var(--easing-standard);
}

.dialog__content {
  @apply relative flex flex-col;

  width: min(100%, var(--layout-modal));
  padding: 0 var(--spacing-20) var(--spacing-20);

  @apply rounded-island bg-surface text-ink;

  animation: wt-modal-in var(--duration-base) var(--easing-standard);
  corner-shape: superellipse(1.3);
}

.dialog__header {
  @apply flex items-center justify-between gap-12;

  min-height: var(--size-dialog-header);
}

.dialog__title {
  @apply text-dialog-title font-body;
}

.dialog__close {
  @apply relative grid place-items-center;

  width: var(--size-close);
  height: var(--size-close);
  border: 0;

  @apply rounded-full bg-sunken text-ink cursor-pointer;
}

.dialog__close::after {
  content: "";

  @apply absolute;

  inset: calc((var(--size-target-workout) - var(--size-close)) / -2);
}

.dialog__close:hover {
  @apply bg-sunken-hover;
}

.dialog__body {
  @apply flex flex-col gap-8 pb-4 text-body font-body;
}

.dialog__actions {
  @apply flex flex-wrap justify-end gap-8 mt-16;
}

@container shell (width < 640px) {
  .dialog__layer {
    @apply items-end;

    padding: 0;
  }

  .dialog__content {
    @apply w-full;

    border-radius: var(--radius-island) var(--radius-island) 0 0;
    animation: wt-modal-slide var(--duration-base) var(--easing-standard);
  }
}

@media (prefers-reduced-motion: reduce) {
  .dialog__overlay,
  .dialog__content {
    animation: none;
  }
}
</style>
