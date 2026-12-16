import { createPinia, setActivePinia } from "pinia";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { apiRequest } from "./client";
import { enqueue, useOutboxStatus } from "./outbox";

// client.ts reads the page's base URL, which a Node test has not got.
vi.mock("./client", () => ({ apiRequest: vi.fn() }));

// Each request stays in flight until the test settles it.
type Flight = {
  path: string;
  resolve: (v: unknown) => void;
  reject: (e: unknown) => void;
};
let flights: Flight[];

beforeEach(() => {
  setActivePinia(createPinia());
  flights = [];
  vi.mocked(apiRequest).mockImplementation(
    (_method: string, path: string) =>
      new Promise((resolve, reject) =>
        flights.push({ path, resolve, reject }),
      ) as never,
  );
});

const settled = () => new Promise((r) => setTimeout(r, 0));

describe("outbox", () => {
  it("sends queued writes one at a time in order", async () => {
    const first = enqueue("PUT", "workouts/a", { n: 1 });
    const second = enqueue("PUT", "workout-exercises/b", { n: 2 });
    const third = enqueue("DELETE", "workout-exercises/c");
    await settled();
    expect(
      flights.map((f) => f.path),
      "a write leaves only after the one before it is answered",
    ).toEqual(["workouts/a"]);
    expect(useOutboxStatus().pending.map((e) => e.path)).toEqual([
      "workouts/a",
      "workout-exercises/b",
      "workout-exercises/c",
    ]);

    flights[0]!.resolve({ id: "a" });
    await expect(first, "each caller gets its own response").resolves.toEqual({
      id: "a",
    });
    await settled();
    expect(flights.map((f) => f.path)).toEqual([
      "workouts/a",
      "workout-exercises/b",
    ]);
    flights[1]!.resolve({ id: "b" });
    await expect(second).resolves.toEqual({ id: "b" });
    await settled();
    flights[2]!.resolve(undefined);
    await expect(third).resolves.toBeUndefined();

    expect(
      vi
        .mocked(apiRequest)
        .mock.calls.map(([method, path, options]) => [
          method,
          path,
          options?.body,
        ]),
      "every write goes through client.ts with its method and body",
    ).toEqual([
      ["PUT", "workouts/a", { n: 1 }],
      ["PUT", "workout-exercises/b", { n: 2 }],
      ["DELETE", "workout-exercises/c", undefined],
    ]);
    expect(useOutboxStatus().pending, "nothing is left to send").toEqual([]);
  });

  it("keeps a failed write listed with its error and sends the next", async () => {
    const refused = new Error("404 not_found");
    const failed = enqueue("PUT", "workout-exercises/b", { n: 2 });
    const next = enqueue("PUT", "workouts/c", { n: 3 });
    await settled();
    flights[0]!.reject(refused);
    await expect(failed).rejects.toBe(refused);
    await settled();
    expect(
      flights.map((f) => f.path),
      "a refused write does not hold back the ones after it (ADR-0007)",
    ).toEqual(["workout-exercises/b", "workouts/c"]);
    flights[1]!.resolve({ id: "c" });
    await expect(next).resolves.toEqual({ id: "c" });

    const status = useOutboxStatus();
    expect(status.pending).toEqual([]);
    expect(
      status.failed.map((e) => [e.method, e.path, e.error]),
      "the owner can see which write was not saved and why",
    ).toEqual([["PUT", "workout-exercises/b", refused]]);
  });
});
