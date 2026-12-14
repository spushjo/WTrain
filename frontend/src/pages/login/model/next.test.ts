import { describe, expect, it } from "vitest";
import { safeNext } from "./next";

describe("safeNext", () => {
  it.each([
    ["/history?month=2026-11", "/history?month=2026-11"],
    ["//evil.example/", null],
    ["/\\evil.example/", null],
    ["https://evil.example/", null],
    ["history", null],
    [["/a", "/b"], null],
    [undefined, null],
  ])("keeps only an in-app path: %j gives %j", (next, want) => {
    expect(safeNext(next), "the place login returns to").toBe(want);
  });
});
