import "@testing-library/jest-dom/vitest";
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { cleanup, render, screen, within } from "@testing-library/vue";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";
import { createMemoryHistory, createRouter } from "vue-router";
import type {
  ApiToken,
  AuthSession,
  CreatedToken,
  ErrorEnvelope,
  Profile,
} from "@/shared/api";
import { i18n } from "@/shared/i18n";
import SecurityPage from "./SecurityPage.vue";

const server = setupServer();

const profile: Profile = {
  id: "019a0f3c-8f2e-7b1a-9c3d-5e6f7a8b9c0d",
  username: "owner",
  time_zone: "Europe/Istanbul",
  unit_system: "metric",
  locale: "en-US",
  theme: "system",
  setup_completed_at: "2026-12-13T08:20:00.000Z",
};

const sessions: AuthSession[] = [
  {
    id: "019a0f3d-0000-7000-8000-000000000002",
    created_at: "2026-12-12T08:00:00.000Z",
    last_seen_at: "2026-12-13T09:00:00.000Z",
    expires_at: "2027-01-12T09:00:00.000Z",
    user_agent: "Mozilla/5.0 (iPhone)",
    current: false,
  },
  {
    id: "019a0f3d-0000-7000-8000-000000000001",
    created_at: "2026-12-13T08:20:00.000Z",
    last_seen_at: "2026-12-13T08:20:00.000Z",
    expires_at: "2027-01-12T08:20:00.000Z",
    user_agent: "Mozilla/5.0 (X11; Linux)",
    current: true,
  },
];

const plaintext = "wtr_a1b2c3d4kq3Yt0b2V9xH1mR8sWcJ4nLpZa6dEuFgQiT";
const created: ApiToken = {
  id: "019a0f3e-0000-7000-8000-000000000001",
  name: "export-script",
  token_prefix: "a1b2c3d4",
  scopes: ["read"],
  expires_at: null,
  last_used_at: null,
  created_at: "2026-12-13T08:20:00.000Z",
  revoked_at: null,
};

function envelope(code: string, fields: ErrorEnvelope["error"]["fields"]) {
  return {
    error: {
      code,
      message: "",
      message_key: `api.error.${code}`,
      fields,
      request_id: "",
    },
  } satisfies ErrorEnvelope;
}

// The server as F-010 specifies it, holding the tokens created through it.
function serve(tokens: ApiToken[] = []) {
  const posted: unknown[] = [];
  server.use(
    http.get("*/api/v1/profile", () => HttpResponse.json(profile)),
    http.get("*/api/v1/auth/sessions", () =>
      HttpResponse.json({ items: sessions }),
    ),
    http.get("*/api/v1/tokens", () => HttpResponse.json({ items: tokens })),
    http.post("*/api/v1/tokens", async ({ request }) => {
      posted.push(await request.json());
      tokens.unshift(created);
      const body: CreatedToken = { api_token: created, token: plaintext };
      return HttpResponse.json(body, { status: 201 });
    }),
  );
  return posted;
}

async function renderSecurity() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/settings/security", name: "security", component: SecurityPage },
      {
        path: "/login",
        name: "login",
        component: { template: "<p>login</p>" },
      },
    ],
  });
  await router.push("/settings/security");
  return render(SecurityPage, {
    global: {
      plugins: [
        i18n,
        router,
        [VueQueryPlugin, { queryClient: new QueryClient() }],
      ],
    },
  });
}

describe("SecurityPage", () => {
  beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
  afterEach(() => {
    cleanup();
    server.resetHandlers();
  });
  afterAll(() => server.close());

  it("shows a created token once", async () => {
    const posted = serve();
    const { unmount } = await renderSecurity();
    const user = userEvent.setup();
    await user.type(await screen.findByLabelText("Name"), "export-script");
    await user.click(screen.getByRole("checkbox", { name: /^Read/ }));
    await user.click(screen.getByRole("button", { name: "Create token" }));

    const field = await screen.findByRole("textbox", { name: "New token" });
    expect(field, "the plaintext in a read-only field").toHaveValue(plaintext);
    expect(field).toHaveAttribute("readonly");
    expect(field).toHaveAccessibleDescription(
      "Copy it now. You won't see it again.",
    );
    expect(posted, "the request").toEqual([
      { name: "export-script", scopes: ["read"], expires_at: null },
    ]);

    await user.click(screen.getByRole("button", { name: "Copy" }));
    expect(await navigator.clipboard.readText()).toBe(plaintext);
    expect(screen.getByRole("button", { name: "Copied" })).toBeVisible();

    const list = await screen.findByRole("list", { name: "API tokens" });
    expect(
      await within(list).findByText("wtr_a1b2c3d4…"),
      "the list shows only the prefix",
    ).toBeVisible();
    expect(within(list).queryByText(new RegExp(plaintext))).toBeNull();

    unmount();
    serve([created]);
    await renderSecurity();
    expect(
      await screen.findByText("wtr_a1b2c3d4…"),
      "the token is still listed after reopening",
    ).toBeVisible();
    expect(
      screen.queryByRole("textbox", { name: "New token" }),
      "the plaintext must not come back",
    ).toBeNull();
  });

  it("shows a taken name on the name field", async () => {
    serve();
    server.use(
      http.post("*/api/v1/tokens", () =>
        HttpResponse.json(
          envelope("conflict", [
            { field: "name", code: "not_unique", params: {} },
          ]),
          { status: 409 },
        ),
      ),
    );
    await renderSecurity();
    const user = userEvent.setup();
    await user.type(await screen.findByLabelText("Name"), "export-script");
    await user.click(screen.getByRole("checkbox", { name: /^Read/ }));
    await user.click(screen.getByRole("button", { name: "Create token" }));

    expect(await screen.findByLabelText("Name")).toHaveAccessibleDescription(
      "This is already in use.",
    );
    expect(screen.queryByRole("textbox", { name: "New token" })).toBeNull();
  });

  it("asks for a scope before sending", async () => {
    const posted = serve();
    await renderSecurity();
    const user = userEvent.setup();
    await user.type(await screen.findByLabelText("Name"), "export-script");
    await user.click(screen.getByRole("button", { name: "Create token" }));

    expect(
      await screen.findByRole("group", { name: "Scopes" }),
    ).toHaveAccessibleDescription("This is required.");
    expect(posted, "nothing is sent without a scope").toEqual([]);
  });

  it("lists this device first and logs out another session", async () => {
    serve();
    let deleted = "";
    server.use(
      http.delete("*/api/v1/auth/sessions/:id", ({ params }) => {
        deleted = String(params.id);
        return new HttpResponse(null, { status: 204 });
      }),
    );
    await renderSecurity();
    const list = await screen.findByRole("list", { name: "Sessions" });
    const rows = await within(list).findAllByRole("listitem");
    expect(rows[0], "this device first").toHaveTextContent("This device");
    expect(rows[0]).toHaveTextContent("Mozilla/5.0 (X11; Linux)");
    expect(rows[1]).toHaveTextContent("Mozilla/5.0 (iPhone)");
    expect(rows[1], "last seen in the profile zone").toHaveTextContent(
      "Last seen Dec 13, 12:00 PM",
    );

    const user = userEvent.setup();
    await user.click(within(rows[1]).getByRole("button", { name: "Log out" }));
    await expect.poll(() => deleted).toBe(sessions[0].id);
  });

  it("logs out this device and forgets the owner kept for offline starts", async () => {
    serve();
    server.use(
      http.post(
        "*/api/v1/auth/logout",
        () => new HttpResponse(null, { status: 204 }),
      ),
    );
    localStorage.setItem("wtrain.me", JSON.stringify({ user: profile }));
    await renderSecurity();
    const list = await screen.findByRole("list", { name: "Sessions" });
    const [thisDevice] = await within(list).findAllByRole("listitem");

    const user = userEvent.setup();
    await user.click(
      within(thisDevice!).getByRole("button", { name: "Log out" }),
    );
    await expect
      .poll(() => localStorage.getItem("wtrain.me"), {
        message: "a logged-out device must not open the app offline (05)",
      })
      .toBeNull();
  });

  it("revokes a token and shows it as revoked", async () => {
    const tokens = [{ ...created }];
    serve(tokens);
    let deleted = "";
    server.use(
      http.delete("*/api/v1/tokens/:id", ({ params }) => {
        deleted = String(params.id);
        tokens[0] = { ...created, revoked_at: "2026-12-13T09:00:00.000Z" };
        return new HttpResponse(null, { status: 204 });
      }),
    );
    await renderSecurity();
    const list = await screen.findByRole("list", { name: "API tokens" });
    const user = userEvent.setup();
    await user.click(
      await within(list).findByRole("button", { name: "Revoke" }),
    );

    expect(await within(list).findByText("Revoked")).toBeVisible();
    expect(deleted).toBe(created.id);
    expect(within(list).queryByRole("button", { name: "Revoke" })).toBeNull();
  });
});
