# ADR-0012: Compute analytics on read in pure Go, checked against an independent Python reference

Status: Accepted. Date: 2026-12-13.

Summary: Every metric is a pure Go function computed on request from stored raw facts; nothing derived is stored; `tools/reference/reference.py` implements the same definitions independently, generates every number in the spec, and is the oracle for golden tests.
Read this when: you change or add a metric, a threshold or any number shown to the owner, or a test fails against `reference.json`.

## Context

The owner asked that every number derived from data be computed by code kept in the repository, and that analytics be honest about small samples. The data set is tiny (hundreds of workouts a year), so recomputation is cheap. Caching derived values would add invalidation bugs.

## Decision

`internal/analytics` holds pure functions (no database, HTTP or clock; as-of is a parameter), enforced by depguard. Services load the series and call them per request; the dashboard with 5 000 workouts must answer within 200 ms (`TestAnalyticsLatency`). The reference script, standard-library Python, reads the training-history fixture `tests/testdata/history/history.json` (written by `tools/reference/make_history.py`), computes every metric with the definitions of 03-analytics.md, writes `tools/reference/expected/reference.json`, and regenerates the `GENERATED` blocks in the spec; `make reference-check` fails if they are stale. Go golden tests read their expected values only from that JSON. A definition change goes: spec, then reference script, then `make reference`, then the failing Go test, then Go.

## Alternatives considered

Materialized aggregates were rejected (invalidation, migrations for every metric change). Generating Go expectations from Go was rejected because it certifies nothing. A notebook as the oracle was rejected because it is not runnable in CI without extra tooling.

## Consequences

Two implementations must change together, which is the point: a disagreement is a bug found before the owner sees a wrong number.
