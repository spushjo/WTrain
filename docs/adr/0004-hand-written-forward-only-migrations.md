# ADR-0004: Hand-written, forward-only SQL migrations with a backup first

Status: Accepted. Date: 2026-12-13.

Summary: Schema changes are numbered Go files containing plain SQL, applied in order inside transactions after a verified `VACUUM INTO` backup; GORM `AutoMigrate` is never called and there are no down-migrations.
Read this when: you change a table, add a column or an index, or write a migration test.

## Context

`AutoMigrate` cannot express CHECK constraints, partial indexes, data backfills or column renames, and it changes schemas silently from struct tags. The owner's history must survive every upgrade, and the install runs unattended through `install.sh --upgrade`.

## Decision

Each migration is `internal/database/migrations/NNNN_name.go` registering `Migration{Version, Name, Up func(*sql.Tx) error}`. The runner records each in `schema_migration`, backs up first, refuses a newer schema with exit code 4 and aborts with exit 3 if the backup fails (01-domain-model.md, "Migration and versioning policy"). Each released schema version leaves a fixture `tests/testdata/migrations/v<N>.db`, and every migration is tested by upgrading every fixture. Before the first release, each feature that needs tables adds the next numbered migration; a migration that has been released is never edited.

## Alternatives considered

`AutoMigrate` plus ad hoc SQL (the 3x-ui pattern) was rejected for the reasons above. A migration library (golang-migrate, goose) was considered; the runner is about a hundred lines and the library would add a second source of truth for versions and a file-based layout that does not embed as neatly.

## Consequences

Every schema change is explicit and reviewable as SQL. Rollback is restore-from-backup, which is tested. Renames take two releases.
