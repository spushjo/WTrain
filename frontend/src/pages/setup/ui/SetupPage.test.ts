import "@testing-library/jest-dom/vitest";
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { cleanup, render, screen } from "@testing-library/vue";
import userEvent from "@testing-library/user-event";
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
import { createMemoryHistory, createRouter } from "vue-router";
import { type Me, type Profile, queryKeys } from "@/shared/api";
import { i18n } from "@/shared/i18n";
import SetupPage from "./SetupPage.vue";

const server = setupServer();

const owner: Profile = {
  id: "019a0f3c-8f2e-7b1a-9c3d-5e6f7a8b9c0d",
  username: "owner",
  time_zone: "UTC",
  unit_system: "metric",
  locale: "en-US",
  theme: "system",
  setup_completed_at: null,
};

async function renderSetup(mustChangePassword: boolean) {
  const queryClient = new QueryClient();
  const me: Me = {
    user: owner,
    csrf_token: "kq3Yt0b2V9xH1mR8sWcJ4nLpZa6dEuFgQiTo7yKhB5v",
    must_change_password: mustChangePassword,
    setup_completed: false,
  };
  queryClient.setQueryData(queryKeys.me, me);
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/setup", name: "setup", component: SetupPage },
      { path: "/", name: "today", component: { template: "<p>today</p>" } },
    ],
  });
  await router.push("/setup");
  render(SetupPage, {
    global: { plugins: [i18n, router, [VueQueryPlugin, { queryClient }]] },
  });
  return router;
}

describe("SetupPage", () => {
  beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
  afterEach(() => {
    cleanup();
    server.resetHandlers();
    vi.restoreAllMocks();
  });
  afterAll(() => server.close());

  it("asks for a new password first, then moves to zone and units", async () => {
    server.use(
      http.put(
        "*/api/v1/auth/password",
        () => new HttpResponse(null, { status: 204 }),
      ),
    );
    await renderSetup(true);
    expect(
      screen.getByRole("heading", {
        level: 1,
        name: "Choose your own password",
      }),
    ).toBeVisible();
    expect(screen.getByText("Step 1 of 2")).toBeVisible();

    const user = userEvent.setup();
    await user.type(
      screen.getByLabelText("Current password"),
      "7kQm2xPw9rTn4vBz6hJc",
    );
    await user.type(
      screen.getByLabelText("New password"),
      "a long sentence of my own",
    );
    await user.type(
      screen.getByLabelText("Confirm new password"),
      "a long sentence of my own",
    );
    await user.click(screen.getByRole("button", { name: "Continue" }));

    const title = await screen.findByRole("heading", {
      level: 1,
      name: "Where and how you train",
    });
    expect(screen.getByText("Step 2 of 2")).toBeVisible();
    expect(title, "focus must follow the step to its title").toHaveFocus();
  });

  it("skips the password step once it is done, and finishing sends zone, units and setup_completed", async () => {
    const browser = Intl.DateTimeFormat().resolvedOptions();
    vi.spyOn(Intl.DateTimeFormat.prototype, "resolvedOptions").mockReturnValue({
      ...browser,
      timeZone: "America/Chicago",
    });
    let body: unknown;
    server.use(
      http.patch("*/api/v1/profile", async ({ request }) => {
        body = await request.json();
        return HttpResponse.json({
          ...owner,
          time_zone: "America/Chicago",
          unit_system: "imperial",
          setup_completed_at: "2026-12-13T08:20:00.000Z",
        });
      }),
    );
    const router = await renderSetup(false);
    expect(
      screen.getByRole("heading", {
        level: 1,
        name: "Where and how you train",
      }),
    ).toBeVisible();
    expect(
      screen.getByLabelText("Time zone"),
      "the zone must be preselected from the browser",
    ).toHaveValue("America/Chicago");

    const user = userEvent.setup();
    await user.click(screen.getByRole("radio", { name: "Imperial (lb)" }));
    await user.click(
      screen.getByRole("button", { name: "Start using WTrain" }),
    );

    await expect.poll(() => router.currentRoute.value.name).toBe("today");
    expect(body).toEqual({
      time_zone: "America/Chicago",
      unit_system: "imperial",
      setup_completed: true,
    });
  });
});
