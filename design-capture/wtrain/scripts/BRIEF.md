# Capture brief for route-group workers

Goal: full-page screenshots of every route × state listed in `design-capture/wtrain/coverage.json` for your routes, at both viewports and both themes, by writing Playwright capture specs. The prompt is `docs/redesign/prompts/1B-wtrain-capture.md`; the spec that defines each state is `docs/spec/05-ux-and-design.md` (the `section` field of each entry names its part). Each entry's `how` field is a hint, not a rule.

## Rules

- Leave the application, its tests and its specs unchanged. Write only `design-capture/wtrain/scripts/specs/<your files>.spec.ts`. Do not edit `lib.ts`, `capture.config.ts`, `finish.py`, `coverage.json` or other workers' specs. If `lib.ts` lacks a helper, put a local one in your spec.
- Do not run `scripts/finish.py` (another worker may be running) and do not commit anything.
- Screenshot ids are exactly the coverage entry ids (`<route>--<state>`), passed to `shoot(page, id)`. `shoot` saves `screens/<id>--<viewport>--<theme>.png` for both themes and writes `scripts/results/<id>--<viewport>.json`. If a state truly cannot be reached in the running app, call `notReproducible(id, reason)` with a concrete reason instead (in both projects). Pass `{ note }` to `shoot` when you had to edit an API answer to reach a state, so the designer knows.
- For dialogs pass `{ fullPage: false }`.
- Run: `cd /home/user/WTrain/frontend && CAPTURE_WORKERS=2 npx playwright test -c ../design-capture/wtrain/scripts/capture.config.ts <your spec names>`; this runs each test in the `1280x800` and `pixel7` projects. Long runs: use run_in_background or keep each test small. Chromium is `/opt/pw-browsers/chromium` (already set in the config; never run `playwright install`). Service workers are blocked by default (so `page.route` sees every request).
- Look at a sample of your PNGs (Read tool) to confirm each shows the state it claims (the right copy visible, no stray dialog, settled — no skeletons unless the state is loading). Fix and rerun until they do.

## The harness (`scripts/specs/lib.ts`)

- `serveFreshBinary()` (from `frontend/e2e/support/server.ts`): call once per `test.describe`; each describe gets its own fresh binary and owner, `baseURL` is the server with its base path, so use relative URLs (`page.goto("./history")`). Use separate describes when a state needs data that would disturb others.
- `signedInWithHistory(page, request, wtrain().owner)`: completes setup, seeds `tests/testdata/history/history.json` through the API (exercises Pull-up, Bar dip, Pistol squat (unilateral), Plank (timed), 27 workouts Sep 28 to Dec 11 2026, profile zone Europe/Istanbul), signs the page in and pins the browser clock to the reference as-of (2026-12-13T09:00Z) as the e2e specs do. Returns exercise ids by key (`pull-up`, `bar-dip`, `pistol-squat`, `plank`).
- `signedInEmpty(page, request, owner)`: past setup, empty database, signed in, clock pinned.
- `api(page, method, path, data)`: an authenticated API call from the signed-in page (CSRF handled), e.g. `api(page, "post", "exercises", {...})`, `api(page, "patch", "exercises/<id>", { archived: true })`. The OpenAPI document is `internal/web/openapi/openapi.json`; the Zod schemas are in `frontend/src/shared/api/generated/zod.ts`.
- `rewriteJson(page, pattern, edit)`: edit a GET answer's JSON. `holdReads`, `failReads`, `offlineEverything`: what `captureGeneric` uses.
- `captureGeneric(context, route, path, ready?)`: captures `<route>--loading`, `--error`, `--offline-cached`, `--offline-uncached` in fresh pages of the signed-in context. Call it once the context is signed in (and has visited one screen so `localStorage.wtrain.me` exists — `page.goto("./")` then settle is enough).
- `settled(page)`: waits for the h1 and for skeletons to go.
- Known traps: the server counts a workout as active for 12 hours of its *own* clock, so a workout started with the pinned clock is not "active"; when a state needs an active or recent workout, call `await page.clock.setSystemTime(new Date())` before starting it (see `frontend/e2e/log-offline.spec.ts` and the active-workout test in `scripts/specs/today.spec.ts`) and add a note. Look at the existing `frontend/e2e/*.spec.ts` for how each journey reaches its screens (selectors, offline replay with `context.setOffline` and `page.route`).
- Example specs: `scripts/specs/today.spec.ts`, `scripts/specs/login.spec.ts`.

## Report

Return a short summary: per entry id, captured or not-reproducible (with reason), anything odd you saw in the app, and the spec files you wrote.
