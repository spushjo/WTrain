import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/vue";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import { i18n } from "@/shared/i18n";
import AppSkeleton from "./AppSkeleton.vue";

describe("AppSkeleton", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => {
    cleanup();
    vi.useRealTimers();
  });

  it("appears only after 300 ms, so quick loads show no placeholder", async () => {
    render(AppSkeleton, { global: { plugins: [i18n] } });
    vi.advanceTimersByTime(299);
    await nextTick();
    expect(
      screen.queryByText("Loading…"),
      "no skeleton for a load under 300 ms",
    ).not.toBeInTheDocument();

    vi.advanceTimersByTime(1);
    await nextTick();
    expect(screen.getByText("Loading…")).toBeInTheDocument();
  });
});
