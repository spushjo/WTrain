// @vitest-environment jsdom
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import {
  afterAll,
  afterEach,
  beforeAll,
  describe,
  expect,
  it,
  vi,
} from "vitest";
import { ApiError, apiRequest, setCsrfToken } from "./client";
import { MeSchema } from "./generated/zod";
import type { ErrorEnvelope, Me } from "./generated/types";

const me: Me = {
  user: {
    id: "019a0f3c-8f2e-7b1a-9c3d-5e6f7a8b9c0d",
    username: "owner",
    time_zone: "UTC",
    unit_system: "metric",
    locale: "en-US",
    theme: "system",
    setup_completed_at: null,
  },
  csrf_token: "kq3Yt0b2V9xH1mR8sWcJ4nLpZa6dEuFgQiTo7yKhB5v",
  must_change_password: true,
  setup_completed: false,
};

const server = setupServer();

describe("apiRequest", () => {
  beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
  afterEach(() => server.resetHandlers());
  afterAll(() => server.close());

  it("sends the session's CSRF token on writes but not on reads", async () => {
    const seen: Record<string, string | null> = {};
    server.use(
      http.all("*/api/v1/auth/:action", ({ request, params }) => {
        seen[String(params.action)] = request.headers.get("X-CSRF-Token");
        return params.action === "me"
          ? HttpResponse.json(me)
          : new HttpResponse(null, { status: 204 });
      }),
    );
    setCsrfToken(me.csrf_token);
    await apiRequest("GET", "auth/me", { schema: MeSchema });
    await apiRequest("POST", "auth/logout");
    expect(seen, "X-CSRF-Token per request").toEqual({
      me: null,
      logout: me.csrf_token,
    });
  });

  it("turns the error envelope into an ApiError with the Retry-After seconds", async () => {
    const envelope: ErrorEnvelope = {
      error: {
        code: "rate_limited",
        message: "Too many failed logins; wait before trying again.",
        message_key: "api.error.rate_limited",
        fields: [],
        request_id: "",
      },
    };
    server.use(
      http.post("*/api/v1/auth/login", () =>
        HttpResponse.json(envelope, {
          status: 429,
          headers: { "Retry-After": "600" },
        }),
      ),
    );
    const error = await apiRequest("POST", "auth/login", {
      schema: MeSchema,
      body: { username: "owner", password: "x" },
    }).catch((e: unknown) => e);
    expect(error).toBeInstanceOf(ApiError);
    expect(error, "the envelope's code and the wait").toMatchObject({
      status: 429,
      code: "rate_limited",
      messageKey: "api.error.rate_limited",
      retryAfterSeconds: 600,
    });
  });

  it("reports a response that breaks its schema as internal", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    server.use(
      http.get("*/api/v1/auth/me", () =>
        HttpResponse.json({ ...me, csrf_token: 42 }),
      ),
    );
    const error = await apiRequest("GET", "auth/me", {
      schema: MeSchema,
    }).catch((e: unknown) => e);
    expect(error, "a Me without a string csrf_token").toMatchObject({
      code: "internal",
      messageKey: "api.error.internal",
    });
  });
});
