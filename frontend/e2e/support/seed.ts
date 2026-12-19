import { readFileSync } from "node:fs";
import { expect, type Page } from "@playwright/test";
import type { Owner } from "./server";

const repo = new URL("../../../", import.meta.url);

export interface HistorySet {
  id: string;
  [field: string]: unknown;
}

export interface History {
  profile: { time_zone: string; unit_system: string };
  exercises: Array<{ key: string; name: string; [field: string]: unknown }>;
  workouts: Array<{
    id: string;
    exercises: Array<{
      id: string;
      exercise: string;
      sets: HistorySet[];
      [field: string]: unknown;
    }>;
    [field: string]: unknown;
  }>;
}

// tests/testdata/history/history.json and the as-of instant of reference.json (07, "Fixtures").
export const history: History = JSON.parse(
  readFileSync(new URL("tests/testdata/history/history.json", repo), "utf8"),
);
const reference = JSON.parse(
  readFileSync(
    new URL("tools/reference/expected/reference.json", repo),
    "utf8",
  ),
);
export const asOf: string = reference.analytics.dashboard.as_of;
// NS-1 and NS-2 as of then: what Today suggests and the Log screen prefills.
export const nextSession: {
  total: number;
  last_value: number;
  per_set: number[];
} = reference.analytics.next_session;
// NS-2's target for one fixture exercise as of then, by its key: what its prefill plans.
export function nextTarget(key: string): { total: number; per_set: number[] } {
  return reference.analytics.exercises[key].next_target;
}

// Logs the browser in as the owner and writes the fixture through the API as the app would:
// the profile zone, POST each exercise, then the PUTs of every workout, workout exercise and set.
// The browser clock is pinned to the reference's as-of instant, so the screens show its numbers.
export async function seedHistory(
  page: Page,
  owner: Owner,
): Promise<Record<string, string>> {
  const api = page.request;
  const login = await api.post("api/v1/auth/login", { data: owner });
  expect(login.status(), "seedHistory: log in").toBe(200);
  const headers = { "X-CSRF-Token": (await login.json()).csrf_token };
  const send = async (
    method: "post" | "put" | "patch",
    path: string,
    data: object,
    want: number,
  ) => {
    const res = await api[method](`api/v1/${path}`, { headers, data });
    expect(
      res.status(),
      `seedHistory: ${method.toUpperCase()} ${path}: ${await res.text()}`,
    ).toBe(want);
    return res.json();
  };

  await send("patch", "profile", history.profile, 200);
  const ids: Record<string, string> = {};
  for (const { key, ...exercise } of history.exercises)
    ids[key] = (await send("post", "exercises", exercise, 201)).id;
  for (const { id, exercises, ...workout } of history.workouts) {
    await send("put", `workouts/${id}`, workout, 201);
    for (const { id: entryId, exercise, sets, ...entry } of exercises) {
      await send(
        "put",
        `workout-exercises/${entryId}`,
        { ...entry, exercise_id: ids[exercise] },
        201,
      );
      for (const { id: setId, ...set } of sets)
        await send("put", `sets/${setId}`, set, 201);
    }
  }
  await page.clock.install({ time: new Date(asOf) });
  return ids;
}
