import {
  type OutboxStatus,
  type SetEntry,
  SetEntrySchema,
  type SetPut,
  SetPutSchema,
} from "@/shared/api";

// A set as the owner logged it: on the server, or only in the outbox so far.
export type LoggedSet = SetPut & { id: string };
export type QueueState = "pending" | "failed";
export type QueuedSet = LoggedSet & { seq: number; state: QueueState };

// One workout exercise's set writes still in the outbox, oldest first (ADR-0007).
export function queuedSets(
  status: OutboxStatus,
  workoutExerciseId: string,
): QueuedSet[] {
  const entries = [
    ...status.failed.map((e) => ({ ...e, state: "failed" as const })),
    ...status.pending.map((e) => ({ ...e, state: "pending" as const })),
  ].sort((a, b) => a.seq - b.seq);
  return entries.flatMap(({ method, path, body, seq, state }) => {
    const id = /^sets\/([^/]+)$/.exec(path)?.[1];
    const set = SetPutSchema.safeParse(body);
    if (method !== "PUT" || !id || !set.success) return [];
    if (set.data.workout_exercise_id !== workoutExerciseId) return [];
    return [{ ...set.data, id, seq, state }];
  });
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
