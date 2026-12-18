import "@testing-library/jest-dom/vitest";
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { cleanup, render, screen, within } from "@testing-library/vue";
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
import type { Exercise, Profile } from "@/shared/api";
import { i18n } from "@/shared/i18n";
import ExercisesPage from "./ExercisesPage.vue";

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

function exercise(over: Partial<Exercise>): Exercise {
  return {
    id: "019a0f3f-0000-7000-8000-000000000001",
    name: "Pull-up",
    laterality: "bilateral",
    measure: "reps",
    load_mode: "bodyweight",
    default_sets: 5,
    default_rest_s: 120,
    archived: false,
    session_count: 0,
    last_trained_local_date: null,
    created_at: "2026-12-13T08:20:00.000Z",
    updated_at: "2026-12-13T08:20:00.000Z",
    ...over,
  };
}

// The server as F-012 specifies it: archived exercises only with include_archived=true.
function serve(items: Exercise[]) {
  server.use(
    http.get("*/api/v1/profile", () => HttpResponse.json(profile)),
    http.get("*/api/v1/exercises", ({ request }) => {
      const all = new URL(request.url).searchParams.get("include_archived");
      return HttpResponse.json({
        items: all === "true" ? items : items.filter((e) => !e.archived),
      });
    }),
  );
}

async function renderList() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/exercises", name: "exercises", component: ExercisesPage },
      {
        path: "/exercises/new",
        name: "exercise-new",
        component: { template: "<p>new</p>" },
      },
      {
        path: "/exercises/:id/edit",
        name: "exercise-edit",
        component: { template: "<p>edit</p>" },
      },
      {
        path: "/exercises/:id",
        name: "exercise",
        component: { template: "<p>progress</p>" },
      },
    ],
  });
  await router.push("/exercises");
  render(ExercisesPage, {
    global: {
      plugins: [
        i18n,
        router,
        [VueQueryPlugin, { queryClient: new QueryClient() }],
      ],
    },
  });
}

describe("ExercisesPage", () => {
  beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
  afterEach(() => {
    cleanup();
    server.resetHandlers();
    vi.useRealTimers();
  });
  afterAll(() => server.close());

  it("offers New exercise when there are no exercises", async () => {
    serve([]);
    await renderList();
    const message = await screen.findByText("No exercises yet.");
    const empty = message.parentElement as HTMLElement;
    expect(
      within(empty).getByRole("link", { name: "New exercise" }),
      "the empty state's own action opens the new-exercise form",
    ).toHaveAttribute("href", "/exercises/new");
  });

  // 07, progress.spec.ts: Exercise progress opens from the list.
  it("opens an exercise's progress from its name", async () => {
    const pullUp = exercise({});
    serve([pullUp]);
    await renderList();
    expect(
      await screen.findByRole("link", { name: pullUp.name }),
      "the name links to the exercise route",
    ).toHaveAttribute("href", `/exercises/${pullUp.id}`);
  });

  it("lists how each exercise is done and hides archived ones until asked", async () => {
    // Dec 10, 22:30 UTC is already Dec 11 in the profile's Istanbul.
    vi.useFakeTimers({
      toFake: ["Date"],
      now: new Date("2026-12-10T22:30:00Z"),
    });
    serve([
      exercise({
        id: "019a0f3f-0000-7000-8000-000000000002",
        name: "Bar dip",
        archived: true,
      }),
      exercise({
        id: "019a0f3f-0000-7000-8000-000000000003",
        name: "Pistol squat",
        laterality: "unilateral",
        session_count: 3,
        last_trained_local_date: "2026-12-08",
      }),
      exercise({}),
    ]);
    await renderList();
    const list = await screen.findByRole("list", { name: "Exercises" });
    const [pistol, pull, ...more] = within(list).getAllByRole("listitem");
    expect(more, "the archived Bar dip is hidden").toEqual([]);
    for (const [row, texts] of [
      [
        pistol,
        [
          "Pistol squat",
          "One side at a time · reps",
          "3 sessions · 3 days since last trained",
        ],
      ],
      [
        pull,
        [
          "Pull-up",
          "Both sides together · reps",
          "No sessions · Not trained yet",
        ],
      ],
    ] as const) {
      for (const text of texts)
        expect(
          within(row).getByText(text),
          `${texts[0]} in name order`,
        ).toBeVisible();
    }
    expect(
      within(pull).getByRole("link", { name: "Edit Pull-up" }),
    ).toHaveAttribute(
      "href",
      "/exercises/019a0f3f-0000-7000-8000-000000000001/edit",
    );

    const toggle = screen.getByRole("checkbox", { name: "Show archived" });
    expect(toggle, "archived exercises start hidden").not.toBeChecked();
    await userEvent.setup({ advanceTimers: () => {} }).click(toggle);
    expect(toggle).toBeChecked();
    expect(
      await within(list).findByText("Bar dip"),
      "include_archived=true brings the archived exercise back",
    ).toBeVisible();
    expect(within(list).getByText("Archived")).toBeVisible();
  });
});
