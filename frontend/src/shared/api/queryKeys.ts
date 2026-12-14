// Every TanStack Query key, so a mutation can name exactly what it invalidates.
export const queryKeys = {
  me: ["me"] as const,
  profile: ["profile"] as const,
  sessions: ["sessions"] as const,
  tokens: ["tokens"] as const,
};
