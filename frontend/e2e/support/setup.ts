import { type APIRequestContext, expect } from "@playwright/test";
import type { Owner } from "./server";

// Every spec but first-run.spec.ts starts past setup (07, "Critical end-to-end journeys"). It runs in
// request's own cookie jar, so the browser stays signed out, and returns the owner's new credentials.
export async function completeSetup(
  request: APIRequestContext,
  owner: Owner,
): Promise<Owner> {
  const login = await request.post("api/v1/auth/login", { data: owner });
  expect(login.status(), "completeSetup: login").toBe(200);
  const headers = { "X-CSRF-Token": (await login.json()).csrf_token };
  const password = `${owner.password} of my own`;
  const changed = await request.put("api/v1/auth/password", {
    headers,
    data: { current_password: owner.password, new_password: password },
  });
  expect(changed.status(), "completeSetup: password change").toBe(204);
  const profile = await request.patch("api/v1/profile", {
    headers,
    data: { time_zone: "UTC", unit_system: "metric", setup_completed: true },
  });
  expect(profile.status(), "completeSetup: profile").toBe(200);
  return { username: owner.username, password };
}
