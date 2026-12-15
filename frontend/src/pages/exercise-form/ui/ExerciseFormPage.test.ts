import "@testing-library/jest-dom/vitest";
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { cleanup, render, screen } from "@testing-library/vue";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";
import { createMemoryHistory, createRouter } from "vue-router";
import type { ErrorEnvelope, Exercise } from "@/shared/api";
import { i18n } from "@/shared/i18n";
import ExerciseFormPage from "./ExerciseFormPage.vue";

const server = setupServer();

const pullUp: Exercise = {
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
};

async function renderForm(path: string) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      {
        path: "/exercises",
        name: "exercises",
        component: { template: "<p>list</p>" },
      },
      {
        path: "/exercises/new",
        name: "exercise-new",
        component: ExerciseFormPage,
      },
      {
        path: "/exercises/:id/edit",
        name: "exercise-edit",
        component: ExerciseFormPage,
      },
    ],
  });
  await router.push(path);
  render(ExerciseFormPage, {
    global: {
      plugins: [
        i18n,
        router,
        [VueQueryPlugin, { queryClient: new QueryClient() }],
      ],
    },
  });
  return router;
}

describe("ExerciseFormPage", () => {
  beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
  afterEach(() => {
    cleanup();
    server.resetHandlers();
  });
  afterAll(() => server.close());

  it("shows the duplicate-name error under the field", async () => {
    server.use(
      http.post("*/api/v1/exercises", () =>
        HttpResponse.json(
          {
            error: {
              code: "conflict",
              message: "",
              message_key: "api.error.conflict",
              fields: [{ field: "name", code: "not_unique", params: {} }],
              request_id: "",
            },
          } satisfies ErrorEnvelope,
          { status: 409 },
        ),
      ),
    );
    const router = await renderForm("/exercises/new");
    const user = userEvent.setup();
    await user.type(screen.getByLabelText("Name"), "Pull-up");
    await user.click(screen.getByRole("button", { name: "Create exercise" }));

    expect(
      await screen.findByLabelText("Name"),
      "the 409 must read as the name being taken, on the name field (R5-11)",
    ).toHaveAccessibleDescription(
      "You already have an exercise called Pull-up.",
    );
    expect(router.currentRoute.value.name, "the form stays open").toBe(
      "exercise-new",
    );
  });

  it("creates with the defaults and opens the list", async () => {
    const posted: unknown[] = [];
    server.use(
      http.post("*/api/v1/exercises", async ({ request }) => {
        posted.push(await request.json());
        return HttpResponse.json(pullUp, { status: 201 });
      }),
    );
    const router = await renderForm("/exercises/new");
    const user = userEvent.setup();
    await user.type(screen.getByLabelText("Name"), "Pull-up");
    await user.click(screen.getByRole("button", { name: "Create exercise" }));

    await expect.poll(() => router.currentRoute.value.name).toBe("exercises");
    expect(
      posted,
      "5 sets and 2:00 rest unless changed (01, exercise)",
    ).toEqual([
      {
        name: "Pull-up",
        laterality: "bilateral",
        measure: "reps",
        load_mode: "bodyweight",
        default_sets: 5,
        default_rest_s: 120,
      },
    ]);
  });

  it("edits the rest in 15-second steps", async () => {
    const patched: unknown[] = [];
    server.use(
      http.get(`*/api/v1/exercises/${pullUp.id}`, () =>
        HttpResponse.json(pullUp),
      ),
      http.patch(`*/api/v1/exercises/${pullUp.id}`, async ({ request }) => {
        patched.push(await request.json());
        return HttpResponse.json({ ...pullUp, default_rest_s: 90 });
      }),
    );
    const router = await renderForm(`/exercises/${pullUp.id}/edit`);
    const user = userEvent.setup();
    expect(await screen.findByLabelText("Name")).toHaveValue("Pull-up");
    const rest = screen.getByRole("spinbutton", { name: "Rest between sets" });
    expect(rest, "the stored rest, in m:ss").toHaveTextContent("2:00");
    await user.click(screen.getByRole("button", { name: "15 seconds less" }));
    await user.click(screen.getByRole("button", { name: "15 seconds less" }));
    expect(rest).toHaveAttribute("aria-valuetext", "1:30 minutes");
    await user.click(screen.getByRole("button", { name: "Save" }));

    await expect.poll(() => router.currentRoute.value.name).toBe("exercises");
    expect(patched).toEqual([
      {
        name: "Pull-up",
        laterality: "bilateral",
        measure: "reps",
        load_mode: "bodyweight",
        default_sets: 5,
        default_rest_s: 90,
      },
    ]);
  });

  it("archives an exercise from its form", async () => {
    const patched: unknown[] = [];
    server.use(
      http.get(`*/api/v1/exercises/${pullUp.id}`, () =>
        HttpResponse.json(pullUp),
      ),
      http.patch(`*/api/v1/exercises/${pullUp.id}`, async ({ request }) => {
        patched.push(await request.json());
        return HttpResponse.json({ ...pullUp, archived: true });
      }),
    );
    const router = await renderForm(`/exercises/${pullUp.id}/edit`);
    await userEvent
      .setup()
      .click(await screen.findByRole("button", { name: "Archive" }));

    await expect.poll(() => router.currentRoute.value.name).toBe("exercises");
    expect(patched, "only the archived flag").toEqual([{ archived: true }]);
  });
});
