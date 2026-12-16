import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/vue";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";
import { defineComponent, ref } from "vue";
import NumberStepper from "./NumberStepper.vue";

afterEach(cleanup);

// The Log screen's use: the value text is "{n} reps", as the page passes it.
const Host = defineComponent({
  components: { NumberStepper },
  props: { start: { type: Number, default: 8 } },
  setup: (props) => ({ value: ref(props.start) }),
  template: `<NumberStepper v-model="value" label="Set 1 reps" unit="reps"
    decrement-label="One rep fewer" increment-label="One rep more" :value-text="value + ' reps'" />`,
});

describe("NumberStepper", () => {
  it("supports arrow, page and home keys", async () => {
    const user = userEvent.setup();
    render(Host);
    const value = screen.getByRole("spinbutton", { name: "Set 1 reps" });
    await user.click(value);
    const expectValue = (n: number, after: string) => {
      expect(value, `after ${after}`).toHaveAttribute(
        "aria-valuenow",
        String(n),
      );
      expect(value, `after ${after}`).toHaveAttribute(
        "aria-valuetext",
        `${n} reps`,
      );
    };
    await user.keyboard("{ArrowUp}");
    expectValue(9, "Arrow Up, one step more");
    await user.keyboard("{PageDown}");
    expectValue(4, "Page Down, five steps fewer");
    await user.keyboard("{Home}");
    expectValue(0, "Home, the minimum");
    await user.keyboard("{PageUp}{ArrowDown}");
    expectValue(4, "Page Up then Arrow Down");
    await user.keyboard("{End}");
    expectValue(1000, "End, the maximum");
  });

  it("replaces the value with the digits typed", async () => {
    const user = userEvent.setup();
    render(Host);
    const value = screen.getByRole("spinbutton", { name: "Set 1 reps" });
    await user.click(value);
    await user.keyboard("12");
    expect(value, "typing 1 then 2 over 8 reads 12").toHaveAttribute(
      "aria-valuenow",
      "12",
    );
    await user.keyboard("{Backspace}");
    expect(value, "Backspace drops the last digit").toHaveAttribute(
      "aria-valuenow",
      "1",
    );
    await user.keyboard("{ArrowUp}5");
    expect(value, "a digit after an arrow starts a new value").toHaveAttribute(
      "aria-valuenow",
      "5",
    );
  });
});
