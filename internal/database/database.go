// Package database opens wtrain.db and migrates it (01-domain-model.md, "Migration and versioning policy").
package database

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" driver (ADR-0003)
)

const dsnParams = "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)" +
	"&_pragma=synchronous(NORMAL)&_txlock=immediate"

// Migration is one forward-only schema step.
type Migration struct {
	Version int
	Name    string
	Up      func(tx *sql.Tx) error
}

// Open opens <dataDir>/wtrain.db, creating the directory (0700) and the file (0600) when missing.
func Open(dataDir string) (*sql.DB, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	path := filepath.Join(dataDir, "wtrain.db")
	// SQLite would create the file with the umask; creating it first fixes the mode, and the WAL files copy it.
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	switch {
	case err == nil:
		f.Close()
	case !errors.Is(err, fs.ErrExist):
		return nil, fmt.Errorf("create %s: %w", path, err)
	}
	db, err := sql.Open("sqlite", path+dsnParams)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return db, nil
}

const createSchemaMigration = `CREATE TABLE IF NOT EXISTS schema_migration (
	version        INTEGER PRIMARY KEY CHECK (version > 0),
	name           TEXT    NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
	applied_at_ms  INTEGER NOT NULL,
	binary_version TEXT    NOT NULL
)`

// NewerSchemaError refuses a database migrated by a newer binary; the CLI exits 4 on it.
type NewerSchemaError struct {
	Database, Binary int
}

func (e *NewerSchemaError) Error() string {
	return fmt.Sprintf("database schema v%d is newer than this binary (v%d); install a newer release or restore a backup",
		e.Database, e.Binary)
}

// Migrate applies the pending migrations in version order, each in its own transaction.
func Migrate(ctx context.Context, db *sql.DB, migrations []Migration, binaryVersion, backupDir string) error {
	if _, err := db.ExecContext(ctx, createSchemaMigration); err != nil {
		return fmt.Errorf("create schema_migration: %w", err)
	}
	current, err := SchemaVersion(ctx, db)
	if err != nil {
		return err
	}
	latest := 0
	for _, m := range migrations {
		latest = max(latest, m.Version)
	}
	if current > latest {
		return &NewerSchemaError{Database: current, Binary: latest}
	}
	pending := slices.SortedFunc(slices.Values(migrations), func(a, b Migration) int { return cmp.Compare(a.Version, b.Version) })
	pending = slices.DeleteFunc(pending, func(m Migration) bool { return m.Version <= current })
	if len(pending) == 0 {
		return nil
	}
	if current > 0 {
		if err := backupBeforeMigrating(ctx, db, backupDir, latest); err != nil {
			return fmt.Errorf("%w: %w", ErrBackupFailed, err)
		}
	}
	for _, m := range pending {
		if err := apply(ctx, db, m, binaryVersion); err != nil {
			return fmt.Errorf("migration %04d_%s: %w", m.Version, m.Name, err)
		}
	}
	return nil
}

func apply(ctx context.Context, db *sql.DB, m Migration, binaryVersion string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // a no-op after Commit
	if err := m.Up(tx); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO schema_migration (version, name, applied_at_ms, binary_version) VALUES (?, ?, ?, ?)",
		m.Version, m.Name, time.Now().UnixMilli(), binaryVersion); err != nil {
		return err
	}
	return tx.Commit()
}

// Probe reads the schema version of <dataDir>/wtrain.db through a new connection: the pool
// answers from its page cache, so only a fresh read notices a damaged or missing file.
func Probe(ctx context.Context, dataDir string) (int, error) {
	db, err := openReadOnly(filepath.Join(dataDir, "wtrain.db"))
	if err != nil {
		return 0, err
	}
	defer db.Close()
	return SchemaVersion(ctx, db)
}

// SchemaVersion is the highest applied migration, 0 for none.
func SchemaVersion(ctx context.Context, db *sql.DB) (int, error) {
	var v int
	if err := db.QueryRowContext(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migration").Scan(&v); err != nil {
		return 0, fmt.Errorf("read schema version: %w", err)
	}
	return v, nil
}
