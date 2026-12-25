// 05-ux-and-design.md, "Screens": en-US formats, always in the profile time zone.
function inZone(
  options: Intl.DateTimeFormatOptions,
): (instant: string, timeZone: string) => string {
  return (instant, timeZone) =>
    new Intl.DateTimeFormat("en-US", { ...options, timeZone }).format(
      new Date(instant),
    );
}

const formatDay = inZone({ month: "short", day: "numeric" });
const formatDayOfYear = inZone({
  month: "short",
  day: "numeric",
  year: "numeric",
});
const formatYear = inZone({ year: "numeric" });

// "Dec 4", or "Dec 4, 2025" when that is not this year.
export function formatShortDate(instant: string, timeZone: string): string {
  const thisYear = new Date(Date.now()).getFullYear();
  return formatYear(instant, timeZone) === String(thisYear)
    ? formatDay(instant, timeZone)
    : formatDayOfYear(instant, timeZone);
}
export const formatLongDate = inZone({
  weekday: "long",
  month: "long",
  day: "numeric",
});
export const formatTime = inZone({ hour: "numeric", minute: "2-digit" });

// A local date (YYYY-MM-DD) already names its day: Date parses it as UTC midnight, so read it in UTC.
export const formatLocalShortDate = (localDate: string) =>
  formatShortDate(localDate, "UTC");
// Never with its year, for a text that already says how long ago it was.
export const formatLocalDay = (localDate: string) =>
  formatDay(localDate, "UTC");
export const formatLocalShortMonth = (localDate: string) =>
  inZone({ month: "short", year: "numeric" })(localDate, "UTC");
export const formatLocalLongDate = (localDate: string) =>
  formatLongDate(localDate, "UTC");
export const formatLocalMonth = (localDate: string) =>
  inZone({ month: "long", year: "numeric" })(localDate, "UTC");

// m:ss, as 05 writes rest targets and timed sets (160 s is 2:40).
export function formatDuration(seconds: number): string {
  const s = seconds % 60;
  return `${Math.floor(seconds / 60)}:${s < 10 ? "0" : ""}${s}`;
}

// Whole days from a local date (YYYY-MM-DD) to today's date in the profile zone.
export function daysSinceLocalDate(
  localDate: string,
  timeZone: string,
  now = new Date(),
): number {
  const today = new Intl.DateTimeFormat("en-CA", { timeZone }).format(now);
  return Math.round((Date.parse(today) - Date.parse(localDate)) / 86_400_000);
}

// A change with its sign, minus as U+2212 like 03-analytics.md's copy; zero reads "+0".
export function formatSigned(value: number, digits: number): string {
  const magnitude = Math.abs(value).toFixed(digits);
  return value < 0 ? `\u2212${magnitude}` : `+${magnitude}`;
}
