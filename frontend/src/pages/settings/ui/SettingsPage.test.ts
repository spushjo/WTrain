import "@testing-library/jest-dom/vitest";
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { cleanup, render, screen } from "@testing-library/vue";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";
import type { Profile } from "@/shared/api";
import { i18n } from "@/shared/i18n";
import SettingsPage from "./SettingsPage.vue";

const server = setupServer();

const stored: Profile = {
  id: "019a0f3c-8f2e-7b1a-9c3d-5e6f7a8b9c0d",
  username: "owner",
  time_zone: "Europe/Istanbul",
  unit_system: "metric",
  locale: "en-US",
  theme: "system",
  setup_completed_at: "2026-12-13T08:20:00.000Z",
};

function renderSettings() {
  render(SettingsPage, {
    global: {
      plugins: [i18n, [VueQueryPlugin, { queryClient: new QueryClient() }]],
    },
  });
}

describe("SettingsPage", () => {
  beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
  afterEach(() => {
    cleanup();
    server.resetHandlers();
  });
  afterAll(() => server.close());

  it("saves Imperial as soon as it is picked and says so", async () => {
    let body: unknown;
    server.use(
      http.get("*/api/v1/profile", () => HttpResponse.json(stored)),
      http.patch("*/api/v1/profile", async ({ request }) => {
        body = await request.json();
        return HttpResponse.json({ ...stored, unit_system: "imperial" });
      }),
    );
    renderSettings();
    const user = userEvent.setup();
    await user.click(
      await screen.findByRole("radio", { name: "Imperial (lb)" }),
    );

    expect(await screen.findByRole("status")).toHaveTextContent("Saved.");
    expect(body, "only the changed field is sent").toEqual({
      unit_system: "imperial",
    });
    expect(screen.getByLabelText("Time zone")).toHaveValue("Europe/Istanbul");
  });

  it("puts the stored units back when the save fails", async () => {
    server.use(
      http.get("*/api/v1/profile", () => HttpResponse.json(stored)),
      http.patch("*/api/v1/profile", () =>
        HttpResponse.json(
          {
            error: {
              code: "internal",
              message: "",
              message_key: "api.error.internal",
              fields: [],
              request_id: "",
            },
          },
          { status: 500 },
        ),
      ),
    );
    renderSettings();
    const user = userEvent.setup();
    await user.click(
      await screen.findByRole("radio", { name: "Imperial (lb)" }),
    );

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Something went wrong on the server.",
    );
    expect(
      screen.getByRole("radio", { name: "Metric (kg)" }),
      "the control must show what is stored",
    ).toBeChecked();
  });
});
