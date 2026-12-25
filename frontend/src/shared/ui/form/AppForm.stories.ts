import type { Meta, StoryObj } from "@storybook/vue3-vite";
import AppButton from "../button/AppButton.vue";
import FormField from "../form-field/FormField.vue";
import TextInput from "../text-input/TextInput.vue";
import AppForm from "./AppForm.vue";

const meta = {
  title: "shared/ui/AppForm",
  component: AppForm,
} satisfies Meta<typeof AppForm>;

export default meta;
type Story = StoryObj<typeof meta>;

const field = (label: string) =>
  `<FormField v-slot="{ id }" label="${label}"><TextInput :id="id" model-value="" /></FormField>`;

export const WithActions: Story = {
  render: () => ({
    components: { AppButton, AppForm, FormField, TextInput },
    template: `<AppForm>${field("Name")}${field("Notes")}
      <template #actions><AppButton variant="primary" large>Save</AppButton><AppButton large>Cancel</AppButton></template>
    </AppForm>`,
  }),
};

export const Row: Story = {
  render: () => ({
    components: { AppForm, FormField, TextInput },
    template: `<AppForm>
      <template #wide>${field("Exercise")}</template>
      <template #row>${field("From")}${field("To")}</template>
    </AppForm>`,
  }),
};
