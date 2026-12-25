<script setup lang="ts">
import { onUnmounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import VisuallyHidden from "../visually-hidden/VisuallyHidden.vue";

withDefaults(defineProps<{ variant?: "line" | "block" }>(), {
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
    }"
  >
    <VisuallyHidden>{{ t("common.loading") }}</VisuallyHidden>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.skeleton {
  @apply w-full rounded-check bg-line;
}

.skeleton--line {
  @apply h-4;
}

.skeleton--block {
  @apply h-24;
}
</style>
