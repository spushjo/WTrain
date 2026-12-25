<script setup lang="ts">
export interface DataTableColumn {
  key: string;
  label: string;
  numeric?: boolean;
}

export interface DataTableRow {
  id: string;
  cells: Record<string, string | number>;
  gap?: boolean;
}

defineProps<{ columns: DataTableColumn[]; rows: DataTableRow[] }>();
</script>

<template>
  <table class="data-table">
    <thead>
      <tr>
        <th
          v-for="column in columns"
          :key="column.key"
          class="data-table__head"
          :class="{ 'data-table__head--numeric': column.numeric }"
          scope="col"
        >
          {{ column.label }}
        </th>
      </tr>
    </thead>
    <tbody>
      <tr
        v-for="row in rows"
        :key="row.id"
        class="data-table__row"
        :class="{ 'data-table__row--gap': row.gap }"
      >
        <td
          v-for="column in columns"
          :key="column.key"
          class="data-table__cell"
          :class="{ 'data-table__cell--numeric': column.numeric }"
        >
          {{ row.cells[column.key] }}
        </td>
      </tr>
    </tbody>
  </table>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.data-table {
  @apply w-full border-collapse text-sm;
}

/* A phone with enlarged text: the table scrolls, not the page, and its dates stay. */
@media (width < 19rem) {
  .data-table {
    @apply block overflow-x-auto;
  }

  .data-table__head:first-child,
  .data-table__cell:first-child {
    @apply sticky left-0 bg-surface;
  }
}

.data-table__head {
  @apply border-b border-line py-2 pr-3 text-left text-xs font-regular text-muted;
}

.data-table__cell {
  @apply border-b border-line py-2 pr-3 text-ink;
}

.data-table__row {
  @apply align-baseline;
}

.data-table__head--numeric,
.data-table__cell--numeric {
  @apply text-right tabular-nums;
}

.data-table__row--gap .data-table__cell {
  @apply bg-sunken;
}

/* Five columns on a 320 px screen leave the last one, the note, little room. */
@media (width < 22rem) {
  .data-table__head,
  .data-table__cell {
    @apply pr-2 last:w-full last:pr-0;
  }
}
</style>
