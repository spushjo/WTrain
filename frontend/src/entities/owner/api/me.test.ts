// @vitest-environment jsdom
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import {
  afterAll,
  afterEach,
  beforeAll,
  beforeEach,
  describe,
  expect,
  it,
} from "vitest";
import type { Me } from "@/shared/api";
import { forgetMe, meQuery } from "./me";

const me: Me = {
  user: {
    id: "019a0f3c-8f2e-7b1a-9c3d-5e6f7a8b9c0d",
    username: "owner",
    time_zone: "Europe/Istanbul",
    unit_system: "metric",
    locale: "en-US",
    theme: "system",
    setup_completed_at: "2026-12-13T08:00:00.000Z",
  },
  csrf_token: "kq3Yt0b2V9xH1mR8sWcJ4nLpZa6dEuFgQiTo7yKhB5v",
  must_change_password: false,
  setup_completed: true,
};

const server = setupServer();
const answer = (response: () => Response) =>
  server.use(http.get("*/api/v1/auth/me", response));

// 05, "Information architecture": each Me is kept as wtrain.me for a start without signal.
describe("meQuery", () => {
  beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
  beforeEach(() => localStorage.clear());
  afterEach(() => server.resetHandlers());
  afterAll(() => server.close());

  it("answers offline with the last Me it was given", async () => {
    answer(() => HttpResponse.json(me));
    expect(await meQuery.queryFn()).toEqual(me);

    answer(() => HttpResponse.error());
    expect(
      await meQuery.queryFn(),
      "a reload without signal opens the app as the owner last seen",
    ).toEqual(me);
  });

  it("forgets the copy when the session has ended", async () => {
    answer(() => HttpResponse.json(me));
    await meQuery.queryFn();
    answer(() =>
      HttpResponse.json(
        {
          error: {
            code: "unauthenticated",
            message: "",
            message_key: "api.error.unauthenticated",
            fields: [],
            request_id: "",
          },
        },
        { status: 401 },
      ),
    );
    expect(await meQuery.queryFn()).toBeNull();

    answer(() => HttpResponse.error());
    await expect(
      meQuery.queryFn(),
      "after a 401 an offline start must not open the app",
    ).rejects.toThrow(TypeError);
  });

  it("forgets the copy on logout", async () => {
    answer(() => HttpResponse.json(me));
    await meQuery.queryFn();
    forgetMe();

    answer(() => HttpResponse.error());
    await expect(
      meQuery.queryFn(),
      "after logout an offline start must not open the app",
    ).rejects.toThrow(TypeError);
  });
});
