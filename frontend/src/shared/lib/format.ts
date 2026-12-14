// 05-ux-and-design.md, "Screens": en-US formats, always in the profile time zone.
function inZone(
  options: Intl.DateTimeFormatOptions,
): (instant: string, timeZone: string) => string {
  return (instant, timeZone) =>
    new Intl.DateTimeFormat("en-US", { ...options, timeZone }).format(
      new Date(instant),
    );
}

export const formatShortDate = inZone({ month: "short", day: "numeric" });
export const formatLongDate = inZone({
  weekday: "long",
  month: "long",
  day: "numeric",
});
export const formatTime = inZone({ hour: "numeric", minute: "2-digit" });
