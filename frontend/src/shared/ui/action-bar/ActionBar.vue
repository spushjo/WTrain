<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";

const bar = ref<HTMLElement>();
const page = document.documentElement;
let observer: ResizeObserver | undefined;

// Its height changes with its rows, so the page scrolls a focused control clear of what is there.
onMounted(() => {
  observer = new ResizeObserver(() => {
    const { position, height } = getComputedStyle(bar.value!);
    page.style.setProperty(
      "--wt-action-bar",
      position === "sticky" ? height : "0px",
    );
  });
  observer.observe(bar.value!, { box: "border-box" });
});
onBeforeUnmount(() => {
  observer?.disconnect();
  page.style.removeProperty("--wt-action-bar");
});
</script>

<template>
  <div ref="bar" class="action-bar">
    <div class="action-bar__primary">
      <slot />
    </div>
    <div v-if="$slots.secondary" class="action-bar__secondary">
      <slot name="secondary" />
    </div>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.action-bar {
  @apply sticky bottom-0 z-20 mt-auto flex flex-col gap-2 bg-surface px-4 py-2 shadow-line-top md:static md:mt-0 md:rounded-panel md:p-5 md:shadow-none;

  corner-shape: superellipse(1.3);
}

.action-bar__primary {
  @apply grid gap-2;
}

.action-bar__secondary {
  @apply grid auto-cols-fr grid-flow-col gap-2;
}

/* On its side, a phone has more room beside the button than above it. */
@media (height <= 30rem) and (width >= 40rem) {
  .action-bar__primary {
    @apply auto-cols-fr grid-flow-col items-center gap-5;
  }
}

/* Zoomed in, a bar that stays would leave no room to read the sets. */
@media (height <= 25rem) and (width < 40rem) {
  .action-bar {
    @apply static;
  }
}
</style>
