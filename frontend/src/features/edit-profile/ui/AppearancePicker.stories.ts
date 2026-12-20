import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, within } from "storybook/test";
import { ref } from "vue";
import AppearancePicker from "./AppearancePicker.vue";

const meta = {
  title: "features/edit-profile/AppearancePicker",
  component: AppearancePicker,
  args: { theme: "system", accent: "classic" },
  render: (args) => ({
    components: { AppearancePicker },
    setup: () => ({ theme: ref(args.theme), accent: ref(args.accent) }),
    template: `<AppearancePicker v-model:theme="theme" v-model:accent="accent" />`,
  }),
} satisfies Meta<typeof AppearancePicker>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const Default: Story = {
  play: async ({ canvasElement }) => {
    const picker = light(canvasElement);
    await expect(picker.getByRole("radio", { name: "System" })).toBeChecked();
    await expect(
      picker.getByRole("radio", { name: "Classic" }),
      "the accent tiles are radios too",
    ).toBeChecked();
    await userEvent.click(picker.getByRole("radio", { name: "Ember" }));
    await expect(picker.getByRole("radio", { name: "Ember" })).toBeChecked();
    await userEvent.click(picker.getByRole("radio", { name: "Dark" }));
    await expect(picker.getByRole("radio", { name: "Dark" })).toBeChecked();
  },
};

export const EmberDark: Story = {
  args: { theme: "dark", accent: "ember" },
};

export const Contrast: Story = { args: { accent: "contrast" } };
