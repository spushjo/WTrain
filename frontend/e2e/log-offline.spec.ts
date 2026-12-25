import { expect, type Response, test } from "@playwright/test";
import { checkA11y } from "./support/axe";
import { nextSession, seedHistory } from "./support/seed";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

// 07's offline journey (F-031): the gym has no signal, nothing is lost, nothing is doubled.
test("logs two sets offline and syncs them once", async ({
  page,
  context,
  request,
}) => {
  const owner = await completeSetup(request, wtrain().owner);
  await seedHistory(page, owner);
  const answers: Response[] = [];
  page.on("response", (r) => {
    if (r.request().method() === "PUT" && r.url().includes("/api/v1/sets/"))
      answers.push(r);
  });

  await page.goto("./");
  await page
    .getByRole("region", { name: "Next: Pull-up" })
    .getByRole("button", { name: "Start pull-up" })
    .click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Pull-up" }),
  ).toBeVisible();
  const workoutId = /workouts\/([^/]+)\/log/.exec(page.url())![1];
  const sets = page.getByRole("list", { name: "Sets" });
  // The banner's words, not their copy in the polite live region.
  const banner = page.getByRole("main");
  const [first, second] = nextSession.per_set;

  await context.setOffline(true);
  await page.getByRole("button", { name: `Log set 1 · ${first} reps` }).click();
  await page
    .getByRole("button", { name: `Log set 2 · ${second} reps` })
    .click();
  await expect(sets.getByRole("listitem").nth(0)).toHaveText(
    new RegExp(`^Set 1\\s*${first}\\s*reps\\s*Waiting to sync$`),
  );
  await expect(sets.getByRole("listitem").nth(1)).toHaveText(
    new RegExp(`^Set 2\\s*${second}\\s*reps\\s*Waiting to sync$`),
  );
  await expect(
    banner.getByText(
      "Offline — 2 sets waiting to sync. Keep logging; nothing is lost.",
    ),
  ).toBeVisible();
  await expect(
    sets.getByRole("listitem").nth(2),
    "logging goes on offline",
  ).toHaveText(/^Set 3.*Now$/);
  await checkA11y(page);

  // The first replay reaches the server, but its answer is lost on the way back (I-11, R3-11).
  let attempts = 0;
  let deliver = () => {};
  const delivered = new Promise<void>((resolve) => (deliver = resolve));
  await page.route("**/api/v1/sets/*", async (route) => {
    if (++attempts > 1) return route.fallback();
    const reached = await route.fetch();
    expect(reached.status(), "the server took set 1 the first time").toBe(201);
    await delivered;
    await route.abort("internetdisconnected");
  });
  await context.setOffline(false);
  await expect(banner.getByText("Syncing 2 sets…")).toBeVisible();
  deliver();

  await expect(sets.getByRole("listitem").nth(1)).toHaveText(
    new RegExp(`^Set 2\\s*${second}\\s*reps\\s*Saved$`),
  );
  await expect(sets.getByRole("listitem").nth(0)).toHaveText(
    new RegExp(`^Set 1\\s*${first}\\s*reps\\s*Saved$`),
  );
  await expect(
    banner.getByText(/waiting to sync|Syncing/),
    "the banner goes once the outbox is empty",
  ).toHaveCount(0);
  expect(
    answers.map((r) => [
      new URL(r.url()).pathname.split("/").at(-1),
      r.status(),
    ]),
    "set 1 replayed after its lost answer is 200 and changes nothing; set 2 is created",
  ).toEqual([
    [expect.any(String), 200],
    [expect.any(String), 201],
  ]);

  const stored = await page.request.get(`api/v1/workouts/${workoutId}`);
  expect(stored.status()).toBe(200);
  const workout = await stored.json();
  expect(
    workout.exercises[0].sets.map((s: { position: number; reps: number }) => [
      s.position,
      s.reps,
    ]),
    "the server holds each set exactly once",
  ).toEqual([
    [0, first],
    [1, second],
  ]);
  await checkA11y(page);
});

// F-032: a relaunch at the gym without signal opens from the service worker's cache (ADR-0007).
test.describe("after a reload", () => {
  // Its own binary: the journey above leaves its workout open, and Today must offer a start.
  const fresh = serveFreshBinary();

  test("reload while offline shows the shell", async ({
    page,
    context,
    request,
  }) => {
    const owner = await completeSetup(request, fresh().owner);
    await seedHistory(page, owner);
    // The server counts a workout as active for 12 hours of its own clock (04), so this runs on real time.
    await page.clock.setSystemTime(new Date());
    await page.goto("./");
    // The worker controls the page from its first visit, so the reads below are cached on the way.
    await page.waitForFunction(
      () => navigator.serviceWorker.controller !== null,
    );
    // On real time the suggestion may move on from the fixture's, so pick Pull-up by name.
    await page.getByRole("button", { name: "Choose another" }).click();
    await page
      .getByRole("dialog", { name: "Choose an exercise" })
      .getByRole("button", { name: "Pull-up" })
      .click();
    await expect(
      page.getByRole("heading", { level: 1, name: "Pull-up" }),
    ).toBeVisible();
    const workoutId = /workouts\/([^/]+)\/log/.exec(page.url())![1];
    const sets = page.getByRole("list", { name: "Sets" });
    const banner = page.getByRole("main");
    // The plan depends on the days since the fixture, so take the reps from the buttons.
    const logSet = async (n: number) => {
      const button = page.getByRole("button", {
        name: new RegExp(`^Log set ${n} · \\d+ reps$`),
      });
      const reps = Number(/(\d+) reps$/.exec(await button.innerText())![1]);
      await button.click();
      return reps;
    };

    await context.setOffline(true);
    const first = await logSet(1);
    const second = await logSet(2);
    const waiting = [
      new RegExp(`^Set 1\\s*${first}\\s*reps\\s*Waiting to sync$`),
      new RegExp(`^Set 2\\s*${second}\\s*reps\\s*Waiting to sync$`),
    ];
    await expect(sets.getByRole("listitem").nth(1)).toHaveText(waiting[1]!);

    // A row says Waiting to sync at once; IndexedDB stores the write a moment later (I32-5).
    await expect
      .poll(() =>
        page.evaluate(
          () =>
            new Promise<number>((resolve, reject) => {
              const open = indexedDB.open("wtrain-outbox");
              open.onerror = () => reject(open.error);
              open.onsuccess = () => {
                const count = open.result
                  .transaction("entries")
                  .objectStore("entries")
                  .count();
                count.onsuccess = () => {
                  open.result.close();
                  resolve(count.result);
                };
              };
            }),
        ),
      )
      .toBe(2);
    await page.reload();
    await expect(
      page.getByRole("heading", { level: 1, name: "Pull-up" }),
      "the shell, the kept Me and the cached workout open the Log screen",
    ).toBeVisible();
    await expect(sets.getByRole("listitem").nth(0)).toHaveText(waiting[0]!);
    await expect(sets.getByRole("listitem").nth(1)).toHaveText(waiting[1]!);
    await expect(
      banner.getByText(
        "Offline — 2 sets waiting to sync. Keep logging; nothing is lost.",
      ),
    ).toBeVisible();
    await expect(
      sets.getByRole("listitem").nth(2),
      "the cached prefill plans the next set",
    ).toHaveText(/^Set 3.*Now$/);
    expect(
      await page.evaluate(async () => {
        await document.fonts.ready;
        return [...document.fonts]
          .filter((f) => f.status === "loaded")
          .map((f) => `${f.family} ${f.weight}`)
          .sort();
      }),
      "the fonts come from the precache",
    ).toEqual([
      "Roboto 400",
      "Roboto 500",
      "Roboto 700",
    ]);
    expect(
      await page
        .locator("svg use")
        .first()
        .evaluate(async (use: SVGUseElement) => {
          // Not a fetch: the browser's own cache would answer it too, until it is cleared.
          const sprite = use.href.baseVal.split("#")[0]!;
          return (await caches.match(sprite, { ignoreSearch: true }))?.ok;
        }),
      "the icon sprite comes from the precache",
    ).toBe(true);
    await checkA11y(page);

    await page.goto("./");
    await expect(
      page
        .getByRole("region", { name: "Workout in progress" })
        .getByRole("link", { name: "Resume" }),
      "Today resumes from the cached active workout",
    ).toHaveAttribute("href", new RegExp(`workouts/${workoutId}/log$`));
    await checkA11y(page);

    await page
      .getByRole("navigation", { name: "Main" })
      .getByRole("link", { name: "Exercises" })
      .click();
    await expect(
      page.getByRole("link", { name: "Pull-up", exact: true }),
      "the kept exercise list",
    ).toBeVisible();
    await page
      .getByRole("navigation", { name: "Main" })
      .getByRole("link", { name: "History" })
      .click();
    await expect(
      page.getByText("You're offline and this hasn't been loaded before."),
      "History is not on ADR-0007's cached list",
    ).toBeVisible();

    await context.setOffline(false);
    await expect(
      banner.getByText(/waiting to sync|Syncing/),
      "the queued sets sync once the network returns",
    ).toHaveCount(0);
    const stored = await page.request.get(`api/v1/workouts/${workoutId}`);
    expect(
      (await stored.json()).exercises[0].sets.map(
        (s: { position: number; reps: number }) => [s.position, s.reps],
      ),
      "the server holds each set exactly once",
    ).toEqual([
      [0, first],
      [1, second],
    ]);
  });
});

// I57-4: the phone says it is connected, but no answer comes back, as on a gym's Wi-Fi.
test.describe("without an open workout", () => {
  const gym = serveFreshBinary();

  test("Today opens without signal and starts once it is back", async ({
    page,
    context,
    request,
  }) => {
    await page.addInitScript(() => {
      Object.defineProperty(navigator, "onLine", { get: () => true });
      window.addEventListener("online", (e) => e.stopImmediatePropagation());
    });
    const owner = await completeSetup(request, gym().owner);
    await seedHistory(page, owner);
    const day = 86_400_000;
    await page.clock.setSystemTime(Date.now() - 2 * day);
    await page.goto("./");
    await page.waitForFunction(
      () => navigator.serviceWorker.controller !== null,
    );
    await page.reload();
    const plank = page
      .getByRole("region", { name: "Since last trained" })
      .getByRole("listitem")
      .filter({ hasText: "Plank" });
    await expect(plank).toBeVisible();
    await page.waitForLoadState("networkidle");

    await context.setOffline(true);
    await page.clock.setSystemTime(Date.now());
    await page.reload();
    await expect(
      page.getByRole("region", { name: /^Next: / }),
      "the kept dashboard and exercise list open Today",
    ).toBeVisible();
    await expect(plank, "the kept list knows a plank is timed").toContainText(
      /Last: .+, \d:\d\d/,
    );
    const long = (at: number) =>
      new Intl.DateTimeFormat("en-US", {
        weekday: "long",
        month: "long",
        day: "numeric",
        timeZone: "Europe/Istanbul",
      }).format(at);
    await expect(page.getByText(long(Date.now()), { exact: true })).toBeVisible();
    await expect(
      page.getByText(`Numbers from ${long(Date.now() - 2 * day)}`),
      "kept numbers say how old they are",
    ).toBeVisible();
    await expect(
      page.getByRole("main").getByText(/^Offline — this may not be up to date/),
      "an answer from the cache shows the banner",
    ).toBeVisible();
    const start = page.getByRole("button", { name: /^Start / });
    await start.click();
    await expect(
      page.getByRole("main").getByText("You're offline. Try again once you're connected."),
      "a start that cannot open its Log screen says so at once",
    ).toBeVisible();
    await checkA11y(page);

    await context.setOffline(false);
    await expect(
      page.getByText("Numbers from"),
      "the numbers are fetched again once the server answers",
    ).toHaveCount(0, { timeout: 15_000 });
    await start.click();
    await expect(page, "the next tap asks the server again").toHaveURL(
      /\/workouts\/[^/]+\/log/,
    );
  });
});

test("an offline start without a kept owner asks to log in online", async ({
  page,
  context,
}) => {
  await page.goto("./login");
  await page.waitForFunction(() => navigator.serviceWorker.controller !== null);
  await context.setOffline(true);
  await page.goto("./");
  await expect(page).toHaveURL(/\/login\?next=/);
  await expect(page.getByRole("alert")).toHaveText(
    "You're offline. Connect to the internet to log in.",
  );
});
