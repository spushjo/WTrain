import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { ref } from "vue";
import { useRouter } from "vue-router";
import { profileQuery } from "@/entities/owner";
import { putWorkout, putWorkoutExercise } from "@/entities/workout";
import { apiRequest, type Exercise, MeSchema, queryKeys, useOutbox } from "@/shared/api";
import { uuidv7 } from "@/shared/lib";

// Starts a workout with its first exercise in the profile's zone, then opens the log (05, "Log a session").
export function useStartWorkout() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const profile = useQuery(profileQuery);
  const outbox = useOutbox();
  const busy = ref(false);
  const error = ref<unknown>(null);

  async function start(exercise: Exercise) {
    busy.value = true;
    error.value = null;
    const workoutId = uuidv7();
    try {
      // Without an answer the Log screen could not open (I32-9), so ask before a write is queued.
      if (outbox.status.connection === "offline") {
        await apiRequest("GET", "auth/me", { schema: MeSchema });
        outbox.wake();
      }
      const timeZone =
        profile.data.value?.time_zone ??
        (await queryClient.fetchQuery(profileQuery)).time_zone;
      await Promise.all([
        putWorkout(workoutId, {
          started_at: new Date().toISOString(),
          time_zone: timeZone,
        }),
        putWorkoutExercise(uuidv7(), {
          workout_id: workoutId,
          exercise_id: exercise.id,
          position: 0,
        }),
      ]);
      await queryClient.invalidateQueries({ queryKey: queryKeys.workouts });
      await router.push({ name: "log", params: { id: workoutId } });
    } catch (e) {
      error.value = e;
    } finally {
      busy.value = false;
    }
  }

  return { start, busy, error };
}
