package database

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// ErrBackupFailed wraps every failure of the backup taken before migrating; the CLI exits 3 on it.
var ErrBackupFailed = errors.New("backup before migration failed")

const keepPreMigrationBackups = 5

var preMigrationBackup = regexp.MustCompile(`^wtrain-pre-v\d+-(\d{8}T\d{6})\.db$`)

// backupBeforeMigrating writes <dir>/wtrain-pre-v<target>-<UTC ts>.db, verifies it and prunes the older ones.
func backupBeforeMigrating(ctx context.Context, db *sql.DB, dir string, target int) error {
	start := time.Now()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	path := filepath.Join(dir, fmt.Sprintf("wtrain-pre-v%d-%s.db", target, start.UTC().Format(BackupTimeFormat)))
	if err := Backup(ctx, db, path); err != nil {
		return err
	}
	if err := PruneBackups(dir, preMigrationBackup, keepPreMigrationBackups); err != nil {
		return err
	}
	slog.InfoContext(ctx, "backup written", "file", path, "duration_ms", time.Since(start).Milliseconds())
	return nil
}

// BackupTimeFormat is the UTC timestamp in every backup's file name.
const BackupTimeFormat = "20060102T150405"

// Backup writes a VACUUM INTO copy of db to path, which must not exist, and verifies it.
func Backup(ctx context.Context, db *sql.DB, path string) error {
	if err := vacuumInto(ctx, db, path); err != nil {
		return err
	}
	if err := verifyBackup(ctx, path); err != nil {
		os.Remove(path)
		return err
	}
	return nil
}

func vacuumInto(ctx context.Context, db *sql.DB, path string) error {
	// VACUUM INTO fills an existing empty file, so creating it first fixes the mode as Open does.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	f.Close()
	if _, err := db.ExecContext(ctx, "VACUUM INTO ?", path); err != nil {
		os.Remove(path)
		return fmt.Errorf("vacuum into %s: %w", path, err)
	}
	return nil
}

// verifyBackup runs PRAGMA integrity_check on the copy through its own connection.
func verifyBackup(ctx context.Context, path string) error {
	db, err := openReadOnly(path)
	if err != nil {
		return err
	}
	defer db.Close()
	var result string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&result); err != nil {
		return fmt.Errorf("integrity_check %s: %w", path, err)
	}
	if result != "ok" {
		return fmt.Errorf("integrity_check %s: %s", path, result)
	}
	return nil
}

// PruneBackups keeps the keep newest files whose name matches pattern, ordered by the timestamp
// the pattern's first group captures; other files are not touched.
func PruneBackups(dir string, pattern *regexp.Regexp, keep int) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	type backup struct{ name, ts string }
	var found []backup
	for _, e := range entries {
		if m := pattern.FindStringSubmatch(e.Name()); m != nil && e.Type().IsRegular() {
			found = append(found, backup{e.Name(), m[1]})
		}
	}
	slices.SortFunc(found, func(a, b backup) int { return cmp.Compare(b.ts, a.ts) })
	for _, b := range found[min(len(found), keep):] {
		if err := os.Remove(filepath.Join(dir, b.name)); err != nil {
			return err
		}
	}
	return nil
}

// CheckBackup runs PRAGMA integrity_check on a backup file and returns its schema version.
func CheckBackup(ctx context.Context, path string) (int, error) {
	if _, err := os.Stat(path); err != nil {
		return 0, err
	}
	if err := verifyBackup(ctx, path); err != nil {
		return 0, err
	}
	db, err := openReadOnly(path)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	return SchemaVersion(ctx, db)
}

// ErrInUse refuses a restore while another process, normally the server, has the database open.
var ErrInUse = errors.New("the database is in use; stop the service first")

// Release folds the WAL into <dataDir>/wtrain.db so the file alone is the database. Every open
// WAL connection holds a shared lock until it closes, so leaving WAL mode fails while the server runs.
func Release(ctx context.Context, dataDir string) error {
	path := filepath.Join(dataDir, "wtrain.db")
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=rw")
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer db.Close()
	var mode string
	err = db.QueryRowContext(ctx, "PRAGMA journal_mode=DELETE").Scan(&mode)
	var e *sqlite.Error
	switch {
	case errors.As(err, &e) && e.Code()&0xff == sqlite3.SQLITE_BUSY:
		return ErrInUse
	case err != nil:
		return fmt.Errorf("leave WAL mode in %s: %w", path, err)
	}
	return nil
}

// openReadOnly opens an existing database file without creating it and without the pool's page cache.
func openReadOnly(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return db, nil
}
