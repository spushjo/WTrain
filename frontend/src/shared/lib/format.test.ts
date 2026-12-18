import { describe, expect, it } from "vitest";
import {
  daysSinceLocalDate,
  formatDuration,
  formatLocalLongDate,
  formatLocalShortDate,
  formatLongDate,
  formatShortDate,
  formatSigned,
  formatTime,
} from "./format";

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

  it("writes durations as m:ss", () => {
    // 05-ux-and-design.md: 160 s is 2:40; the rest stepper runs 0 to 15:00, default 2:00.
    expect(formatDuration(160), "the Measure paragraph's example").toBe("2:40");
    expect(formatDuration(0), "no rest").toBe("0:00");
    expect(formatDuration(120), "the default rest").toBe("2:00");
    expect(formatDuration(900), "the longest rest").toBe("15:00");
  });

  it("counts days since a local date from today in the profile zone", () => {
    // At 22:30 UTC on Dec 10 it is already Dec 11 in Istanbul, so Dec 8 is 3 days ago.
    const now = new Date("2026-12-10T22:30:00Z");
    expect(
      daysSinceLocalDate("2026-12-08", zone, now),
      "today was taken in UTC instead of the profile zone",
    ).toBe(3);
    expect(daysSinceLocalDate("2026-12-11", zone, now), "today").toBe(0);
  });

  it("formats a local date as the day it names, in any machine zone", () => {
    // 05's Today copy: Dec 4 in "Last: Dec 4, 39 reps", Sunday, December 13 in the eyebrow.
    const machineZone = process.env.TZ;
    process.env.TZ = "America/Los_Angeles";
    try {
      expect(
        formatLocalShortDate("2026-12-04"),
        "a local date read as UTC midnight lands on the day before west of UTC",
      ).toBe("Dec 4");
      expect(formatLocalLongDate("2026-12-13")).toBe("Sunday, December 13");
    } finally {
      process.env.TZ = machineZone;
    }
  });

  // 03-analytics.md's generated copy: "+1.2 reps a week", "typically −8.7%", a change of "+0".
  it("signs a rate with + or a true minus, rounded as the copy writes it", () => {
    expect(formatSigned(1.151, 1), "a rising trend").toBe("+1.2");
    expect(formatSigned(-8.7, 1), "a fall reads with U+2212").toBe("\u22128.7");
    expect(formatSigned(-1, 0), "a whole-number drop").toBe("\u22121");
    expect(formatSigned(0, 0), "no change still carries a sign").toBe("+0");
  });
});
