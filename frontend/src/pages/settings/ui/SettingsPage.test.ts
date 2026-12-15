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

const serverError = () =>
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
  );

function renderSettings() {
  render(SettingsPage, {
    global: {
      plugins: [
        i18n,
        [
          VueQueryPlugin,
          {
            queryClient: new QueryClient({
              defaultOptions: { queries: { retry: false } },
            }),
          },
        ],
      ],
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

  it("switches to Light at once and stores it", async () => {
    let body: unknown;
    let answer!: () => void;
    const answered = new Promise<void>((resolve) => (answer = resolve));
    server.use(
      http.get("*/api/v1/profile", () =>
        HttpResponse.json({ ...stored, theme: "dark" }),
      ),
      http.patch("*/api/v1/profile", async ({ request }) => {
        body = await request.json();
        await answered;
        return HttpResponse.json({ ...stored, theme: "light" });
      }),
    );
    document.documentElement.dataset.theme = "dark";
    renderSettings();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("radio", { name: "Light" }));

    expect(
      document.documentElement.dataset.theme,
      "the page must switch before the server answers",
    ).toBe("light");
    answer();
    expect(await screen.findByRole("status")).toHaveTextContent("Saved.");
    expect(body, "only the theme is sent").toEqual({ theme: "light" });
  });

  it("puts the stored theme back when the save fails", async () => {
    server.use(
      http.get("*/api/v1/profile", () =>
        HttpResponse.json({ ...stored, theme: "dark" }),
      ),
      http.patch("*/api/v1/profile", serverError),
    );
    document.documentElement.dataset.theme = "dark";
    renderSettings();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("radio", { name: "Light" }));

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Something went wrong on the server.",
    );
    expect(document.documentElement.dataset.theme, "the stored theme").toBe(
      "dark",
    );
    expect(screen.getByRole("radio", { name: "Dark" })).toBeChecked();
  });

  it("shows why the profile failed to load and loads it again on Try again", async () => {
    let attempts = 0;
    server.use(
      http.get("*/api/v1/profile", () =>
        ++attempts === 1 ? serverError() : HttpResponse.json(stored),
      ),
    );
    renderSettings();
    const user = userEvent.setup();

    expect(
      await screen.findByText("Something went wrong on the server."),
      "the error state names the envelope's message",
    ).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Try again" }));
    expect(
      await screen.findByRole("radio", { name: "Metric (kg)" }),
      "Try again must load the profile",
    ).toBeChecked();
    expect(attempts).toBe(2);
  });
});
