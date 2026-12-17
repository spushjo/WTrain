import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/vue";
import { afterEach, describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import { i18n } from "@/shared/i18n";
import { useAnnouncer } from "@/shared/lib";
import RestTimer from "./RestTimer.vue";

afterEach(() => {
  vi.unstubAllGlobals();
  cleanup();
});

function renderTimer(remaining: number, done: boolean) {
  return render(RestTimer, {
    props: { afterSet: 2, remaining, done },
    global: { plugins: [i18n] },
  });
}

describe("RestTimer", () => {
  it("announces Rest over once and vibrates 200 ms at zero", async () => {
    const vibrate = vi.fn(() => true);
    vi.stubGlobal("navigator", { vibrate });
    const { message } = useAnnouncer();
    const { rerender } = renderTimer(1, false);
    expect(
      screen.getByRole("timer", { name: "Rest after set 2" }),
    ).toHaveTextContent("0:01");
    expect(vibrate, "no buzz while the rest runs").not.toHaveBeenCalled();

    await rerender({ afterSet: 2, remaining: 0, done: true });
    await nextTick();
    expect(screen.getByRole("timer")).toHaveTextContent("Rest over");
    expect(message.value, "the polite live region reads it").toBe("Rest over");
    await rerender({ afterSet: 2, remaining: 0, done: true });
    await rerender({ afterSet: 2, remaining: 30, done: false });
    await nextTick();
    expect(
      vibrate,
      "one buzz when the rest ends, none when +30 s starts it again",
    ).toHaveBeenCalledOnce();
    expect(vibrate).toHaveBeenCalledWith(200);
  });

  it("does not announce a rest that was already over when it appears", async () => {
    const vibrate = vi.fn(() => true);
    vi.stubGlobal("navigator", { vibrate });
    const { message, announce } = useAnnouncer();
    await announce("");
    renderTimer(0, true);
    await nextTick();
    expect(screen.getByRole("timer")).toHaveTextContent("Rest over");
    expect(message.value, "coming back to the page is not news").toBe("");
    expect(vibrate).not.toHaveBeenCalled();
  });

  it("still says Rest over where the browser cannot vibrate", async () => {
    vi.stubGlobal("navigator", {});
    const { message } = useAnnouncer();
    const { rerender } = renderTimer(1, false);
    await rerender({ afterSet: 2, remaining: 0, done: true });
    await nextTick();
    expect(message.value).toBe("Rest over");
  });
});
