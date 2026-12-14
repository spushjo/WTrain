import type { Meta, StoryObj } from "@storybook/vue3-vite";
import DataTable from "./DataTable.vue";

const meta = {
  title: "shared/ui/DataTable",
  component: DataTable,
  args: {
    columns: [
      { key: "date", label: "Date", date: true },
      { key: "sets", label: "Sets", numeric: true },
      { key: "total", label: "Total reps", numeric: true },
      { key: "change", label: "Change", numeric: true },
      { key: "note", label: "Note" },
    ],
    rows: [
      {
        id: "1",
        cells: {
          date: "Nov 9",
          sets: 5,
          total: 38,
          change: "+1",
          note: "New best",
        },
      },
      {
        id: "2",
        cells: { date: "Nov 13", sets: 5, total: 38, change: "+0", note: "" },
      },
      {
        id: "3",
        gap: true,
        cells: {
          date: "Nov 30",
          sets: 5,
          total: 37,
          change: "−1",
          note: "After 17-day break",
        },
      },
      {
        id: "4",
        cells: {
          date: "Dec 4",
          sets: 5,
          total: 39,
          change: "+2",
          note: "New best",
        },
      },
    ],
  },
} satisfies Meta<typeof DataTable>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithGapRow: Story = {};
export const Empty: Story = { args: { rows: [] } };
