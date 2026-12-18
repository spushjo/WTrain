import "@testing-library/jest-dom/vitest";
import { VueQueryPlugin } from "@tanstack/vue-query";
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
import type { ErrorEnvelope } from "@/shared/api";
import { i18n } from "@/shared/i18n";
import LoginPage from "./LoginPage.vue";

const server = setupServer();

function envelope(code: string): ErrorEnvelope {
  return {
    error: {
      code,
      message: "",
      message_key: `api.error.${code}`,
      fields: [],
      request_id: "",
    },
  };
}

async function renderLogin() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/login", name: "login", component: LoginPage },
      { path: "/", name: "today", component: { template: "<p>today</p>" } },
    ],
  });
  await router.push("/login");
  render(LoginPage, { global: { plugins: [i18n, router, VueQueryPlugin] } });
}

async function renderAndSubmit() {
  await renderLogin();
  const user = userEvent.setup();
  await user.type(screen.getByLabelText("Username"), "owner");
  await user.type(screen.getByLabelText("Password"), "not-the-password");
  await user.click(screen.getByRole("button", { name: "Log in" }));
}

describe("LoginPage", () => {
  beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
  afterEach(() => {
    cleanup();
    server.resetHandlers();
    vi.restoreAllMocks();
  });
  afterAll(() => server.close());

  it("shows the invalid credentials message and focuses it", async () => {
    server.use(
      http.post("*/api/v1/auth/login", () =>
        HttpResponse.json(envelope("invalid_credentials"), { status: 401 }),
      ),
    );
    await renderAndSubmit();
    const message = await screen.findByRole("alert");
    expect(message).toHaveTextContent(
      "That username and password don't match.",
    );
    expect(message, "focus must move to the form message").toHaveFocus();
    expect(
      message.compareDocumentPosition(screen.getByLabelText("Username")) &
        Node.DOCUMENT_POSITION_FOLLOWING,
      "the message sits above the fields",
    ).not.toBe(0);
  });

  it("names the wait in whole seconds when throttled", async () => {
    server.use(
      http.post("*/api/v1/auth/login", () =>
        HttpResponse.json(envelope("rate_limited"), {
          status: 429,
          headers: { "Retry-After": "600" },
        }),
      ),
    );
    await renderAndSubmit();
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Too many attempts. Try again in 600 seconds.",
    );
  });

  it("says it is offline when opened without signal", async () => {
    vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
    await renderLogin();
    expect(
      screen.getByRole("alert"),
      "a start offline without a kept Me lands here and must say why (05)",
    ).toHaveTextContent("You're offline. Connect to the internet to log in.");
  });
});
