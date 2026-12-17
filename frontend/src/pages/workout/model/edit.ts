import { gramsOf, massValue } from "@/shared/lib";

export type MassInput =
  | { grams: number | null }
  | { error: { code: string; params: Record<string, string> } };

// 01-domain-model.md, "workout": bodyweight_g is 20 000 to 400 000.
const minBodyweightG = 20_000;
const maxBodyweightG = 400_000;

function partsIn(instant: number, timeZone: string): Record<string, number> {
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone,
    hourCycle: "h23",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  }).formatToParts(new Date(instant));
  return Object.fromEntries(parts.map((p) => [p.type, Number(p.value)]));
}

// How far the zone's wall clock is ahead of UTC at instant.
function offsetMs(instant: number, timeZone: string): number {
  const p = partsIn(instant, timeZone);
  const wall = Date.UTC(
    p.year!,
    p.month! - 1,
    p.day,
    p.hour,
    p.minute,
    p.second,
  );
  return wall - Math.floor(instant / 1000) * 1000;
}

// The value of a datetime-local input showing instant in the workout's zone (R5-14).
export function localInput(instant: string, timeZone: string): string {
  const p = partsIn(Date.parse(instant), timeZone);
  const two = (n: number | undefined) => String(n).padStart(2, "0");
  return `${p.year}-${two(p.month)}-${two(p.day)}T${two(p.hour)}:${two(p.minute)}`;
}

// The instant a datetime-local value means in timeZone; the second pass settles a DST change.
export function instantFromLocal(value: string, timeZone: string): string {
  const [date = "", time = ""] = value.split("T");
  const [y, m, d] = date.split("-").map(Number);
  const [h, min] = time.split(":").map(Number);
  const wall = Date.UTC(y!, m! - 1, d, h, min);
  const first = wall - offsetMs(wall, timeZone);
  return new Date(wall - offsetMs(first, timeZone)).toISOString();
}

// Bodyweight as typed in kg or lb, checked in those units so the message reads in them.
export function parseMass(
  text: string,
  unitSystem: string,
  stored: number | null,
): MassInput {
  const typed = text.trim();
  if (typed === "")
    return stored === null
      ? { grams: null }
      : { error: { code: "required", params: {} } };
  if (!/^\d+(\.\d+)?$/.test(typed))
    return { error: { code: "invalid_format", params: {} } };
  const grams = gramsOf(Number(typed), unitSystem);
  if (grams < minBodyweightG || grams > maxBodyweightG)
    return {
      error: {
        code: "out_of_range",
        params: {
          min: String(massValue(minBodyweightG, unitSystem)),
          max: String(massValue(maxBodyweightG, unitSystem)),
        },
      },
    };
  return { grams };
}
