import {
  type OutboxEntry,
  type OutboxStatus,
  type SetEntry,
  SetEntrySchema,
  type SetPut,
  SetPutSchema,
  type WorkoutExercise,
  type WorkoutExercisePut,
  WorkoutExercisePutSchema,
} from "@/shared/api";

// A set as the owner logged it: on the server, or only in the outbox so far.
export type LoggedSet = SetPut & { id: string };
export type QueueState = "pending" | "failed";
export type QueuedSet = LoggedSet & { seq: number; state: QueueState };

export type QueuedEntry = WorkoutExercisePut & {
  id: string;
  seq: number;
  state: QueueState;
};

// The outbox's writes, oldest first, each with whether it waits or was refused (ADR-0007).
function queuedWrites(status: OutboxStatus) {
  return [
    ...status.failed.map((e) => ({ ...e, state: "failed" as const })),
    ...status.pending.map((e) => ({ ...e, state: "pending" as const })),
  ].sort((a, b) => a.seq - b.seq);
}

// The PUTs to one collection still in the outbox, with the id of the row each writes.
function queuedPuts(
  status: OutboxStatus,
  collection: string,
): (OutboxEntry & { id: string; state: QueueState })[] {
  return queuedWrites(status).flatMap((write) => {
    const id = new RegExp(`^${collection}/([^/]+)$`).exec(write.path)?.[1];
    return write.method === "PUT" && id ? [{ ...write, id }] : [];
  });
}

// The set writes of these workout exercises still in the outbox, oldest first.
export function queuedSets(
  status: OutboxStatus,
  workoutExerciseIds: readonly string[],
): QueuedSet[] {
  return queuedPuts(status, "sets").flatMap(({ body, id, seq, state }) => {
    const set = SetPutSchema.safeParse(body);
    if (!set.success) return [];
    if (!workoutExerciseIds.includes(set.data.workout_exercise_id)) return [];
    return [{ ...set.data, id, seq, state }];
  });
}

// The exercises added to this workout that are still in the outbox, oldest first.
export function queuedEntries(
  status: OutboxStatus,
  workoutId: string,
): QueuedEntry[] {
  return queuedPuts(status, "workout-exercises").flatMap(
    ({ body, id, seq, state }) => {
      const entry = WorkoutExercisePutSchema.safeParse(body);
      if (!entry.success || entry.data.workout_id !== workoutId) return [];
      return [{ ...entry.data, id, seq, state }];
    },
  );
}

// A workout exercise as the server will hold it once the PUT that adds it arrives.
export function asEntry(
  entry: WorkoutExercisePut & { id: string },
  exerciseName: string,
): WorkoutExercise {
  return {
    id: entry.id,
    workout_id: entry.workout_id,
    exercise_id: entry.exercise_id,
    exercise_name: exerciseName,
    position: entry.position,
    rest_target_s: entry.rest_target_s ?? null,
    notes: entry.notes ?? "",
    sets: [],
    session_value: null,
  };
}

// The server's workout exercises and those still in the outbox, in position order (ties by id).
export function withQueuedEntries(
  saved: readonly WorkoutExercise[],
  queued: readonly QueuedEntry[],
  nameOf: (exerciseId: string) => string,
): WorkoutExercise[] {
  const added = queued
    .filter((q) => !saved.some((s) => s.id === q.id))
    .map((q) => asEntry(q, nameOf(q.exercise_id)));
  return [...saved, ...added].sort(
    (a, b) => a.position - b.position || (a.id < b.id ? -1 : 1),
  );
}

// The server's sets with the outbox's newer copies over them, so a refetch never hides a queued set.
export function withQueued(
  saved: readonly LoggedSet[],
  queued: readonly QueuedSet[],
): LoggedSet[] {
  const latest = new Map(queued.map((q) => [q.id, q]));
  return [...saved.filter((s) => !latest.has(s.id)), ...latest.values()].sort(
    (a, b) => a.position - b.position,
  );
}

// The cached copy of a set the server has just taken, until the refetch brings its own.
export function asSaved(set: LoggedSet, now: string): SetEntry {
  return SetEntrySchema.parse({ ...set, created_at: now, updated_at: now });
}
