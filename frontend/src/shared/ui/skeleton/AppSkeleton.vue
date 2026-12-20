<script setup lang="ts">
import { onUnmounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import VisuallyHidden from "../visually-hidden/VisuallyHidden.vue";

withDefaults(defineProps<{ variant?: "line" | "block" | "circle" }>(), {
  variant: "block",
});
const { t } = useI18n();

// Loads under 300 ms show nothing rather than a flicker (05, "Screens").
const shown = ref(false);
const timer = setTimeout(() => (shown.value = true), 300);
onUnmounted(() => clearTimeout(timer));
</script>

<template>
  <div
    v-if="shown"
    class="skeleton"
    :class="{
      'skeleton--line': variant === 'line',
      'skeleton--block': variant === 'block',
      'skeleton--circle': variant === 'circle',
    }"
  >
    <VisuallyHidden>{{ t("common.loading") }}</VisuallyHidden>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.skeleton {
  @apply w-full rounded-pill bg-line;

  animation: wt-pulse var(--duration-pulse) var(--easing-linear) infinite alternate;
}

.skeleton--line {
  height: var(--spacing-10);
}

.skeleton--block {
  height: var(--size-skeleton-block);

  @apply rounded-md;
}

.skeleton--circle {
  width: var(--size-avatar);
  height: var(--size-avatar);

  @apply rounded-full;
}

@media (prefers-reduced-motion: reduce) {
  .skeleton {
    animation: none;
  }
}
</style>
