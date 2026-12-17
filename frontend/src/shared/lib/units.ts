// 01-domain-model.md, "Conventions": mass is stored in grams and shown in kg or lb with one decimal.
const gramsPerPound = 453.59237;

function gramsPerUnit(unitSystem: string): number {
  return unitSystem === "imperial" ? gramsPerPound : 1000;
}

export function massValue(grams: number, unitSystem: string): number {
  return Math.round((grams / gramsPerUnit(unitSystem)) * 10) / 10;
}

export function gramsOf(value: number, unitSystem: string): number {
  return Math.round(value * gramsPerUnit(unitSystem));
}
