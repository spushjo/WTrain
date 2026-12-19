
## Features

- config: Parse and validate the WTRAIN_ environment
- database: Open wtrain.db with the DSN pragmas and migrate it
- web: Serve healthz and the SPA under the base path
- cli: Run, migrate, version and healthcheck subcommands
- web: Serve Vite's files with immutable caching for hashed assets
- frontend: Serve a Vue shell built by Vite from the binary
- database: Back up before migrating and keep the last five
- database: Refuse a schema newer than the binary
- cli: Exit 3 when the backup fails and 4 on a newer schema
- ui: Add design tokens, UI kit, Storybook and style checks (#9)
- api: Route registry, OpenAPI document and generated TS and Zod (#10)
- ui: Shared translation catalogue and formatting (F-007) (#11)
- auth: Login, logout and sessions with CSRF and login throttling (F-008) (#12)
- auth: First-run setup: forced password change, time zone and units (F-009) (#13)
- auth: API tokens and session management (F-010) (#14)
- ui: App shell, navigation, theme and common states (F-011) (#15)
- api: Exercise catalogue with create, rename and archive (F-012) (#16)
- analytics: Analytics engine (F-040) (#18)
- analytics: Suggest the next exercise and its target (F-044) (#19)
- log: Start and resume a workout (F-015) (#20)
- log: Log sets with the stepper in one tap (F-017) (#21)
- log: Prefill the next sets from the target or the last session (F-016) (#22)
- log: Start a rest timer when a set is logged (F-018) (#23)
- log: Finish, view, edit and delete a workout (F-019) (#24)
- log: Log timed, loaded and one-sided exercises (F-027) (#25)
- log: Queue workout writes offline and sync them once (F-031) (#26)
- log: Install as an app with an offline shell (F-032) (#27)
- api: Serve the dashboard, exercise analytics and the suggestion (F-041) (#28)
- analytics: Show the dashboard on Today (F-042) (#29)
- analytics: Show each exercise's progress on its own screen (F-043) (#30)
- analytics: Show the workout against last time (F-045) (#31)
- log: List workouts by month with filters (F-046) (#32)
- log: Add exercises to the workout being logged (F-020) (#36)
- export: Export all sets as CSV and everything as JSON (F-026) (#37)
- db: Back up and restore the database (F-050) (#38)
- install: Install and upgrade on Linux with checksum checks (F-051) (#39)
- install: Install and upgrade on Linux with checksum checks (F-051) (#41)
- install: Run WTrain with docker compose as non-root (F-052) (#42)
- auth: Reset the password and print the URL from the shell (F-053) (#43)
- api: Harden every response with headers, limits and logs (F-054) (#44)
- db: Commit the 1.0 schema fixture for every later upgrade (F-055) (#46)

## Fixes

- web: Substitute the base path in a self-closing base tag
- web: Probe the database file, not the pool, for healthz
- spec: Install Puppeteer's browser before rendering Mermaid
- spec: Remove unnecessary text (#34)
- spec: Stop requiring a doc header in the session prompt (#35)
