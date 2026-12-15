import type { Meta, StoryObj } from "@storybook/vue3-vite";
import FormField from "../form-field/FormField.vue";
import SelectInput from "./SelectInput.vue";

const meta = {
  title: "shared/ui/SelectInput",
  component: SelectInput,
  render: (args) => ({
    components: { FormField, SelectInput },
    setup: () => ({ args, value: args.modelValue }),
    template: `<FormField v-slot="{ id, describedBy }" label="Language" hint="More languages may come later.">
      <SelectInput :id="id" v-bind="args" v-model="value" :described-by="describedBy" />
    </FormField>`,
  }),
  args: {
    modelValue: "en-US",
    options: [{ value: "en-US", label: "English (US)" }],
  },
} satisfies Meta<typeof SelectInput>;

export default meta;
type Story = StoryObj<typeof meta>;

export const OneOption: Story = {};
export const SeveralOptions: Story = {
  args: {
    modelValue: "metric",
    options: [
      { value: "metric", label: "Metric (kg)" },
      { value: "imperial", label: "Imperial (lb)" },
    ],
  },
};
