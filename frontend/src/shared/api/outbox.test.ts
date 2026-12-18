import "fake-indexeddb/auto";
import { IDBFactory } from "fake-indexeddb";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { z } from "zod";
import { ApiError } from "./client";
import {
  type Connection,
  createOutbox,
  type Outbox,
  type OutboxOptions,
  type Write,
} from "./outbox";

// Each test gets an empty IndexedDB; two outboxes in one test share it, as two page loads do.
beforeEach(() => {
  globalThis.indexedDB = new IDBFactory();
});
afterEach(() => {
  vi.useRealTimers();
});

// fake-indexeddb runs its requests on setImmediate, so these rounds let every queued write land.
async function idle(): Promise<void> {
  for (let i = 0; i < 50; i++) await new Promise((r) => setImmediate(r));
}

type Answer = ApiError | "network" | { id: string };

// A server that answers each path from its script, then 200 with the path as id.
function serverWith(script: Record<string, Answer[]> = {}) {
  const sent: string[] = [];
  const send = vi.fn(async (write: Write): Promise<unknown> => {
    sent.push(`${write.method} ${write.path}`);
    const answer = script[write.path]?.shift();
    if (answer === "network") throw new TypeError("Failed to fetch");
    if (answer instanceof ApiError) throw answer;
    return answer ?? { id: write.path };
  });
  return { send, sent };
}

const badRequest = () =>
  new ApiError(400, "bad_request", "api.error.bad_request");

let network: { online: boolean };

function open(options: Partial<OutboxOptions> = {}): Outbox {
  return createOutbox({
    dbName: "wtrain-test",
    send: serverWith().send,
    reauthenticate: async () => true,
    isOnline: () => network.online,
    origin: () => "/workouts/w1/log",
    ...options,
  });
}

// Every connection state the outbox reports, in order, without repeats.
function connections(outbox: Outbox): Connection[] {
  const seen: Connection[] = [outbox.getStatus().connection];
  outbox.subscribe((s) => {
    if (seen.at(-1) !== s.connection) seen.push(s.connection);
  });
  return seen;
}

const paths = (entries: readonly { path: string }[]) =>
  entries.map((e) => e.path);

beforeEach(() => {
  network = { online: true };
});

describe("outbox", () => {
  it("replays in order and keeps failed writes", async () => {
    const server = serverWith({ "sets/b": [badRequest()] });
    network.online = false;
    const outbox = open({ send: server.send });
    const seen = connections(outbox);
    const first = outbox.enqueue("PUT", "workouts/a", { n: 1 });
    const refused = outbox.enqueue("PUT", "sets/b", { n: 2 });
    const later = outbox.enqueue("PUT", "workout-exercises/c", { n: 3 });
    refused.catch(() => undefined);
    await idle();
    expect(server.sent, "nothing is sent while the phone is offline").toEqual(
      [],
    );
    expect(paths(outbox.getStatus().pending)).toEqual([
      "workouts/a",
      "sets/b",
      "workout-exercises/c",
    ]);

    network.online = true;
    outbox.wake();
    await expect(first).resolves.toEqual({ id: "workouts/a" });
    await expect(refused, "the caller hears the refusal").rejects.toMatchObject(
      {
        status: 400,
      },
    );
    await expect(
      later,
      "a refused write does not hold back the writes after it (ADR-0007)",
    ).resolves.toEqual({ id: "workout-exercises/c" });
    expect(server.sent, "replayed once each, in the order logged").toEqual([
      "PUT workouts/a",
      "PUT sets/b",
      "PUT workout-exercises/c",
    ]);
    const status = outbox.getStatus();
    expect(status.pending, "nothing is left to send").toEqual([]);
    expect(
      status.failed.map((e) => [e.method, e.path, e.body, e.origin]),
      "only the refused write is kept, with the screen it was made on",
    ).toEqual([["PUT", "sets/b", { n: 2 }, "/workouts/w1/log"]]);
    expect(seen, "offline, then syncing while it replays, then online").toEqual(
      ["offline", "syncing", "online"],
    );
  });

  it("keeps queued writes across a new outbox instance", async () => {
    network.online = false;
    const before = open();
    void before.enqueue("PUT", "sets/a", { n: 1 });
    void before.enqueue("PUT", "sets/b", { n: 2 });
    void before.enqueue("PATCH", "workouts/w", { n: 3 });
    await idle();

    const server = serverWith();
    const reloaded = open({ send: server.send, isOnline: () => false });
    await reloaded.ready;
    expect(
      reloaded.getStatus().pending.map((e) => [e.method, e.path, e.body]),
      "a reload finds every queued write still pending, in its order",
    ).toEqual([
      ["PUT", "sets/a", { n: 1 }],
      ["PUT", "sets/b", { n: 2 }],
      ["PATCH", "workouts/w", { n: 3 }],
    ]);

    network.online = true;
    const online = open({ send: server.send });
    await online.ready;
    await idle();
    expect(server.sent, "and they replay when the network is back").toEqual([
      "PUT sets/a",
      "PUT sets/b",
      "PATCH workouts/w",
    ]);
    expect(online.getStatus().pending).toEqual([]);
    const after = open({ isOnline: () => false });
    await after.ready;
    expect(
      after.getStatus().pending,
      "a replayed write is gone from IndexedDB, so it is never sent twice",
    ).toEqual([]);
  });

  it("lists a write as pending the moment it is queued", async () => {
    network.online = false;
    const outbox = open();
    await outbox.ready;
    void outbox.enqueue("PUT", "sets/a", { n: 1 });
    expect(
      paths(outbox.getStatus().pending),
      "the set row reads Waiting to sync at once, not after IndexedDB answers",
    ).toEqual(["sets/a"]);
  });

  it("stores a write queued before the stored ones are read after them", async () => {
    network.online = false;
    const before = open();
    void before.enqueue("PUT", "sets/a", { n: 1 });
    await idle();
    const server = serverWith();
    network.online = true;
    const reloaded = open({ send: server.send });
    void reloaded.enqueue("PUT", "sets/b", { n: 2 });
    await idle();
    expect(server.sent, "the older stored write goes first").toEqual([
      "PUT sets/a",
      "PUT sets/b",
    ]);
  });

  it("parses the response with the caller's schema", async () => {
    const server = serverWith();
    const outbox = open({ send: server.send });
    const schema = z.object({ id: z.string() });
    await expect(
      outbox.enqueue("PUT", "sets/a", { n: 1 }, schema),
    ).resolves.toEqual({ id: "sets/a" });
    expect(
      server.send.mock.calls[0],
      "client.ts parses the answer with the schema",
    ).toEqual([{ method: "PUT", path: "sets/a", body: { n: 1 } }, schema]);
  });

  it("waits 1, 2, 5, 10 and 30 s between attempts, and at once when woken", async () => {
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
    const server = serverWith({
      "sets/a": Array<Answer>(7).fill("network"),
    });
    const outbox = open({ send: server.send });
    const seen = connections(outbox);
    const saved = outbox.enqueue("PUT", "sets/a", { n: 1 });
    await idle();
    expect(server.sent).toHaveLength(1);
    for (const [wait, attempts] of [
      [1000, 2],
      [2000, 3],
      [5000, 4],
      [10_000, 5],
      [30_000, 6],
      [30_000, 7],
    ] as const) {
      await vi.advanceTimersByTimeAsync(wait - 1);
      await idle();
      expect(server.sent, `no attempt before ${wait} ms`).toHaveLength(
        attempts - 1,
      );
      await vi.advanceTimersByTimeAsync(1);
      await idle();
      expect(server.sent, `attempt ${attempts} after ${wait} ms`).toHaveLength(
        attempts,
      );
    }
    outbox.wake();
    await expect(saved, "the online event sends at once").resolves.toEqual({
      id: "sets/a",
    });
    expect(server.sent).toHaveLength(8);
    expect(seen, "each attempt after a network error replays").toEqual([
      "online",
      "offline",
      ...Array<Connection[]>(6).fill(["syncing", "offline"]).flat(),
      "syncing",
      "online",
    ]);
  });

  it("never shows syncing for an ordinary online write (R3-10)", async () => {
    const outbox = open();
    const seen = connections(outbox);
    await outbox.enqueue("PUT", "sets/a", { n: 1 });
    await outbox.enqueue("PUT", "sets/b", { n: 2 });
    expect(seen).toEqual(["online"]);
  });

  it("retries a 5xx answer and keeps the order", async () => {
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
    const unavailable = new ApiError(
      503,
      "unavailable",
      "api.error.unavailable",
    );
    const server = serverWith({ "sets/a": [unavailable] });
    const outbox = open({ send: server.send });
    const a = outbox.enqueue("PUT", "sets/a", { n: 1 });
    const b = outbox.enqueue("PUT", "sets/b", { n: 2 });
    await idle();
    expect(server.sent, "the server's own failure holds the queue").toEqual([
      "PUT sets/a",
    ]);
    await vi.advanceTimersByTimeAsync(1000);
    await expect(a).resolves.toEqual({ id: "sets/a" });
    await expect(b).resolves.toEqual({ id: "sets/b" });
    expect(server.sent).toEqual(["PUT sets/a", "PUT sets/a", "PUT sets/b"]);
    expect(outbox.getStatus().failed).toEqual([]);
  });

  it("counts a replayed DELETE answered 404 as done", async () => {
    const gone = () => new ApiError(404, "not_found", "api.error.not_found");
    const server = serverWith({ "sets/a": [gone()], "sets/b": [gone()] });
    const outbox = open({ send: server.send });
    await expect(outbox.enqueue("DELETE", "sets/a")).resolves.toBeUndefined();
    await expect(
      outbox.enqueue("PUT", "sets/b", { n: 1 }),
      "a PUT answered 404 is refused (I-11)",
    ).rejects.toMatchObject({ status: 404 });
    expect(paths(outbox.getStatus().failed)).toEqual(["sets/b"]);
  });

  it("pauses on 401, takes a fresh CSRF token and resumes", async () => {
    const unauthorized = new ApiError(
      401,
      "unauthenticated",
      "api.error.unauthenticated",
    );
    const csrf = new ApiError(403, "csrf_failed", "api.error.csrf_failed");
    const server = serverWith({ "sets/a": [unauthorized], "sets/b": [csrf] });
    const reauthenticate = vi.fn(async () => true);
    const outbox = open({ send: server.send, reauthenticate });
    const a = outbox.enqueue("PUT", "sets/a", { n: 1 });
    const b = outbox.enqueue("PUT", "sets/b", { n: 2 });
    await expect(a).resolves.toEqual({ id: "sets/a" });
    await expect(b).resolves.toEqual({ id: "sets/b" });
    expect(reauthenticate, "one fresh token per refusal").toHaveBeenCalledTimes(
      2,
    );
    expect(server.sent).toEqual([
      "PUT sets/a",
      "PUT sets/a",
      "PUT sets/b",
      "PUT sets/b",
    ]);
    expect(outbox.getStatus().failed).toEqual([]);
  });

  it("keeps every entry and asks to log in when still signed out", async () => {
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
    const unauthorized = () =>
      new ApiError(401, "unauthenticated", "api.error.unauthenticated");
    const server = serverWith({ "sets/a": [unauthorized(), unauthorized()] });
    let signedIn = false;
    const outbox = open({
      send: server.send,
      reauthenticate: async () => signedIn,
    });
    const a = outbox.enqueue("PUT", "sets/a", { n: 1 });
    void outbox.enqueue("PUT", "sets/b", { n: 2 });
    await idle();
    expect(outbox.getStatus().connection).toBe("signed_out");
    expect(paths(outbox.getStatus().pending), "nothing is lost").toEqual([
      "sets/a",
      "sets/b",
    ]);
    expect(outbox.getStatus().failed).toEqual([]);

    signedIn = true;
    await vi.advanceTimersByTimeAsync(1000);
    await expect(a).resolves.toEqual({ id: "sets/a" });
    await idle();
    expect(outbox.getStatus().pending).toEqual([]);
    expect(outbox.getStatus().connection).toBe("online");
  });

  it("sends a failed write again on retry, after the writes already queued", async () => {
    const server = serverWith({ "sets/a": [badRequest()] });
    const outbox = open({ send: server.send });
    await outbox.enqueue("PUT", "sets/a", { n: 1 }).catch(() => undefined);
    const [failed] = outbox.getStatus().failed;
    network.online = false;
    void outbox.enqueue("PUT", "sets/b", { n: 2 });
    outbox.retry(failed!.seq);
    await idle();
    expect(paths(outbox.getStatus().pending)).toEqual(["sets/b", "sets/a"]);
    expect(outbox.getStatus().failed).toEqual([]);
    network.online = true;
    outbox.wake();
    await idle();
    expect(server.sent).toEqual(["PUT sets/a", "PUT sets/b", "PUT sets/a"]);
    expect(outbox.getStatus().pending).toEqual([]);
    const reloaded = open({ isOnline: () => false });
    await reloaded.ready;
    expect(reloaded.getStatus().failed, "the retry is stored too").toEqual([]);
  });

  it("drops a failed write once a later write to the same path is saved", async () => {
    const server = serverWith({ "sets/a": [badRequest()] });
    const outbox = open({ send: server.send });
    await outbox.enqueue("PUT", "sets/a", { n: 0 }).catch(() => undefined);
    expect(paths(outbox.getStatus().failed)).toEqual(["sets/a"]);
    await outbox.enqueue("PUT", "sets/a", { n: 1 });
    expect(
      outbox.getStatus().failed,
      "the corrected set is saved, so nothing is shown as not saved",
    ).toEqual([]);
    const reloaded = open({ isOnline: () => false });
    await reloaded.ready;
    expect(reloaded.getStatus().failed).toEqual([]);
  });
});
