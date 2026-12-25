import { type DBSchema, openDB } from "idb";
import type { z } from "zod";

export type WriteMethod = "PUT" | "PATCH" | "DELETE";

export interface Write {
  method: WriteMethod;
  path: string;
  body: unknown;
}

// origin is the screen the write was made on, where its row shows "Not saved" and "Retry".
export interface OutboxEntry extends Write {
  seq: number;
  origin: string;
}

export type Connection = "online" | "offline" | "syncing" | "signed_out";

export interface OutboxStatus {
  pending: readonly OutboxEntry[];
  failed: readonly OutboxEntry[];
  connection: Connection;
}

export interface OutboxOptions {
  dbName: string;
  // Rejects with an error carrying the HTTP status, or with anything else when the network failed.
  send: (write: Write, schema?: z.ZodType) => Promise<unknown>;
  // True once a fresh CSRF token is set; false while the session is gone.
  reauthenticate: () => Promise<boolean>;
  isOnline: () => boolean;
  origin: () => string;
}

export interface Outbox {
  ready: Promise<void>;
  enqueue(
    method: WriteMethod,
    path: string,
    body?: unknown,
    schema?: z.ZodType,
  ): Promise<unknown>;
  retry(seq: number): void;
  wake(): void;
  // A read got no answer, or a 401: says so, and asks the server until it knows who is signed in.
  lost(connection: "offline" | "signed_out"): void;
  subscribe(listener: (status: OutboxStatus) => void): () => void;
  getStatus(): OutboxStatus;
}

// The IndexedDB key is generated, so two open tabs never write over each other's entries.
type Stored = Omit<OutboxEntry, "seq"> & { key?: number; failed: boolean };

interface OutboxDB extends DBSchema {
  entries: { key: number; value: Stored };
}

// ADR-0007's waits after a network error, a 5xx answer or a session that is gone.
const backoffMs = [1000, 2000, 5000, 10_000, 30_000];

type Waiter = {
  resolve: (value: unknown) => void;
  reject: (error: unknown) => void;
  schema?: z.ZodType;
};

// Stores each workout write in IndexedDB before sending it, then sends strictly in order (ADR-0007).
// A refused write is kept as failed and every later write still goes, whatever its workout.
export function createOutbox(options: OutboxOptions): Outbox {
  const db = openDB<OutboxDB>(options.dbName, 1, {
    upgrade(d) {
      d.createObjectStore("entries", { keyPath: "key", autoIncrement: true });
    },
  });
  let status: OutboxStatus = {
    pending: [],
    failed: [],
    connection: options.isOnline() ? "online" : "offline",
  };
  const listeners = new Set<(status: OutboxStatus) => void>();
  // seq names an entry in this page; keys[seq] settles once IndexedDB holds it.
  let lastSeq = 0;
  const keys = new Map<number, Promise<number>>();
  const waiters = new Map<number, Waiter>();
  let attempt = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let running = false;
  let loaded = false;
  let unsure = false;
  let again = false;
  let lostAt = 0;
  // The entry whose refusal already brought a fresh token: a second refusal means signed out.
  let reauthenticated: number | null = null;

  function update(next: Partial<OutboxStatus>): void {
    status = { ...status, ...next };
    listeners.forEach((listener) => listener(status));
  }

  function remember(row: Stored): OutboxEntry {
    const seq = ++lastSeq;
    keys.set(seq, Promise.resolve(row.key!));
    return { ...queued(row), seq };
  }

  // Writes queued while the stored ones were read are newer, so they go after them.
  const ready = db
    .then((d) => d.getAll("entries"))
    .then((rows) => {
      update({
        pending: [
          ...rows.filter((r) => !r.failed).map(remember),
          ...status.pending,
        ],
        failed: rows.filter((r) => r.failed).map(remember),
      });
      loaded = true;
      kick();
    });

  // IndexedDB adds run one after another, after the stored entries are read.
  let chain: Promise<unknown> = ready;
  function store(write: Omit<Stored, "key">): Promise<number> {
    const added = chain.then(async () => (await db).add("entries", write));
    chain = added.catch(() => undefined);
    return added;
  }

  function later(): void {
    timer = setTimeout(
      () => void pump(),
      backoffMs[Math.min(attempt, backoffMs.length - 1)],
    );
    attempt++;
  }

  // A new write joins the queue without cutting short a wait the backoff started.
  function kick(): void {
    if (timer === undefined && !running) void pump();
  }

  // Nothing is sent before the stored writes are read, as they are older.
  async function pump(): Promise<void> {
    if (!loaded) return;
    if (running) {
      again = true;
      return;
    }
    running = true;
    clearTimeout(timer);
    timer = undefined;
    try {
      for (let entry = status.pending[0]; entry; entry = status.pending[0]) {
        if (!options.isOnline()) return update({ connection: "offline" });
        if (status.connection === "offline") update({ connection: "syncing" });
        if (!(await attemptSend(entry))) return;
      }
      if (!options.isOnline()) return update({ connection: "offline" });
      if (unsure && !(await signedIn())) return;
      unsure = false;
      update({ connection: "online" });
    } finally {
      running = false;
      if (again) {
        again = false;
        void pump();
      }
    }
  }

  // False when the queue has to wait before the next attempt.
  async function attemptSend(entry: OutboxEntry): Promise<boolean> {
    const { method, path, body } = entry;
    let result: unknown;
    try {
      await keys.get(entry.seq);
      result = await options.send(
        { method, path, body },
        waiters.get(entry.seq)?.schema,
      );
    } catch (error) {
      return refused(entry, error);
    }
    await settle(entry, result);
    return true;
  }

  async function refused(entry: OutboxEntry, error: unknown): Promise<boolean> {
    const answer = httpAnswer(error);
    if (!answer) {
      update({ connection: "offline" });
      later();
      return false;
    }
    const { status: code, errorCode } = answer;
    if (code === 401 || (code === 403 && errorCode === "csrf_failed")) {
      return reauthenticate(entry);
    }
    if (code === 404 && entry.method === "DELETE") {
      await settle(entry, undefined);
      return true;
    }
    if (code >= 500) {
      later();
      return false;
    }
    await fail(entry, error);
    return true;
  }

  // False when there is no session, or no answer; asked again after the backoff.
  async function signedIn(): Promise<boolean> {
    try {
      if (await options.reauthenticate()) return true;
      update({ connection: "signed_out" });
    } catch {
      update({ connection: "offline" });
    }
    later();
    return false;
  }

  async function reauthenticate(entry: OutboxEntry): Promise<boolean> {
    if (reauthenticated === entry.seq) {
      reauthenticated = null;
      update({ connection: "signed_out" });
      later();
      return false;
    }
    if (!(await signedIn())) return false;
    reauthenticated = entry.seq;
    return true;
  }

  // Sent: gone from IndexedDB with any failed write to the same path, which this one supersedes.
  async function settle(entry: OutboxEntry, result: unknown): Promise<void> {
    const superseded = status.failed.filter(
      (f) => f.method === entry.method && f.path === entry.path,
    );
    const gone = await Promise.all(
      [entry, ...superseded].map((e) => keys.get(e.seq)!),
    );
    const tx = (await db).transaction("entries", "readwrite");
    await Promise.all([...gone.map((key) => tx.store.delete(key)), tx.done]);
    attempt = 0;
    unsure = false;
    update({
      pending: status.pending.filter((e) => e.seq !== entry.seq),
      failed: status.failed.filter((f) => !superseded.includes(f)),
    });
    waiters.get(entry.seq)?.resolve(result);
    waiters.delete(entry.seq);
  }

  async function fail(entry: OutboxEntry, error: unknown): Promise<void> {
    const key = await keys.get(entry.seq)!;
    await (await db).put("entries", { ...queued(entry), key, failed: true });
    attempt = 0;
    update({
      pending: status.pending.filter((e) => e.seq !== entry.seq),
      failed: [...status.failed, entry],
    });
    waiters.get(entry.seq)?.reject(error);
    waiters.delete(entry.seq);
  }

  // The entry is listed at once, so the screen shows it waiting; it is sent once IndexedDB holds it.
  function queue(write: Omit<OutboxEntry, "seq">, waiter?: Waiter): void {
    const entry = { ...write, seq: ++lastSeq };
    if (waiter) waiters.set(entry.seq, waiter);
    keys.set(entry.seq, store({ ...write, failed: false }));
    // With nothing queued before it, only a failed read can be waiting, and a write does not.
    const first = status.pending.length === 0;
    update({ pending: [...status.pending, entry] });
    if (first) void pump();
    else kick();
  }

  return {
    ready,
    enqueue(method, path, body, schema) {
      return new Promise((resolve, reject) =>
        queue(
          { method, path, body, origin: options.origin() },
          { resolve, reject, schema },
        ),
      );
    },
    // A retried write goes after the writes already queued, under a new sequence number.
    retry(seq) {
      const entry = status.failed.find((f) => f.seq === seq);
      if (!entry) return;
      const key = keys.get(seq)!;
      keys.delete(seq);
      update({ failed: status.failed.filter((f) => f.seq !== seq) });
      queue(queued(entry));
      void key.then(async (k) => (await db).delete("entries", k));
    },
    wake() {
      void pump();
    },
    lost(connection) {
      unsure = true;
      if (status.connection === "online")
        update({ connection: options.isOnline() ? connection : "offline" });
      if (running || timer !== undefined) return;
      // A read that fails again and again, though the server answers, is tried ever less often.
      if (Date.now() - lostAt > 60_000) attempt = 0;
      lostAt = Date.now();
      later();
    },
    subscribe(listener) {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    getStatus: () => status,
  };
}

function queued({ method, path, body, origin }: Omit<OutboxEntry, "seq">) {
  return { method, path, body, origin };
}

// An answer from the server carries its HTTP status (client.ts's ApiError); a network failure does not.
function httpAnswer(
  error: unknown,
): { status: number; errorCode: unknown } | null {
  if (typeof error !== "object" || error === null || !("status" in error))
    return null;
  if (typeof error.status !== "number") return null;
  return {
    status: error.status,
    errorCode: "code" in error ? error.code : undefined,
  };
}
