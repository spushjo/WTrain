import { describe, expect, it } from "vitest";
import { instantFromLocal, localInput, parseMass } from "./edit";

describe("edit", () => {
  it("reads the start time in the workout's own zone", () => {
    expect(
      localInput("2026-10-30T22:30:00.000Z", "Europe/Lisbon"),
      "Lisbon is on UTC after the clocks went back on October 25",
    ).toBe("2026-10-30T22:30");
    expect(localInput("2026-10-30T22:30:00.000Z", "Europe/Istanbul")).toBe(
      "2026-10-31T01:30",
    );
  });

  it("turns the typed start back into an instant in that zone", () => {
    expect(instantFromLocal("2026-10-30T21:45", "Europe/Lisbon")).toBe(
      "2026-10-30T21:45:00.000Z",
    );
    expect(instantFromLocal("2026-10-31T01:30", "Europe/Istanbul")).toBe(
      "2026-10-30T22:30:00.000Z",
    );
    expect(
      instantFromLocal("2026-10-24T22:30", "Europe/Lisbon"),
      "before October 25 Lisbon is an hour ahead of UTC",
    ).toBe("2026-10-24T21:30:00.000Z");
    expect(
      instantFromLocal("2026-03-08T05:00", "America/New_York"),
      "05:00 EDT on the morning the clocks went forward at 07:00Z is 09:00Z",
    ).toBe("2026-03-08T09:00:00.000Z");
  });

  it("parses bodyweight typed in the owner's units", () => {
    expect(parseMass("78.5", "metric", null)).toEqual({ grams: 78_500 });
    expect(parseMass(" 173.1 ", "imperial", null)).toEqual({ grams: 78_517 });
    expect(parseMass("", "metric", null), "none recorded").toEqual({
      grams: null,
    });
  });

  it("refuses bodyweight it cannot store, in the owner's units", () => {
    expect(parseMass("78,5", "metric", null)).toEqual({
      error: { code: "invalid_format", params: {} },
    });
    expect(
      parseMass("19.9", "metric", null),
      "01 allows 20 000 to 400 000 g",
    ).toEqual({
      error: { code: "out_of_range", params: { min: "20", max: "400" } },
    });
    expect(
      parseMass("900", "imperial", null),
      "20 000 g is 44.1 lb and 400 000 g is 881.8 lb",
    ).toEqual({
      error: { code: "out_of_range", params: { min: "44.1", max: "881.8" } },
    });
    expect(
      parseMass("", "metric", 78_500),
      "a PATCH cannot clear a stored bodyweight (I19-2)",
    ).toEqual({ error: { code: "required", params: {} } });
  });
});
