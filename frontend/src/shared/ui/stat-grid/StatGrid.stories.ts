import type { Meta, StoryObj } from "@storybook/vue3-vite";
import StatValue from "../stat/StatValue.vue";
import StatGrid from "./StatGrid.vue";

const meta = {
  title: "shared/ui/StatGrid",
  component: StatGrid,
  render: () => ({
    components: { StatGrid, StatValue },
    template: `<StatGrid>
      <StatValue label="Best session" :value="39" unit="reps" delta="Dec 4" />
      <StatValue label="Last session" :value="39" unit="reps" delta="+2 vs previous" trend="positive" />
      <StatValue label="Days since" :value="9" delta="Dec 4" />
      <StatValue label="Typical change" value="+1.2" unit="a week" delta="Established" />
    </StatGrid>`,
  }),
} satisfies Meta<typeof StatGrid>;

export default meta;
type Story = StoryObj<typeof meta>;

export const FourStats: Story = {};
