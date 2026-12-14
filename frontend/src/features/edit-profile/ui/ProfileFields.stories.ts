import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import { ref } from "vue";
import ProfileFields from "./ProfileFields.vue";

const meta = {
  title: "features/edit-profile/ProfileFields",
  component: ProfileFields,
  render: (args) => ({
    components: { ProfileFields },
    setup: () => ({
      timeZone: ref(args.timeZone),
      unitSystem: ref(args.unitSystem),
    }),
    template: `<ProfileFields v-model:time-zone="timeZone" v-model:unit-system="unitSystem" />`,
  }),
  args: { timeZone: "Europe/Istanbul", unitSystem: "metric" },
} satisfies Meta<typeof ProfileFields>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const Metric: Story = {
  play: async ({ canvasElement }) => {
    const fields = light(canvasElement);
    await expect(fields.getByLabelText("Time zone")).toHaveValue(
      "Europe/Istanbul",
    );
    await expect(
      fields.getByLabelText("Time zone"),
    ).toHaveAccessibleDescription(
      "Workouts are dated in this time zone. You can change it per workout later.",
    );
    await expect(
      fields.getByRole("radio", { name: "Metric (kg)" }),
    ).toBeChecked();
  },
};

export const Imperial: Story = {
  args: { timeZone: "America/New_York", unitSystem: "imperial" },
  play: async ({ canvasElement }) => {
    const fields = light(canvasElement);
    await expect(
      fields.getByLabelText("Time zone"),
      "underscores read as spaces",
    ).toHaveValue("America/New York");
    await expect(
      fields.getByRole("radio", { name: "Imperial (lb)" }),
    ).toBeChecked();
  },
};
