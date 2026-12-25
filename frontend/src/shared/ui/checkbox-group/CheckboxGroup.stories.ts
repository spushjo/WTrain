import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, within } from "storybook/test";
import { ref } from "vue";
import CheckboxGroup from "./CheckboxGroup.vue";

const meta = {
  title: "shared/ui/CheckboxGroup",
  component: CheckboxGroup,
  args: {
    legend: "Scopes",
    modelValue: ["read"],
    options: [
      { value: "read", label: "Read: view your training data" },
      { value: "write", label: "Write: log and change training data" },
      { value: "admin", label: "Admin: profile, tokens and backups" },
    ],
  },
  render: (args) => ({
    components: { CheckboxGroup },
    setup: () => ({ args, value: ref(args.modelValue) }),
    template: `<CheckboxGroup v-bind="args" v-model="value" />`,
  }),
} satisfies Meta<typeof CheckboxGroup>;

export default meta;
type Story = StoryObj<typeof meta>;

function lightFrame(canvasElement: HTMLElement) {
  return within(
    canvasElement.querySelector<HTMLElement>('[data-theme="light"]') ??
    canvasElement,
  );
}

export const Default: Story = {
  play: async ({ canvasElement }) => {
    const group = lightFrame(canvasElement).getByRole("group", {
      name: "Scopes",
    });
    const write = within(group).getByRole("checkbox", { name: /^Write/ });
    await userEvent.click(write);
    await expect(write).toBeChecked();
    await expect(
      within(group).getByRole("checkbox", { name: /^Read/ }),
      "choosing one keeps the others",
    ).toBeChecked();
  },
};

export const Invalid: Story = {
  args: { modelValue: [], error: "This is required." },
  play: async ({ canvasElement }) => {
    await expect(
      lightFrame(canvasElement).getByRole("group", { name: "Scopes" }),
    ).toHaveAccessibleDescription("This is required.");
  },
};

export const Disabled: Story = {
  args: { disabled: true },
  play: async ({ canvasElement }) => {
    await expect(
      lightFrame(canvasElement).getByRole("checkbox", { name: /^Read/ }),
    ).toBeDisabled();
  },
};

export const OneCheckbox: Story = {
  args: {
    legend: undefined,
    modelValue: [],
    options: [{ value: "archived", label: "Show archived" }],
  },
};
