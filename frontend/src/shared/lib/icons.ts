// WTrain's own 27 outline icons on a 24 px grid, drawn with round caps and joins in currentColor
// (ADR-0023; copied from docs/mockups/generator/icons.json). Components render them as inline
// <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round">
// with a stroke width by size: 16 px 2.1, 20 px 2.3, 24 px 2, 28 px 1.63.
export const icons = {
  today: ["M4 11 12 4.5 20 11v8a1.5 1.5 0 0 1-1.5 1.5H15v-5.5H9v5.5H5.5A1.5 1.5 0 0 1 4 19z"],
  history: ["M12 7.5V12l3 2", "M3.75 12a8.25 8.25 0 1 0 2.4-5.8", "M3.5 4.5V8H7"],
  exercises: ["M6.5 8v8", "M3.5 10v4", "M17.5 8v8", "M20.5 10v4", "M6.5 12h11"],
  settings: ["M4 7h9", "M17 7h3", "M4 17h3", "M11 17h9", "M15 5a2 2 0 1 1 0 4 2 2 0 0 1 0-4z", "M9 15a2 2 0 1 1 0 4 2 2 0 0 1 0-4z"],
  check: ["M5 12.5 10 17.5 19 7"],
  offline: ["M2.5 9a14 14 0 0 1 5-3.2", "M21.5 9a14 14 0 0 0-10.5-4.1", "M5.5 12.5a9 9 0 0 1 3.4-2.1", "M18.5 12.5a9 9 0 0 0-4.6-2.3", "M9 16a4.5 4.5 0 0 1 6 0", "M12 19.5h.01", "M3.5 3.5l17 17"],
  sync: ["M20 12a8 8 0 0 1-14.2 5", "M4 12a8 8 0 0 1 14.2-5", "M18.5 3.5V7H15", "M5.5 20.5V17H9"],
  alert: ["M12 3.5a8.5 8.5 0 1 1 0 17 8.5 8.5 0 0 1 0-17z", "M12 7.5V13", "M12 16.5h.01"],
  "sign-in": ["M14 4h4a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-4", "M10 8l4 4-4 4", "M14 12H4"],
  "new-best": ["M8 4.5h8v5a4 4 0 0 1-8 0z", "M8 6.5H5.5a2.5 2.5 0 0 0 2.6 3.9", "M16 6.5h2.5a2.5 2.5 0 0 1-2.6 3.9", "M12 13.5V17", "M8.5 20h7"],
  plateau: ["M3.5 12h15", "M15 8l4 4-4 4"],
  "long-break": ["M7 3.5h10", "M7 20.5h10", "M8 3.5v3a4 4 0 0 0 8 0v-3", "M8 20.5v-3a4 4 0 0 1 8 0v3"],
  "trend-up": ["M3.5 16.5 9 11l4 4 7.5-7.5", "M15 7.5h5.5V13"],
  "trend-down": ["M3.5 7.5 9 13l4-4 7.5 7.5", "M15 16.5h5.5V11"],
  plus: ["M12 5v14", "M5 12h14"],
  minus: ["M5 12h14"],
  close: ["M6 6l12 12", "M18 6 6 18"],
  "chevron-down": ["M6 9.5l6 6 6-6"],
  search: ["M10.5 4a6.5 6.5 0 1 1 0 13 6.5 6.5 0 0 1 0-13z", "M15.5 15.5 20 20"],
  edit: ["M14.5 5.5l4 4", "M4 20l1-4.5L15.8 4.7a1.8 1.8 0 0 1 2.5 0l1 1a1.8 1.8 0 0 1 0 2.5L8.5 19z"],
  trash: ["M4.5 6.5h15", "M9.5 6.5v-2h5v2", "M6.5 6.5l1 13h9l1-13", "M10 10.5v6", "M14 10.5v6"],
  table: ["M5.5 4.5h13A1.5 1.5 0 0 1 20 6v12a1.5 1.5 0 0 1-1.5 1.5h-13A1.5 1.5 0 0 1 4 18V6a1.5 1.5 0 0 1 1.5-1.5z", "M4 10h16", "M4 14.5h16", "M10 4.5v15"],
  chart: ["M4 4v16h16", "M7.5 15l4-4 3 3 5-6"],
  timer: ["M12 21a8 8 0 1 0 0-16 8 8 0 0 0 0 16z", "M12 9v4.5l2.5 1.5", "M9.5 2.5h5"],
  copy: ["M9 9h10.5v11H9z", "M15 9V4.5H4.5V15H9"],
  download: ["M12 4v11", "M7.5 10.5 12 15l4.5-4.5", "M5 19.5h14"],
  eye: ["M2.5 12s3.5-6.5 9.5-6.5 9.5 6.5 9.5 6.5-3.5 6.5-9.5 6.5S2.5 12 2.5 12z", "M12 9.5a2.5 2.5 0 1 1 0 5 2.5 2.5 0 0 1 0-5z"],
} as const satisfies Record<string, readonly string[]>;

export type IconName = keyof typeof icons;

// Stroke width that keeps the line optically even at each drawn size.
export const iconStroke = { 16: 2.1, 20: 2.3, 24: 2, 28: 1.63 } as const;
export type IconSize = keyof typeof iconStroke;
