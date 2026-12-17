import {
  ActiveWorkoutSchema,
  apiRequest,
  enqueue,
  queryKeys,
  type WorkoutExercisePut,
  WorkoutExerciseSchema,
  type WorkoutPatch,
  type WorkoutPut,
  WorkoutSchema,
} from "@/shared/api";

export const activeWorkoutQuery = {
  queryKey: queryKeys.activeWorkout,
  queryFn: () =>
    apiRequest("GET", "workouts/active", { schema: ActiveWorkoutSchema }),
};

export function workoutQuery(id: string) {
  return {
    queryKey: queryKeys.workout(id),
    queryFn: () =>
      apiRequest("GET", `workouts/${id}`, { schema: WorkoutSchema }),
  };
}

// Training-data writes go through the outbox under client ids (ADR-0007, ADR-0008).
export function putWorkout(id: string, body: WorkoutPut) {
  return enqueue("PUT", `workouts/${id}`, body, WorkoutSchema);
}

export function putWorkoutExercise(id: string, body: WorkoutExercisePut) {
  return enqueue("PUT", `workout-exercises/${id}`, body, WorkoutExerciseSchema);
}

// Finish sends ended_at; the Workout screen's Edit sends the fields the owner changed.
export function patchWorkout(id: string, body: WorkoutPatch) {
  return enqueue("PATCH", `workouts/${id}`, body, WorkoutSchema);
}

export function deleteWorkout(id: string) {
  return enqueue("DELETE", `workouts/${id}`);
}
