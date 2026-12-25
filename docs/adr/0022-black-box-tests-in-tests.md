# ADR-0022: Test only what the owner or a client sees, from tests/

Status: Accepted. Date: 2026-12-19. Amended 2026-12-25: scratch tests may sit beside the code while a feature is built, but are never committed, and a feature keeps only a few guard tests (07-testing-strategy.md, "Two kinds of tests").

Summary: Every test is black-box and lives apart from the code. Go tests sit in `tests/` (`api`, `cli`, `migrations`, `analytics`) with their helpers in `tests/support/` and fixtures in `tests/testdata/`. They import only exported APIs and assert HTTP answers, exit codes and printed lines, upgraded databases, and analytics values against `reference.json`. The browser journeys stay in `frontend/e2e/`, and each component keeps its stories. Unit tests of services, pure packages, frontend modules and components are gone.
Read this when: you add a test, wonder where it goes, or miss a unit test that used to exist.

## Context

Before the 1.0 release the owner found the tests crowding the code. About 9,800 lines of Go tests sat beside the packages they tested, and 6,650 lines of Vitest unit and component tests sat beside the frontend modules. Many tested a package's internals: service methods, pure helpers, a function's edge case, or a component with mocked HTTP. The same behaviour was already checked from outside, by an API test through the real server or by a Playwright journey. Those tests had to be rewritten for every refactor even when the owner saw no change, and they hid which tests stated the product's behaviour.

## Decision

A test drives a surface the owner or a client uses and asserts its output:

- `tests/api`: the real server from `webtest.New(t)` (registry, middleware, services, temp SQLite) through HTTP, including user scoping (I-01), the route contract (ADR-0015) and the latency ceilings.
- `tests/cli`: `internal/cli.Run`, the CLI's logic, which moved there from `cmd/wtrain` so a test outside the package can call it.
- `tests/migrations`: every released schema upgraded by the current binary.
- `tests/analytics`: the analytics package's exported functions over the fixture against `reference.json` (ADR-0012). This is the one package-level suite kept, because it is the oracle for every number the owner sees.
- `frontend/e2e`: the Playwright journeys and the accessibility sweep against `bin/wtrain`.
- Stories beside each component, rendered in Chromium with axe, as documentation and an accessibility check.

Removed: the service tests, the pure-package unit and edge-case tests (analytics edges, `textkey`, `config`, `apierr`, `i18n`), the database runner tests, `openapigen`'s tests (`make gen-check` checks its output), the fuzz target with its `fuzz-smoke` and `fuzz-long` jobs, every Vitest unit and component test, and the packages only they used (Testing Library, MSW, jsdom, fake-indexeddb). The planned nightly mutation job was dropped: it mutated a package and ran that package's own tests, and there are none.

## Alternatives considered

Keeping unit tests but moving them into `_test` folders inside each package was rejected: Go runs a package's tests only from its own directory, and the tests would still test internals. Keeping only the Playwright journeys was rejected: they cannot reach every status code, scope and refusal of the API, and they run against a built binary, so a failure is slow to read. Dropping the analytics oracle was rejected because the API tests check only the numbers the endpoints return for the fixture, not every metric's edge.

## Consequences

A test survives a refactor that leaves the output unchanged. A bug in a code path that no API call, CLI command or journey reaches goes unnoticed until one does, so a new feature guards its main path at the surface it changes. Some checks were lost with the unit tests: name normalization fuzzing, the dead-translation-key check, offline outbox ordering outside the browser, and a component's states with mocked HTTP. `TestUserScoping` and `TestAuthMiddleware/an_expired_session_or_token_is_401` replace the service-level checks of I-01 and I-10.

## Sources checked

The test inventory on `main` at F-054 (`git ls-files '*_test.go' '*.test.ts'`), 07-testing-strategy.md before this change, and the planted faults recorded in the pull request.
