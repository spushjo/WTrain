# ADR-0005: Store instants as UTC milliseconds with the IANA zone, and quantities as integers in SI units

Status: Accepted. Date: 2026-12-13.

Summary: Instants are stored as epoch milliseconds in UTC (`*_at_ms` BIGINT) with the workout's IANA time zone beside them; local dates are derived, never stored; loads are grams, durations milliseconds, rests seconds, all integers.
Read this when: you add a time or quantity field, format a date, or compute anything per local day or ISO week.

## Context

Workouts are logged on a phone, sometimes while travelling. Analytics need local calendar days (days since, ISO weeks) in the zone where the workout happened, and the owner may travel. Floating-point kilograms and seconds drift through conversions.

## Decision

Every instant is an INTEGER of milliseconds since the Unix epoch in UTC, named `*_at_ms`, rendered in the API as RFC 3339 UTC with milliseconds. A workout carries `time_zone` (IANA name); its local date is computed with Go's `time.LoadLocation` (the binary embeds `time/tzdata`) and in the browser with `Intl`. Load is grams (`load_g`), duration milliseconds (`duration_ms`), rest seconds (`rest_target_s`), bodyweight grams; conversion to kg or lb happens only in `frontend/src/shared/lib/units.ts`.

## Alternatives considered

SQLite `DATETIME` text was rejected: comparisons and arithmetic in text are error-prone and zone-less. Storing local time plus offset was rejected: an offset is not a zone and breaks across DST. Decimal kilograms were rejected for drift and for the imperial round trip.

## Consequences

Every query that groups by day takes a zone. Tests pin the zone and the as-of instant. The reference script and Go agree on instants exactly (the first workout of `tests/testdata/history/history.json` starts at `1790609400000`, 18:30 in Europe/Istanbul).
