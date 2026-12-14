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
  @apply m-0 flex list-none flex-col p-0;
}

.token-list__item {
  @apply flex items-center justify-between gap-4 border-b border-line py-3 last:border-b-0;
}

.token-list__text {
  @apply flex min-w-0 flex-col gap-1;
}

.token-list__title {
  @apply flex flex-wrap items-center gap-2 font-bold text-ink;
}

.token-list__name {
  @apply min-w-0 break-words;
}

.token-list__detail {
  @apply text-sm break-words text-muted;
}

.token-list__action {
  @apply shrink-0;
}

.token-list__empty {
  @apply py-3 text-muted;
}
</style>
