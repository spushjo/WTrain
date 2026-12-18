import { describe, expect, it } from "vitest";
import { appNavigation, cachedRead, cacheKey } from "./routes";

// The service worker is registered at the base path the server sets (06, "Request lifecycle").
const scope = "https://gym.example/k3d9x2qv/";
const at = (path: string) => new URL(path, scope);
const workout = "019a0f3e-0000-7000-8000-0000000000a1";
const exercise = "019a0f3e-0000-7000-8000-0000000000b2";

describe("cachedRead", () => {
  it("never caches API writes", () => {
    for (const method of ["PUT", "PATCH", "DELETE", "POST"])
      for (const path of [
        `api/v1/workouts/${workout}`,
        `api/v1/sets/${workout}`,
        `api/v1/workout-exercises/${workout}`,
        `api/v1/exercises/${exercise}`,
        "api/v1/profile",
      ])
        expect(
          cachedRead(method, at(path), scope),
          `${method} ${path} must reach the server, never a cached answer (ADR-0007)`,
        ).toBe(false);
  });

  it("caches the reads a relaunch mid-workout needs", () => {
    for (const path of [
      "api/v1/workouts/active",
      `api/v1/workouts/${workout}`,
      `api/v1/exercises/${exercise}`,
      `api/v1/exercises/${exercise}/prefill?as_of=2026-12-13T08%3A24%3A10.000Z`,
      "api/v1/profile",
      "api/v1/analytics/dashboard?as_of=2026-12-13T08%3A24%3A10.000Z",
    ])
      expect(
        cachedRead("GET", at(path), scope),
        `GET ${path} is on ADR-0007's cached list`,
      ).toBe(true);
  });

  it("leaves every other read to the network", () => {
    for (const path of [
      "api/v1/auth/me",
      "api/v1/exercises?archived=false",
      "api/v1/workouts?limit=20",
      `api/v1/workouts/${workout}/summary`,
      `api/v1/exercises/${exercise}/analytics`,
      "api/v1/auth/sessions",
      "healthz",
    ])
      expect(
        cachedRead("GET", at(path), scope),
        `GET ${path} is not on ADR-0007's cached list`,
      ).toBe(false);
  });

  it("matches only under its own base path", () => {
    expect(
      cachedRead("GET", new URL("/api/v1/workouts/active", scope), scope),
      "another installation on the same host is not this app's",
    ).toBe(false);
  });
});

describe("cacheKey", () => {
  it("keeps one answer per path, whatever as_of was asked", () => {
    const path = `api/v1/exercises/${exercise}/prefill`;
    expect(
      cacheKey(at(`${path}?as_of=2026-12-13T08%3A24%3A10.000Z`)),
      "a prefill asked at another instant must find the cached one (R3-17)",
    ).toBe(cacheKey(at(`${path}?as_of=2026-12-18T19%3A02%3A00.000Z`)));
    expect(cacheKey(at(path))).toBe(`${scope}${path}`);
  });
});

describe("appNavigation", () => {
  it("serves the shell for app routes but not for the API or the health check", () => {
    expect(appNavigation(at(`workouts/${workout}/log`), scope)).toBe(true);
    expect(appNavigation(at(""), scope)).toBe(true);
    expect(
      appNavigation(at("api/v1/openapi.json"), scope),
      "an API URL opened in the browser goes to the server",
    ).toBe(false);
    expect(appNavigation(at("healthz"), scope)).toBe(false);
  });
});
