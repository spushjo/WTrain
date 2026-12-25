<script setup lang="ts" generic="T extends RowListItem">
import { useId } from "vue";
import { RouterLink, type RouteLocationRaw } from "vue-router";
import AppBadge from "../badge/AppBadge.vue";

export interface RowListItem {
  id: string;
  name: string;
  to?: RouteLocationRaw;
  badge?: string;
  details?: string[];
  // Before the first detail, for a name too long to have a badge beside it.
  detailBadge?: string;
}

defineProps<{
  items: T[];
  label?: string;
  // The action under a long text.
  stacked?: boolean;
}>();
defineSlots<{ action?: (props: { item: T; describedBy: string }) => unknown }>();
const id = useId();
</script>

<template>
  <ul
    class="row-list"
    :class="{ 'row-list--stacked': stacked }"
    :aria-label="label"
  >
    <li v-for="item in items" :key="item.id" class="row-list__item">
      <div class="row-list__text">
        <p class="row-list__title">
          <component
            :is="item.to ? RouterLink : 'span'"
            :id="`${id}-${item.id}`"
            class="row-list__name"
            :to="item.to"
          >{{ item.name }}</component
          >
          <AppBadge v-if="item.badge">{{ item.badge }}</AppBadge>
        </p>
        <p
          v-for="(detail, i) in item.details"
          :key="detail"
          class="row-list__detail"
        >
          <template v-if="i === 0 && item.detailBadge"
          ><AppBadge>{{ item.detailBadge }}</AppBadge>{{ " " }}</template
          >{{ detail }}
        </p>
      </div>
      <slot name="action" :item="item" :described-by="`${id}-${item.id}`" />
    </li>
  </ul>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.row-list {
  @apply m-0 flex list-none flex-col gap-5 p-0;
}

.row-list__item {
  @apply flex flex-wrap items-center gap-x-4 gap-y-3;
}

/* A long text above its button. */
.row-list--stacked .row-list__item {
  @apply flex-col items-start;
}

.row-list--stacked .row-list__text {
  @apply basis-auto;
}

.row-list__text {
  @apply min-w-0 flex-1 basis-48;
}

.row-list__title {
  @apply flex flex-wrap items-center gap-x-2;
}

.row-list__name {
  @apply line-clamp-2 min-w-0 text-base wrap-anywhere text-ink no-underline;
}

.row-list__detail {
  @apply text-xs text-muted;
}

.row-list--stacked .row-list__name {
  @apply line-clamp-none;
}
</style>
