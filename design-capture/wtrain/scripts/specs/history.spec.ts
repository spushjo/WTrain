import { expect, test } from "@playwright/test";
import {
  captureGeneric,
  rewriteJson,
  serveFreshBinary,
  settled,
  shoot,
  signedInEmpty,
  signedInWithHistory,
} from "./lib";

// The list request: GET workouts?limit=30… (not workouts/<id>, workouts/active).
const isList = (url: URL) => /\/api\/v1\/workouts$/.test(url.pathname);

test.describe("seeded", () => {
  const wtrain = serveFreshBinary();

  test("history states", async ({ page, context, request }) => {
    const ids = await signedInWithHistory(page, request, wtrain().owner);

    await page.goto("./history");
    await expect(page.getByRole("heading", { level: 2, name: "December 2026" })).toBeVisible();
    await settled(page);
    await expect(page.getByRole("button", { name: "Load more" })).toHaveCount(0);
    await shoot(page, "history--default");

    await page.goto(`./history?exercise_id=${ids["pull-up"]}`);
    await expect(page.getByRole("combobox", { name: "Exercise" })).toHaveValue(ids["pull-up"]!);
    await expect(page.getByRole("heading", { level: 2, name: "December 2026" })).toBeVisible();
    await settled(page);
    await shoot(page, "history--filtered", { note: "Exercise filter: Pull-up" });

    await page.goto("./history?from=2026-08-01&to=2026-08-31");
    await expect(page.getByText("No workouts match these filters.")).toBeVisible();
    await settled(page);
    await shoot(page, "history--no-match", { note: "From 2026-08-01 To 2026-08-31" });

    // Load more: the first page's answer carries a next_cursor (the fixture fits one page of 30).
    {
      const more = await context.newPage();
      await rewriteJson(
        more,
        /\/api\/v1\/workouts\?limit=30$/, // the unfiltered first page
        (body) => ({ ...body, next_cursor: "capture-next-page" }),
      );
      await more.goto("./history");
      await expect(more.getByRole("button", { name: "Load more" })).toBeVisible();
      await settled(more);
      await shoot(more, "history--load-more", {
        note: "list answer edited: next_cursor set (the 27-workout fixture fits one page of 30)",
      });

      // The next page fails: the error state takes the button's place.
      await more.route(
        (url) => isList(url) && url.searchParams.has("cursor"),
        (route) =>
          route.fulfill({
            status: 500,
            contentType: "application/json",
            body: JSON.stringify({
              error: {
                code: "internal",
                message_key: "api.error.internal",
                message: "Something went wrong on the server.",
                fields: [],
                request_id: "capture",
              },
            }),
          }),
      );
      await more.getByRole("button", { name: "Load more" }).click();
      await more
        .getByRole("button", { name: "Try again" })
        .waitFor({ timeout: 40_000 });
      await more.waitForTimeout(300);
      await shoot(more, "history--next-page-error", {
        note: "list answer edited: next_cursor set; the request carrying the cursor answered 500",
      });
      await more.close();
    }

    await captureGeneric(context, "history", "./history", async (p) => {
      await expect(p.getByRole("heading", { level: 2, name: "December 2026" })).toBeVisible();
      await settled(p);
    });
  });
});

test.describe("empty", () => {
  const wtrain = serveFreshBinary();

  test("no workouts", async ({ page, request }) => {
    await signedInEmpty(page, request, wtrain().owner);
    await page.goto("./history");
    await expect(page.getByText("No workouts yet. Workouts you log appear here.")).toBeVisible();
    await settled(page);
    await shoot(page, "history--empty");
  });
});
