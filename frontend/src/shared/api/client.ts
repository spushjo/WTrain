import type { z } from "zod";
import { basePath } from "@/shared/lib";
import type { FieldError } from "./generated/types";
import { ErrorEnvelopeSchema } from "./generated/zod";

type Method = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";

// A failed request, carrying the error envelope's parts the frontend renders (04-api.md, "Error envelope").
export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    readonly messageKey: string,
    readonly fields: FieldError[] = [],
    readonly retryAfterSeconds: number | null = null,
  ) {
    super(`${status} ${code}`);
    this.name = "ApiError";
  }
}

// The translation key of what went wrong; anything but an envelope is the server's fault.
export function messageKeyOf(error: unknown): string {
  if (isNetworkError(error)) return "common.offline_write";
  return error instanceof ApiError ? error.messageKey : "api.error.internal";
}

// fetch rejects with a TypeError when no answer came back: offline, or the connection dropped.
export function isNetworkError(error: unknown): boolean {
  return error instanceof TypeError;
}

// Reads run even offline, so the service worker can answer from its cache (R4-27). Only a server
// error is worth another try: no answer is the offline state, and a 4xx stays a 4xx.
export const queryDefaults = {
  networkMode: "offlineFirst",
  retry: (failures: number, error: unknown) =>
    error instanceof ApiError && error.status >= 500 && failures < 3,
} as const;

let csrfToken: string | null = null;

// The token of the current session, from Me; every write sends it as X-CSRF-Token.
export function setCsrfToken(token: string | null): void {
  csrfToken = token;
}

let cachedAnswer = () => {};

// Told of each read the service worker answered from its cache, as the server gave no answer.
export function onCachedAnswer(listener: () => void): void {
  cachedAnswer = listener;
}

export function apiRequest<S extends z.ZodType>(
  method: Method,
  path: string,
  options: { schema: S; body?: unknown },
): Promise<z.infer<S>>;
export function apiRequest(
  method: Method,
  path: string,
  options?: { body?: unknown },
): Promise<void>;
export async function apiRequest(
  method: Method,
  path: string,
  options: { schema?: z.ZodType; body?: unknown } = {},
): Promise<unknown> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (options.body !== undefined) headers["Content-Type"] = "application/json";
  if (method !== "GET" && csrfToken) headers["X-CSRF-Token"] = csrfToken;
  const response = await fetch(
    new URL(`${basePath()}api/v1/${path}`, document.baseURI),
    {
      method,
      headers,
      body:
        options.body === undefined ? undefined : JSON.stringify(options.body),
    },
  );
  if (response.headers.has("X-WTrain-Cached")) cachedAnswer();
  if (!response.ok) throw await errorOf(response);
  if (!options.schema) return undefined;
  const parsed = options.schema.safeParse(await response.json());
  if (!parsed.success) {
    console.error(
      `${method} ${path}: response breaks its schema`,
      parsed.error.issues,
    );
    throw internal(response.status);
  }
  return parsed.data;
}

async function errorOf(response: Response): Promise<ApiError> {
  const parsed = ErrorEnvelopeSchema.safeParse(
    await response.json().catch(() => null),
  );
  if (!parsed.success) return internal(response.status);
  const { code, message_key, fields } = parsed.data.error;
  const retryAfter = Number.parseInt(
    response.headers.get("Retry-After") ?? "",
    10,
  );
  return new ApiError(
    response.status,
    code,
    message_key,
    fields,
    Number.isNaN(retryAfter) ? null : retryAfter,
  );
}

function internal(status: number): ApiError {
  return new ApiError(status, "internal", "api.error.internal");
}
