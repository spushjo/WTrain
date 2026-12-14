import { describe, expect, it } from "vitest";
import { formatLongDate, formatShortDate, formatTime } from "./format";

describe("format", () => {
  // F-007's acceptance example: 15:13 UTC is 18:13 in Istanbul (UTC+3).
  const instant = "2026-12-10T15:13:37Z";
  const zone = "Europe/Istanbul";

  it("formats dates in the profile time zone", () => {
    expect(formatShortDate(instant, zone), "short date").toBe("Dec 10");
    expect(formatLongDate(instant, zone), "long date").toBe(
      "Thursday, December 10",
    );
    expect(formatTime(instant, zone), "time of day").toBe("6:13 PM");
  });

  it("dates an evening instant by the profile zone, not by UTC", () => {
    // 22:30 UTC on Dec 10 is already Dec 11 in Istanbul.
    expect(
      formatShortDate("2026-12-10T22:30:00Z", zone),
      "the date was taken in UTC or the machine's zone instead of the profile's",
    ).toBe("Dec 11");
  });
});
