import { apiRequest, ExerciseAnalyticsSchema, queryKeys } from "@/shared/api";

// As the dashboard: as of the device's clock, keyed without it (I32-2).
export function exerciseAnalyticsQuery(id: string) {
  return {
    queryKey: queryKeys.exerciseAnalytics(id),
    queryFn: () =>
      apiRequest(
        "GET",
        `analytics/exercises/${id}?as_of=${encodeURIComponent(new Date().toISOString())}`,
        { schema: ExerciseAnalyticsSchema },
      ),
  };
}
