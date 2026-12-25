<script setup lang="ts">
defineProps<{
  label: string;
  value: string | number;
  unit?: string;
  delta?: string;
  hero?: boolean;
  // The value is words, not a number.
  text?: boolean;
  // In a panel of the right column.
  aside?: boolean;
}>();
</script>

<template>
  <div class="stat" :class="{ 'stat--text': text, 'stat--hero': hero, 'stat--aside': aside }">
    <span class="stat__label">{{ label }}</span>
    <span class="stat__value"
    >{{ value }}<span v-if="unit" class="stat__unit">{{ unit }}</span></span
    >
    <span v-if="delta" class="stat__delta">{{ delta }}</span>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.stat {
  @apply flex flex-col;
}

.stat__label {
  @apply text-sm text-muted;
}

.stat__value {
  @apply text-2xl font-medium text-ink tabular-nums;
}

/* Words where the number is missing, on the number's line. */
.stat--text .stat__value {
  @apply text-base leading-10;
}

.stat__unit {
  @apply ml-2 text-base font-regular text-muted;
}

.stat__delta {
  @apply text-base text-ink;
}

/* In the right column of a wide screen, like the panel around it. */
.stat--aside .stat__delta {
  @apply lg:text-sm;
}

.stat--hero .stat__value {
  @apply mt-1 mb-1 text-hero;
}
</style>
