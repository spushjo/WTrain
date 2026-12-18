import { formatDuration, formatSigned } from "./format";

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

const oneDecimal = new Intl.NumberFormat("en-US", {
  minimumFractionDigits: 1,
  maximumFractionDigits: 1,
});

export function formatMass(grams: number, unitSystem: string): string {
  return oneDecimal.format(massValue(grams, unitSystem));
}

// 05, "Screens": the load stepper moves by 2.5 kg or 5 lb.
export function loadStep(unitSystem: string): number {
  return unitSystem === "imperial" ? 5 : 2.5;
}

const count = new Intl.NumberFormat("en-US");

// 05, "Measure": a timed value (in seconds) reads m:ss under the key's _time sibling. Each measure
// gets its own t() call, so the dead-key test sees both keys (I7-4).
export function formatValue<T>(
  value: number,
  measure: string,
  as: { reps: (value: string) => T; time: (value: string) => T },
): T {
  return measure === "time"
    ? as.time(formatDuration(value))
    : as.reps(count.format(value));
}

// A change between two session values: + or a true minus, then the size, m:ss when timed.
export function formatChange(delta: number, measure: string): string {
  const size = formatValue(Math.abs(delta), measure, {
    reps: (s) => s,
    time: (s) => s,
  });
  return `${formatSigned(delta, 0).charAt(0)}${size}`;
}
