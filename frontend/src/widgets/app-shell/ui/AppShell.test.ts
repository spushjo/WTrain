import "@testing-library/jest-dom/vitest";
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { cleanup, render, screen, waitFor } from "@testing-library/vue";
import { createPinia } from "pinia";
import { afterEach, describe, expect, it, vi } from "vitest";
import { defineComponent, h } from "vue";
import { createMemoryHistory, createRouter } from "vue-router";
import { i18n } from "@/shared/i18n";
import AppShell from "./AppShell.vue";

function page(title: string) {
  return defineComponent({ render: () => h("h1", title) });
}

async function renderShell(path: string) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/", name: "today", component: page("Today") },
      { path: "/login", name: "login", component: page("Log in to WTrain") },
      { path: "/history", name: "history", component: page("History") },
      { path: "/exercises", name: "exercises", component: page("Exercises") },
      { path: "/settings", name: "settings", component: page("Settings") },
      {
        path: "/settings/security",
        name: "security",
        component: page("Security"),
      },
    ],
  });
  await router.push(path);
  await router.isReady();
  const { container } = render(AppShell, {
    global: {
      plugins: [
        i18n,
        router,
        createPinia(),
        [VueQueryPlugin, { queryClient: new QueryClient() }],
      ],
    },
  });
  return { router, container };
}

describe("AppShell", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("shows the sync banner on signed-in screens but not on login", async () => {
    vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
    const offline = /^Offline — /;
    const { router } = await renderShell("/");
    expect(
      await screen.findByText(offline),
      "offline on a signed-in screen (05, Log session)",
    ).toBeVisible();

    await router.push("/login");
    await screen.findByRole("heading", { name: "Log in to WTrain" });
    expect(
      screen.queryByText(offline),
      "the login screen has no sets to keep and says offline itself",
    ).not.toBeInTheDocument();
  });

  it("moves focus to the h1 on route change", async () => {
    const { router, container } = await renderShell("/");
    await router.push("/history");

    const heading = screen.getByRole("heading", { level: 1, name: "History" });
    await waitFor(() =>
      expect(heading, "focus must land on the new page's h1").toHaveFocus(),
    );
    await waitFor(() =>
      expect(
        container.querySelector('[aria-live="polite"]'),
        "the new title must be announced in the polite live region",
      ).toHaveTextContent("History"),
    );
  });
});
