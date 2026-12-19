# ADR-0001: Follow the 3x-ui house style, with recorded departures

Status: Accepted. Date: 2026-12-13.

Summary: WTrain copies the repository conventions of 3x-ui (one Go binary with Gin and GORM, an embedded Vite frontend, a Makefile that mirrors CI, agent guides in CLAUDE.md and REVIEW.md) and departs from it in six named places.
Read this when: you wonder why the repository looks the way it does, or you are tempted to copy a 3x-ui pattern that this ADR lists as a departure.

## Context

The owner asked for a project that agents can build in the style of 3x-ui, whose `CLAUDE.md`, `frontend/CLAUDE.md`, `REVIEW.md`, `CONTRIBUTING.md`, `Makefile`, `Dockerfile`, `.github/workflows/ci.yml` and `docs/architecture.md` were read during orientation. That style is well suited to a self-hosted single-binary product: Go 1.27 with Gin and GORM, `internal/` packages split into config, database, service and web layers, the frontend built into `internal/web/dist/` and embedded with `embed.FS`, a route registry that feeds an OpenAPI document, a Makefile whose targets map to CI jobs, conventional commits, and short must-follow agent guides that point to long-form docs.

3x-ui also carries choices made for its own history and scale: React with Ant Design, the cgo SQLite driver, `AutoMigrate` mixed with hand-written migrations, a large settings table of runtime knobs, and translation files per language in the Go tree.

## Decision

Keep the 3x-ui structure: one binary, `internal/{config,database,service,web}`, the embedded frontend, the route registry (ADR-0015), the Makefile-to-CI mapping (08-git-and-ci.md), the agent guide trio (`CLAUDE.md`, `frontend/CLAUDE.md`, `REVIEW.md`) with a severity table, and the shared translation JSON under `internal/i18n/translation/`.

Depart in these places, each with its own ADR: Vue 3 with Tailwind and BEM instead of React and Ant Design (ADR-0002, ADR-0020; Feature-Sliced Design for the frontend layout, ADR-0019); pure-Go SQLite instead of cgo (ADR-0003); hand-written forward-only SQL migrations only, never `AutoMigrate` (ADR-0004); ESLint and Prettier instead of the Oxc tools (ADR-0009); no runtime settings table, only environment configuration and a small profile (the simplest-system principle); and the agent workflow is driven by `feature_list.json` and `.github/claude/SESSION_PROMPT.md`, which 3x-ui does not have.

## Alternatives considered

Copying 3x-ui wholesale, including React and Ant Design, would have given agents more prior art but would contradict the owner's choice of Vue and Tailwind with BEM. Starting from a generic template (create-vue plus a Go skeleton) would lose the proven layering, the registry and the agent guides.

## Consequences

Agents familiar with 3x-ui find the same layout and commands. Every departure is documented where an agent would otherwise "fix" it back. REVIEW.md treats reintroducing a departed pattern (for example `AutoMigrate` or a component whose styles live outside its own file) as blocking.

## Sources checked

3x-ui repository at its default branch (shallow clone): `CLAUDE.md`, `frontend/CLAUDE.md`, `REVIEW.md`, `CONTRIBUTING.md`, `Makefile`, `Dockerfile`, `.github/workflows/ci.yml`, `docs/architecture.md`.
