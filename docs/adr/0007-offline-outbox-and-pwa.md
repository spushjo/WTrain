# ADR-0007: Offline logging through an IndexedDB outbox and an installable PWA

Status: Accepted. Date: 2026-12-13. Amended 2026-12-18 by F-032: network-first instead of stale-while-revalidate, and two more cached reads (open-questions.md, I32-1 to I32-3). Amended 2026-12-25: the list of active exercises joins the cached reads (I57-4).

Summary: Writes made while logging a workout go into a durable IndexedDB outbox that replays idempotent `PUT` and `PATCH` requests in order when the connection returns; the app shell is cached by a service worker and installable.
Read this when: you change how the Log screen writes, the service worker, caching, or anything about connectivity.

## Context

The main moment of use is mid-workout on a phone in a gym, often a basement with poor signal (assumption A-04). Losing a set or blocking the stepper on a spinner would make the product worse than the spreadsheet. Reads elsewhere can wait for a connection.

## Decision

`frontend/src/shared/api/outbox.ts` stores each workout write (`PUT /api/v1/workouts/{id}`, `PUT /api/v1/workout-exercises/{id}`, `PUT /api/v1/sets/{id}`, `PATCH /api/v1/workouts/{id}` and the matching `DELETE`s) in IndexedDB (via `idb`) before sending it, with its method, path, body and a sequence number. The UI updates optimistically from the outbox. A worker loop sends entries strictly in sequence; on a network error it waits (backoff 1, 2, 5, 10, 30 s, and immediately on the `online` event); on 2xx it removes the entry; on 401, or 403 `csrf_failed`, it pauses, calls `GET /api/v1/auth/me` for a fresh `csrf_token` and resumes (still 401: the banner asks the owner to log in again and every entry is kept); on any other 4xx it marks only that entry failed and continues with every later entry, whatever its workout, because each write is a self-contained idempotent `PUT` or `DELETE` and a dependent write that fails is shown failed in its own row; a replayed `DELETE` answered 404 counts as done; 5xx is retried. Because ids are client-generated and `PUT` is idempotent (ADR-0008), a replay after a lost response is harmless. The service worker (vite-plugin-pwa with Workbox, `injectManifest` strategy) precaches the shell, fonts and icons and serves `GET` for `/api/v1/workouts/active`, any `/api/v1/workouts/{id}`, `/api/v1/exercises` without `include_archived`, `/api/v1/exercises/{id}` and its `/prefill`, `/api/v1/profile` and `/api/v1/analytics/dashboard` network-first, keyed by path without the query string (`as_of` changes on every call): online the owner sees the server's answer, and a request that fails gets the last one cached, marked `X-WTrain-Cached` so the page knows the connection is lost. So a relaunch offline mid-workout opens Today with "Resume" and the Log screen, and one without an open workout opens Today with what to train next; it never caches other API calls and never handles writes. A new service worker activates only when no workout is open and the Log screen is closed, or on the next launch.

## Alternatives considered

Online-only with retry buttons was rejected for the gym use case. Background Sync API was rejected because Safari does not support it; the in-page loop works everywhere and the outbox survives reloads. A full offline-first replica (CRDTs, a local database of everything) was rejected as far beyond one user's needs. Stale-while-revalidate, this ADR's first choice for the cached reads, was dropped in F-032: online it answers with the previous response first, so Today offered "Resume" for a workout just finished.

## Consequences

F-015 creates `src/shared/api/outbox.ts` with its final interface (`enqueue(method, path, body)` returning a promise, plus a reactive status of pending and failed entries) as an in-memory queue that sends immediately and strictly in order; F-015, F-017 and F-019 use only that interface. F-031 makes the same module durable in IndexedDB and offline-aware, so no caller changes. F-031 and F-032 implement the rest; if open question 2 is answered "online-only is fine", both are dropped and nothing else changes. The e2e journey `log-offline.spec.ts` proves it.

## Sources checked

npm metadata for vite-plugin-pwa 2.0.0, workbox-window 7.4.1 and idb 8.0.4; MDN compatibility data for the Background Sync API (no Safari support).
