import "@testing-library/jest-dom/vitest";
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { cleanup, render, screen, within } from "@testing-library/vue";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";
import { createMemoryHistory, createRouter, type Router } from "vue-router";
import {
  type Exercise,
  queryDefaults,
  type WorkoutList,
  type WorkoutSummary,
} from "@/shared/api";
import { i18n } from "@/shared/i18n";
import HistoryPage from "./HistoryPage.vue";

const server = setupServer();

function exercise(id: string, name: string, measure = "reps"): Exercise {
  return {
    id,
    name,
    laterality: "bilateral",
    measure,
    load_mode: "bodyweight",
    default_sets: 5,
    default_rest_s: 120,
    archived: false,
    session_count: 3,
    last_trained_local_date: "2026-12-11",
    created_at: "2026-09-01T08:20:00.000Z",
    updated_at: "2026-09-01T08:20:00.000Z",
  };
}

const pullUp = exercise("019a0f3f-0000-7000-8000-000000000001", "Pull-up");
const barDip = exercise("019a0f3f-0000-7000-8000-000000000002", "Bar dip");
const plank = exercise("019a0f3f-0000-7000-8000-000000000003", "Plank", "time");

function workout(
  n: number,
  localDate: string,
  exercises: Array<[Exercise, number | null]>,
): WorkoutSummary {
  return {
    id: `019a0f40-0000-7000-8000-00000000000${n}`,
    started_at: `${localDate}T15:30:00.000Z`,
    time_zone: "Europe/Istanbul",
    local_date: localDate,
    ended_at: `${localDate}T16:30:00.000Z`,
    exercises: exercises.map(([e, value]) => ({
      exercise_id: e.id,
      name: e.name,
      session_value: value,
      work_sets: value === null ? 0 : 5,
    })),
  };
}

// The server as F-046 specifies it: pages chained by next_cursor, the query echoed for the test to read.
function serve(pages: WorkoutList[]) {
  const asked: URLSearchParams[] = [];
  server.use(
    http.get("*/api/v1/exercises", () =>
      HttpResponse.json({ items: [barDip, plank, pullUp] }),
    ),
    http.get("*/api/v1/workouts", ({ request }) => {
      const query = new URL(request.url).searchParams;
      asked.push(query);
      const cursor = query.get("cursor");
      const page = cursor === null ? pages[0] : pages[Number(cursor)];
      return HttpResponse.json(page);
    }),
  );
  return asked;
}

async function renderHistory(path = "/history"): Promise<Router> {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/history", name: "history", component: HistoryPage },
      { path: "/", name: "today", component: { template: "<p>today</p>" } },
      {
        path: "/workouts/:id",
        name: "workout",
        component: { template: "<p>workout</p>" },
      },
    ],
  });
  await router.push(path);
  render(HistoryPage, {
    global: {
      plugins: [
        i18n,
        router,
        [
          VueQueryPlugin,
          {
            queryClient: new QueryClient({
              defaultOptions: { queries: queryDefaults },
            }),
          },
        ],
      ],
    },
  });
  return router;
}

function month(name: string): HTMLElement {
  return screen.getByRole("region", { name });
}

describe("HistoryPage", () => {
  beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
  afterEach(() => {
    cleanup();
    server.resetHandlers();
  });
  afterAll(() => server.close());

  it("groups by month and loads more", async () => {
    const dec11 = workout(1, "2026-12-11", [[barDip, 49]]);
    const nov30 = workout(2, "2026-11-30", [
      [pullUp, 39],
      [plank, 160],
    ]);
    const nov13 = workout(3, "2026-11-13", [[pullUp, 37]]);
    const asked = serve([
      { items: [dec11, nov30], next_cursor: "1" },
      { items: [nov13], next_cursor: null },
    ]);
    await renderHistory();

    await screen.findByRole("heading", { level: 2, name: "December 2026" });
    expect(
      screen
        .getAllByRole("heading", { level: 2 })
        .map((h) => h.textContent?.trim()),
      "one heading per month, newest first",
    ).toEqual(["December 2026", "November 2026"]);
    expect(asked[0]?.get("limit"), "History asks 30 at a time").toBe("30");

    const december = month("December 2026");
    expect(
      within(december).getByRole("link", { name: "Friday, December 11" }),
      "the date opens the workout",
    ).toHaveAttribute("href", `/workouts/${dec11.id}`);
    expect(within(december).getByText("Bar dip · 49 reps")).toBeVisible();

    let november = month("November 2026");
    expect(within(november).getAllByRole("link")).toHaveLength(1);
    expect(within(november).getByText("Pull-up · 39 reps")).toBeVisible();
    expect(
      within(november).getByText("Plank · 2:40"),
      "a timed total reads m:ss without the word",
    ).toBeVisible();

    await userEvent.click(screen.getByRole("button", { name: "Load more" }));
    november = month("November 2026");
    const nov13Link = await within(november).findByRole("link", {
      name: "Friday, November 13",
    });
    expect(asked[1]?.get("cursor"), "the next page follows the cursor").toBe(
      "1",
    );
    expect(
      within(november)
        .getAllByRole("link")
        .map((a) => a.textContent?.trim()),
      "the next page joins its month under the same heading",
    ).toEqual(["Monday, November 30", "Friday, November 13"]);
    expect(
      screen.queryByRole("button", { name: "Load more" }),
      "the last page has no Load more",
    ).not.toBeInTheDocument();
    expect(nov13Link, "focus moves to the first loaded workout").toHaveFocus();
  });

  it("names an exercise without work sets and no total", async () => {
    serve([
      {
        items: [workout(1, "2026-12-11", [[barDip, null]])],
        next_cursor: null,
      },
    ]);
    await renderHistory();
    const december = await screen.findByRole("region", {
      name: "December 2026",
    });
    expect(within(december).getByText("Bar dip")).toBeVisible();
  });

  it("filters by exercise and dates through the query string", async () => {
    const asked = serve([{ items: [], next_cursor: null }]);
    const router = await renderHistory(
      `/history?exercise_id=${pullUp.id}&from=2026-11-01&to=2026-11-30`,
    );
    const select = await screen.findByRole("combobox", { name: "Exercise" });
    await screen.findByText("No workouts match these filters.");
    expect(select, "the select reads the query string").toHaveValue(pullUp.id);
    expect(screen.getByLabelText("From")).toHaveValue("2026-11-01");
    expect(screen.getByLabelText("To")).toHaveValue("2026-11-30");
    const first = asked[0];
    expect(
      [first?.get("exercise_id"), first?.get("from"), first?.get("to")],
      "the filters go to the API",
    ).toEqual([pullUp.id, "2026-11-01", "2026-11-30"]);

    await userEvent.selectOptions(select, "All exercises");
    await expect
      .poll(() => router.currentRoute.value.query, {
        message: "All exercises leaves the exercise out of the query string",
      })
      .toEqual({ from: "2026-11-01", to: "2026-11-30" });
    await expect.poll(() => asked.at(-1)?.has("exercise_id")).toBe(false);
  });

  it("says nothing is logged yet and links to Today without workouts", async () => {
    serve([{ items: [], next_cursor: null }]);
    await renderHistory();
    const message = await screen.findByText(
      "No workouts yet. Workouts you log appear here.",
    );
    expect(
      within(message.parentElement as HTMLElement).getByRole("link", {
        name: "Go to Today",
      }),
    ).toHaveAttribute("href", "/");
  });
});
