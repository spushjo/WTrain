<script setup lang="ts">
import { useId } from "vue";
import { AppBadge, AppButton } from "@/shared/ui";

export interface TokenListItem {
  id: string;
  title: string;
  details: string[];
  status?: string;
  // Absent when the row can no longer be revoked.
  action?: string;
  busy?: boolean;
}

defineProps<{ label: string; items: TokenListItem[]; empty: string }>();
defineEmits<{ action: [id: string] }>();
const id = useId();
</script>

<template>
  <ul class="token-list" :aria-label="label">
    <li v-for="item in items" :key="item.id" class="token-list__item">
      <div class="token-list__text">
        <p class="token-list__title">
          <span :id="`${id}-${item.id}`" class="token-list__name">{{
            item.title
          }}</span>
          <AppBadge v-if="item.status">{{ item.status }}</AppBadge>
        </p>
        <p
          v-for="detail in item.details"
          :key="detail"
          class="token-list__detail"
        >
          {{ detail }}
        </p>
      </div>
      <AppButton
        v-if="item.action"
        class="token-list__action"
        variant="secondary"
        small
        :busy="item.busy"
        :aria-describedby="`${id}-${item.id}`"
        @click="$emit('action', item.id)"
      >
        {{ item.action }}
      </AppButton>
    </li>
    <li v-if="!items.length" class="token-list__empty">{{ empty }}</li>
  </ul>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.token-list {
  @apply flex flex-col;
}

.token-list__item {
  @apply flex items-center justify-between gap-12;

  padding: var(--spacing-12) 0;
  border-bottom: var(--border-1) solid var(--wt-line);
}

.token-list__item:last-child {
  border-bottom: 0;
}

.token-list__text {
  @apply flex flex-col gap-2;

  min-width: 0;
}

.token-list__title {
  @apply flex flex-wrap items-center gap-8;
}

.token-list__name {
  @apply text-label font-body text-ink;
}

.token-list__detail {
  @apply text-meta font-body text-muted;
}

.token-list__secret {
  @apply flex items-center gap-8 mt-4 pt-8 pr-8 pb-8 pl-16 rounded-pill bg-sunken text-num-small font-numeric;

  overflow-wrap: anywhere;
}

.token-list__action {
  @apply flex-none;
}

.token-list__empty {
  padding: var(--spacing-12) 0;

  @apply text-body-small font-body text-muted;
}
</style>
