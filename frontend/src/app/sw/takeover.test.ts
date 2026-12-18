import { describe, expect, it } from "vitest";
import { createTakeover, mayTakeOver } from "./takeover";

// A new release waits until no workout is open and the Log screen is closed (ADR-0007, R3-19).
function owner(route: string, workoutOpen: boolean) {
  const state = { route, workoutOpen };
  const asked: string[] = [];
  const takeover = createTakeover(
    () => asked.push(state.route),
    async () => mayTakeOver(state.route, state.workoutOpen),
  );
  return { state, asked, takeover };
}

describe("createTakeover", () => {
  it("waits for the open workout to finish, then takes over once", async () => {
    const { state, asked, takeover } = owner("log", true);
    await takeover.waiting();
    expect(
      asked,
      "a release never takes over in the middle of logging",
    ).toEqual([]);

    state.route = "today";
    await takeover.navigated();
    expect(asked, "the workout is still open on Today").toEqual([]);

    state.route = "workout";
    state.workoutOpen = false;
    await takeover.navigated();
    await takeover.navigated();
    expect(
      asked,
      "Finish opens the Workout screen; take over then, once",
    ).toEqual(["workout"]);
  });

  it("takes over at once when no workout is open", async () => {
    const { asked, takeover } = owner("today", false);
    await takeover.waiting();
    expect(asked).toEqual(["today"]);
  });

  it("does nothing on navigation without a release waiting", async () => {
    const { asked, takeover } = owner("today", false);
    await takeover.navigated();
    expect(asked, "skip-waiting with no new worker").toEqual([]);
  });
});

describe("mayTakeOver", () => {
  it("never on the Log screen, even with the workout just finished", () => {
    expect(mayTakeOver("log", false)).toBe(false);
    expect(mayTakeOver("today", true)).toBe(false);
    expect(mayTakeOver("today", false)).toBe(true);
  });
});
