// Every IANA zone the browser knows, plus UTC (the owner's zone until setup, absent from some lists)
// and the current value, so a zone the server holds always shows.
export function timeZones(current: string): string[] {
  return [
    ...new Set([...Intl.supportedValuesOf("timeZone"), "UTC", current]),
  ].sort();
}

export function zoneLabel(zone: string): string {
  return zone.replaceAll("_", " ");
}
