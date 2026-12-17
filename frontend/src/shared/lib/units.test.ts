import { describe, expect, it } from "vitest";
import { formatMass, formatValue, gramsOf, massValue } from "./units";

// 01-domain-model.md, "Conventions": grams stored, kg or lb shown with one decimal, 1 lb = 453.59237 g.
describe("units", () => {
  it("shows grams as kg or lb with one decimal", () => {
    expect(massValue(78_500, "metric")).toBe(78.5);
    expect(
      massValue(78_500, "imperial"),
      "78 500 g is 173.06 lb, shown as 173.1",
    ).toBe(173.1);
  });

  it("stores what the owner typed as whole grams", () => {
    expect(gramsOf(78.5, "metric")).toBe(78_500);
    expect(
      gramsOf(173.1, "imperial"),
      "173.1 lb is 78 516.84 g, stored as 78 517",
    ).toBe(78_517);
  });

  it("converts grams to kg and lb and back", () => {
    expect(gramsOf(2.5, "metric"), "one 2.5 kg step").toBe(2_500);
    expect(formatMass(2_500, "metric"), "2.5 kg shown").toBe("2.5");
    expect(
      Math.abs(gramsOf(5, "imperial") - 5 * 453.59237),
      "one 5 lb step stored within 1 g of 2267.96 g",
    ).toBeLessThanOrEqual(1);
    expect(
      formatMass(gramsOf(5, "imperial"), "imperial"),
      "5 lb shown with its one decimal",
    ).toBe("5.0");
    expect(gramsOf(10, "imperial"), "+10 lb added load").toBe(4_536);
    expect(formatMass(4_536, "imperial"), "4536 g shown as 10.0 lb again").toBe(
      "10.0",
    );
    expect(formatMass(60_000, "metric"), "a whole kg keeps its decimal").toBe(
      "60.0",
    );
  });

  it("formats a timed value as minutes and seconds", () => {
    const as = {
      reps: (value: string) => ["log.log_set", value],
      time: (value: string) => ["log.log_set_time", value],
    };
    expect(
      formatValue(160, "time", as),
      "a 160 s session value of a timed exercise, with its _time key",
    ).toEqual(["log.log_set_time", "2:40"]);
    expect(formatValue(45, "time", as)[1], "a 45 s plank set").toBe("0:45");
    expect(
      formatValue(1200, "reps", as),
      "reps keep their key and count format",
    ).toEqual(["log.log_set", "1,200"]);
  });
});
