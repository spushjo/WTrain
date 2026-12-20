import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, within } from "storybook/test";
import { ref } from "vue";
import TimeZoneSelect from "./TimeZoneSelect.vue";

const meta = {
  title: "features/edit-profile/TimeZoneSelect",
  component: TimeZoneSelect,
  render: (args) => ({
    components: { TimeZoneSelect },
    setup: () => ({ zone: ref(args.modelValue) }),
    template: `<label for="zone">Time zone</label><TimeZoneSelect id="zone" v-model="zone" />`,
  }),
  args: { modelValue: "UTC" },
} satisfies Meta<typeof TimeZoneSelect>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const Closed: Story = {
  play: async ({ canvasElement }) => {
    await expect(light(canvasElement).getByRole("combobox")).toHaveValue("UTC");
  },
};

export const Filtered: Story = {
  play: async ({ canvasElement }) => {
    const select = light(canvasElement);
    const input = select.getByRole("combobox");
    await userEvent.clear(input);
    await userEvent.type(input, "Istanbul");
    await expect(
      await select.findByRole("option", { name: "Europe/Istanbul" }),
    ).toBeVisible();
    const field = input.getBoundingClientRect();
    const list = select.getByRole("listbox").getBoundingClientRect();
    await expect(
      [
        Math.round(list.top - field.bottom),
        Math.round(list.left - field.left),
        list.height <= 288,
      ],
      "the list drops down under the input, at most 18 rem tall",
    ).toEqual([8, 0, true]);
  },
};

export const NoMatch: Story = {
  play: async ({ canvasElement }) => {
    const select = light(canvasElement);
    const input = select.getByRole("combobox");
    await userEvent.clear(input);
    await userEvent.type(input, "Atlantis");
    await expect(
      await select.findByText("No time zone matches."),
    ).toBeVisible();
  },
};
