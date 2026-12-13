# ADR-0003: SQLite through the pure-Go modernc driver

Status: Accepted. Date: 2026-12-13.

Summary: WTrain stores everything in one SQLite file opened with `modernc.org/sqlite` (no cgo) through GORM's SQLite dialector, so the binary cross-compiles with `CGO_ENABLED=0` for every release target.
Read this when: you touch database opening, the build flags, or consider another driver.

## Context

3x-ui uses `mattn/go-sqlite3`, which needs a C compiler and makes `CGO_ENABLED=0` builds fail. WTrain ships static binaries for linux amd64, arm64 and armv7, darwin and windows, and a distroless image, which is far simpler without cgo. The data volume is tiny (hundreds of workouts a year).

## Decision

Use `modernc.org/sqlite` v1.64.0, registered as driver `sqlite`, opened with `sql.Open("sqlite", dsn)` and handed to GORM with `gorm.io/driver/sqlite` v1.6.0 via `sqlite.New(sqlite.Config{Conn: db})`. The DSN sets `_pragma=foreign_keys(1)`, `_pragma=journal_mode(WAL)`, `_pragma=busy_timeout(5000)` and `_pragma=synchronous(NORMAL)` (06-architecture.md, "Data access"). The race detector job is the only place cgo is enabled, because `-race` needs it.

## Alternatives considered

`mattn/go-sqlite3` (cgo) was rejected for the cross-compilation cost. `github.com/glebarez/sqlite`, a GORM dialector bundling modernc, was rejected because it has had no release since 2024 and lags modernc. PostgreSQL was rejected for the MVP (ADR-0016) because it adds a second process for one user.

## Consequences

Builds are `CGO_ENABLED=0 go build`. The modernc driver is slower than cgo SQLite for heavy writes, which does not matter at this scale; the latency tests in 07-testing-strategy.md guard it.

## Sources checked

pkg.go.dev pages for modernc.org/sqlite (v1.64.0) and gorm.io/driver/sqlite (v1.6.0, `Config.Conn`); the glebarez/sqlite repository's release history; 3x-ui `CLAUDE.md` ("The CGo SQLite driver needs a C compiler").
