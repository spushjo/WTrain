import { createPinia, setActivePinia } from "pinia";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useRestTimer } from "./useRestTimer";

beforeEach(() => {
  setActivePinia(createPinia());
  vi.useFakeTimers();
  vi.setSystemTime(new Date("2026-12-13T08:24:10.000Z"));
});
afterEach(() => {
  vi.useRealTimers();
});

describe("useRestTimer", () => {
  it("counts down with fake timers and adds 30 s", () => {
    const timer = useRestTimer();
    timer.start(120, 1);
    expect(timer.visible, "logging set 1 opens the timer").toBe(true);
    expect(timer.afterSet).toBe(1);
    expect(timer.remaining, "it starts at the rest target").toBe(120);
    vi.advanceTimersByTime(45_000);
    expect(timer.remaining, "45 s later, 75 s are left").toBe(75);
    timer.add(30);
    expect(timer.remaining, "+30 s grows the rest by 30 s").toBe(105);
    vi.advanceTimersByTime(5_000);
    expect(timer.remaining, "and it keeps counting").toBe(100);
  });

  it("closes on Skip and stays closed", () => {
    const timer = useRestTimer();
    timer.start(120, 1);
    timer.close();
    vi.advanceTimersByTime(200_000);
    expect(timer.visible, "a skipped timer is gone").toBe(false);
    expect(timer.done, "and never reports Rest over").toBe(false);
  });

  it("is done at zero, once, and stops counting", () => {
    const timer = useRestTimer();
    timer.start(90, 2);
    vi.advanceTimersByTime(89_000);
    expect(timer.done, "one second of rest is left").toBe(false);
    vi.advanceTimersByTime(1_000);
    expect(timer.done, "the rest is over at zero").toBe(true);
    expect(timer.remaining).toBe(0);
    expect(timer.visible, "Rest over stays on screen").toBe(true);
    expect(vi.getTimerCount(), "nothing ticks after the end").toBe(0);
  });

  it("keeps time while the phone sleeps", () => {
    const timer = useRestTimer();
    timer.start(120, 1);
    // A locked screen suspends intervals, but the clock moves on.
    vi.setSystemTime(new Date("2026-12-13T08:25:10.000Z"));
    vi.advanceTimersByTime(1_000);
    expect(timer.remaining, "61 s after the set, 59 s are left").toBe(59);
  });

  it("restarts from the rest target for the next set", () => {
    const timer = useRestTimer();
    timer.start(120, 1);
    vi.advanceTimersByTime(30_000);
    timer.start(120, 2);
    expect(timer.afterSet).toBe(2);
    expect(timer.remaining, "the next set restarts the full rest").toBe(120);
  });

  it("adds 30 s to a finished rest as a new short rest", () => {
    const timer = useRestTimer();
    timer.start(60, 1);
    vi.advanceTimersByTime(90_000);
    timer.add(30);
    expect(timer.done, "+30 s after Rest over counts again").toBe(false);
    expect(timer.remaining, "30 s from now, not from when it ended").toBe(30);
  });
});
