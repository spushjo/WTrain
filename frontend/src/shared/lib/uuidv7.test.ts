import { describe, expect, it } from "vitest";
import { uuidv7 } from "./uuidv7";

// RFC 9562, section 5.7: 48-bit Unix milliseconds, version 7, variant 10, the rest random.
describe("uuidv7", () => {
  it("is a canonical lower-case UUID whose first 48 bits are the time", () => {
    const id = uuidv7(Date.UTC(2026, 11, 13, 8, 20));
    expect(id, "the server refuses anything but the canonical form").toMatch(
      /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/,
    );
    expect(
      id.slice(0, 13),
      "ids sort by creation time only if the time leads",
    ).toBe("01a26e7c-c380");
  });

  it("differs on every call within one millisecond", () => {
    const now = Date.UTC(2026, 11, 13, 8, 20);
    const ids = new Set(Array.from({ length: 1000 }, () => uuidv7(now)));
    expect(ids.size, "a repeated id would overwrite another write").toBe(1000);
  });
});
