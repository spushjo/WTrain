export type Section = "today" | "history" | "exercises" | "settings";

// Which destination each route belongs to (05, "Information architecture").
const sections: Record<Section, string[]> = {
  today: ["today", "log"],
  history: ["history", "workout"],
  exercises: ["exercises", "exercise-new", "exercise", "exercise-edit"],
  settings: ["settings", "security", "data"],
};

export function sectionOf(routeName: unknown): Section | undefined {
  return (Object.keys(sections) as Section[]).find((section) =>
    sections[section].includes(String(routeName)),
  );
}
