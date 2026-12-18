// Every TanStack Query key, so a mutation can name exactly what it invalidates.
export const queryKeys = {
  me: ["me"] as const,
  profile: ["profile"] as const,
  sessions: ["sessions"] as const,
  tokens: ["tokens"] as const,
  exercises: ["exercises"] as const,
  exerciseList: (includeArchived: boolean) =>
    ["exercises", "list", { includeArchived }] as const,
  exercise: (id: string) => ["exercises", "one", id] as const,
  // Not under "exercises": logging a set leaves the plan of the workout in progress as it is.
  prefills: ["prefill"] as const,
  prefill: (exerciseId: string) => ["prefill", exerciseId] as const,
  workouts: ["workouts"] as const,
  activeWorkout: ["workouts", "active"] as const,
  workout: (id: string) => ["workouts", "one", id] as const,
  // Under "workouts": any workout write refreshes History.
  workoutList: (filters: Record<string, string>) =>
    ["workouts", "list", filters] as const,
  // Under its workout: whatever refreshes the workout refreshes the comparison too.
  workoutSummary: (id: string) => ["workouts", "one", id, "summary"] as const,
  // Without as_of: each visit asks as of its own clock, and offline the last answer stands (I32-2).
  dashboard: ["analytics", "dashboard"] as const,
  exerciseAnalytics: (id: string) => ["analytics", "exercise", id] as const,
};
