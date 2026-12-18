import {
  apiRequest,
  queryKeys,
  WorkoutSummaryReportSchema,
} from "@/shared/api";

export function workoutSummaryQuery(id: string) {
  return {
    queryKey: queryKeys.workoutSummary(id),
    queryFn: () =>
      apiRequest("GET", `workouts/${id}/summary`, {
        schema: WorkoutSummaryReportSchema,
      }),
  };
}
