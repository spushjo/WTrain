import { describe, expect, it } from "vitest";
import { gramsOf, massValue } from "./units";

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
});
