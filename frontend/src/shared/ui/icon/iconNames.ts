// The symbols of icons.svg, without their "icon-" prefix.
export const iconNames = [
  "home",
  "home-thin",
  "clock",
  "clock-thin",
  "dumbbell",
  "dumbbell-thin",
  "settings",
  "settings-thin",
  "trophy",
  "arrow-right",
  "chevron-down",
  "chevron-right",
  "cross",
  "trend-up",
  "trend-down",
  "minus",
  "plus",
  "tick",
  "circle-tick",
  "circle-attention",
  "circle-cross",
  "radio-on",
  "radio-off",
] as const;

export type IconName = (typeof iconNames)[number];
