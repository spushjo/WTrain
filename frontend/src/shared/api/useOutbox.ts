import { defineStore } from "pinia";
import { shallowRef, watch } from "vue";
import type { z } from "zod";
import { basePath, useOnline } from "@/shared/lib";
import { ApiError, apiRequest, setCsrfToken } from "./client";
import { MeSchema } from "./generated/zod";
import { createOutbox, type WriteMethod } from "./outbox";

// The app's one outbox and its status for the banner and the set rows (ADR-0007, R3-7).
export const useOutbox = defineStore("outbox", () => {
  const online = useOnline();
  const outbox = createOutbox({
    dbName: "wtrain-outbox",
    send: ({ method, path, body }, schema) =>
      schema
        ? apiRequest(method, path, { schema, body })
        : apiRequest(method, path, { body }),
    reauthenticate: async () => {
      try {
        setCsrfToken(
          (await apiRequest("GET", "auth/me", { schema: MeSchema })).csrf_token,
        );
        return true;
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) return false;
        throw error;
      }
    },
    isOnline: () => online.value,
    // The router's path of the current screen, without the base path.
    origin: () =>
      location.pathname.slice(basePath().length - 1) + location.search,
  });
  const status = shallowRef(outbox.getStatus());
  outbox.subscribe((next) => {
    status.value = next;
  });
  watch(online, () => outbox.wake());
  const { enqueue, retry, wake, check } = outbox;
  return { status, enqueue, retry, wake, check };
});

// Training-data writes, in order, durable across reloads and offline periods (ADR-0007, ADR-0008).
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
  return useOutbox().enqueue(method, path, body, schema);
}
