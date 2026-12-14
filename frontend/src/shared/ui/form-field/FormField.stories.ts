import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, within } from "storybook/test";
import TextInput from "../text-input/TextInput.vue";
import FormField from "./FormField.vue";

const meta = {
  title: "shared/ui/FormField",
  component: FormField,
  render: (args) => ({
    components: { FormField, TextInput },
    setup: () => ({ args, value: "pull up" }),
    template: `<FormField v-bind="args" v-slot="{ id, describedBy, invalid }">
      <TextInput :id="id" v-model="value" :aria-describedby="describedBy" :invalid="invalid" />
    </FormField>`,
  }),
  args: { label: "Exercise name" },
} satisfies Meta<typeof FormField>;

export default meta;
type Story = StoryObj<typeof meta>;

const light = (canvas: HTMLElement) =>
  within(canvas.querySelector<HTMLElement>('[data-theme="light"]') ?? canvas);

export const Default: Story = {
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByLabelText("Exercise name"),
      "the label must name its control",
    ).toHaveValue("pull up");
  },
};

export const WithHint: Story = {
  args: { hint: "At least 12 characters. A short sentence works well." },
  play: async ({ canvasElement }) => {
    await expect(
      light(canvasElement).getByLabelText("Exercise name"),
    ).toHaveAccessibleDescription(
      "At least 12 characters. A short sentence works well.",
    );
  },
};

export const Invalid: Story = {
  args: { error: "This is already in use." },
  play: async ({ canvasElement }) => {
    const input = light(canvasElement).getByLabelText("Exercise name");
    await expect(input).toHaveAccessibleDescription("This is already in use.");
    await expect(input).toHaveAttribute("aria-invalid", "true");
  },
};
