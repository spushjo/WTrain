import { useMutation, useQueryClient } from "@tanstack/vue-query";
import {
  apiRequest,
  type ExerciseCreate,
  ExerciseListSchema,
  type ExercisePatch,
  ExerciseSchema,
  queryKeys,
} from "@/shared/api";

export function exercisesQuery(includeArchived: boolean) {
  return {
    queryKey: queryKeys.exerciseList(includeArchived),
    queryFn: () =>
      apiRequest(
        "GET",
        includeArchived ? "exercises?include_archived=true" : "exercises",
        { schema: ExerciseListSchema },
      ),
  };
}

export function exerciseQuery(id: string) {
  return {
    queryKey: queryKeys.exercise(id),
    queryFn: () =>
      apiRequest("GET", `exercises/${id}`, { schema: ExerciseSchema }),
  };
}

// A write changes the lists and the one exercise, so it invalidates every exercise key.
export function useCreateExercise() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: ExerciseCreate) =>
      apiRequest("POST", "exercises", { schema: ExerciseSchema, body }),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.exercises }),
  });
}

export function usePatchExercise() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: ExercisePatch }) =>
      apiRequest("PATCH", `exercises/${id}`, { schema: ExerciseSchema, body }),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.exercises }),
  });
}
