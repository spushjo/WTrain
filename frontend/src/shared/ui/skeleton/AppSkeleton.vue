<script setup lang="ts">
import { onUnmounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import VisuallyHidden from "../visually-hidden/VisuallyHidden.vue";

withDefaults(defineProps<{ bars?: number }>(), { bars: 3 });
const { t } = useI18n();

// Loads under 300 ms show nothing rather than a flicker (05, "Screens").
const shown = ref(false);
const timer = setTimeout(() => (shown.value = true), 300);
onUnmounted(() => clearTimeout(timer));
</script>

<template>
  <div v-if="shown" class="skeleton">
    <VisuallyHidden>{{ t("common.loading") }}</VisuallyHidden>
    <div v-for="n in bars" :key="n" class="skeleton__bar" />
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.skeleton {
  @apply flex animate-skeleton flex-col gap-3;
}

.skeleton__bar {
  @apply h-2.5 w-5/6 rounded-check bg-line odd:w-2/3;
}

.skeleton__bar:last-child {
  @apply w-1/2;
}
</style>
