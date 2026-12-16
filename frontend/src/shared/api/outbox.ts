import { defineStore } from "pinia";
import { ref } from "vue";
import type { z } from "zod";
import { apiRequest } from "./client";

type WriteMethod = "PUT" | "PATCH" | "DELETE";

export interface OutboxEntry {
  seq: number;
  method: WriteMethod;
  path: string;
  body: unknown;
  error: unknown;
}

// What the outbox still has to send and what was refused (ADR-0007); F-031's banner reads it.
export const useOutboxStatus = defineStore("outbox", () => {
  const pending = ref<OutboxEntry[]>([]);
  const failed = ref<OutboxEntry[]>([]);
  return { pending, failed };
});

let seq = 0;
let tail: Promise<unknown> = Promise.resolve();

// Sends training-data writes strictly in enqueue order. In memory until F-031 makes it durable
// behind this same interface; a refused write is kept in `failed` and the next one still goes.
export function enqueue<S extends z.ZodType>(
  method: WriteMethod,
  path: string,
  body: unknown,
  schema: S,
): Promise<z.infer<S>>;
export function enqueue(
  method: WriteMethod,
  path: string,
  body?: unknown,
): Promise<void>;
export function enqueue(
  method: WriteMethod,
  path: string,
  body?: unknown,
  schema?: z.ZodType,
): Promise<unknown> {
  const status = useOutboxStatus();
  const entry: OutboxEntry = { seq: ++seq, method, path, body, error: null };
  status.pending.push(entry);
  const sent = tail.then(() =>
    schema
      ? apiRequest(method, path, { schema, body })
      : apiRequest(method, path, { body }),
  );
  tail = sent.catch(() => undefined);
  const done = () => {
    status.pending = status.pending.filter((e) => e.seq !== entry.seq);
  };
  return sent.then(
    (response) => {
      done();
      return response;
    },
    (error: unknown) => {
      done();
      status.failed.push({ ...entry, error });
      throw error;
    },
  );
}
