<script setup lang="ts">
export interface DataTableColumn {
  key: string;
  label: string;
  numeric?: boolean;
  date?: boolean;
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
        <!-- The first column names the row, so it is the row header (05, "Accessibility"). -->
        <template v-for="(column, index) in columns" :key="column.key">
          <th
            v-if="index === 0"
            class="data-table__cell"
            :class="{
              'data-table__cell--numeric': column.numeric,
              'data-table__cell--date': column.date,
            }"
            scope="row"
          >
            {{ row.cells[column.key] }}
          </th>
          <td
            v-else
            class="data-table__cell"
            :class="{
              'data-table__cell--numeric': column.numeric,
              'data-table__cell--date': column.date,
            }"
          >
            {{ row.cells[column.key] }}
          </td>
        </template>
      </tr>
    </tbody>
  </table>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.data-table {
  @apply w-full;

  border-collapse: separate;
  border-spacing: 0;
  overflow: clip;

  @apply text-body-small font-body;
}

.data-table__head {
  padding: var(--spacing-8) var(--spacing-12) var(--spacing-8) 0;
  border-bottom: var(--border-1) solid var(--wt-line);

  @apply text-left text-meta font-body text-muted;
}

.data-table__cell {
  padding: var(--spacing-10) var(--spacing-12) var(--spacing-10) 0;
  border-bottom: var(--border-1) solid var(--wt-line);
  font-weight: inherit;

  @apply text-left text-ink;
}

.data-table__row {
  vertical-align: baseline;
}

.data-table__head--numeric,
.data-table__cell--numeric {
  @apply text-right;
}

.data-table__cell--numeric {
  @apply text-num-small font-numeric tabular-nums;
}

.data-table__cell--date {
  @apply whitespace-nowrap;
}

.data-table__row--gap .data-table__cell {
  @apply bg-sunken;
}

.data-table__head:first-child,
.data-table__cell:first-child {
  @apply sticky;

  left: 0;
  padding-left: 0;
  background: inherit;
}

.data-table__row--gap .data-table__cell:first-child {
  @apply bg-sunken;
}
</style>
