# ADR-0016: PostgreSQL is deferred to an optional milestone M6

Status: Accepted (deferral). Date: 2026-12-13.

Summary: The MVP supports only SQLite; PostgreSQL support (F-060, F-061) is planned as M6 and starts only if the owner answers open question 11 with yes.
Read this when: someone proposes PostgreSQL, a second store, or a setting for the database type.

## Context

3x-ui supports PostgreSQL optionally. WTrain has one user and a tiny data set, and the simplest-system principle forbids speculative knobs. Some owners nonetheless run a PostgreSQL server they back up already.

## Decision

No database-type setting exists until M6. Code stays portable where it costs nothing: GORM for queries, raw SQL only through `internal/database` helpers (06-architecture.md, layering rule 7), UUID text ids, integer times. If M6 is built, it adds `WTRAIN_DB_TYPE` and `WTRAIN_DB_DSN`, PostgreSQL versions of the migrations, a test matrix over both stores, and `wtrain copy`.

## Alternatives considered

Supporting both stores from the start was rejected: double migrations and test matrices for no current user. Never supporting PostgreSQL was rejected because the cost is bounded and the path is clear.

## Consequences

Nothing in M0 to M5 depends on PostgreSQL.
