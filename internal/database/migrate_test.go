package database

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// openTemp opens wtrain.db in a temp data directory and returns it with that directory's backups path.
func openTemp(t *testing.T) (db *sql.DB, backupDir string) {
	t.Helper()
	dir := t.TempDir()
	db, err := Open(dir)
	if err != nil {
		t.Fatalf("open temp database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db, filepath.Join(dir, "backups")
}

func createTable(name string) func(*sql.Tx) error {
	return func(tx *sql.Tx) error {
		_, err := tx.Exec("CREATE TABLE " + name + " (id INTEGER PRIMARY KEY)")
		return err
	}
}

type appliedRow struct {
	version       int
	name          string
	appliedAtMs   int64
	binaryVersion string
}

func appliedRows(t *testing.T, db *sql.DB) []appliedRow {
	t.Helper()
	rows, err := db.Query("SELECT version, name, applied_at_ms, binary_version FROM schema_migration ORDER BY version")
	if err != nil {
		t.Fatalf("read schema_migration: %v", err)
	}
	defer rows.Close()
	var got []appliedRow
	for rows.Next() {
		var r appliedRow
		if err := rows.Scan(&r.version, &r.name, &r.appliedAtMs, &r.binaryVersion); err != nil {
			t.Fatalf("scan schema_migration: %v", err)
		}
		got = append(got, r)
	}
	return got
}

func tableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?", name).Scan(&n); err != nil {
		t.Fatalf("look up table %s: %v", name, err)
	}
	return n == 1
}

// backupNames lists the files in a backups directory; none when it does not exist.
func backupNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatalf("list backups: %v", err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func openCopy(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestMigrate(t *testing.T) {
	ctx := context.Background()

	t.Run("empty_database_reaches_latest", func(t *testing.T) {
		db, backups := openTemp(t)
		before := time.Now().UnixMilli()
		err := Migrate(ctx, db, []Migration{
			{Version: 1, Name: "first", Up: createTable("first")},
			{Version: 2, Name: "second", Up: createTable("second")},
		}, "1.4.0", backups)
		if err != nil {
			t.Fatalf("migrate empty database: %v", err)
		}
		v, err := SchemaVersion(ctx, db)
		if err != nil || v != 2 {
			t.Fatalf("schema version after two migrations = %d (err %v), want 2", v, err)
		}
		rows := appliedRows(t, db)
		if len(rows) != 2 || rows[0].name != "first" || rows[1].name != "second" {
			t.Fatalf("schema_migration rows = %+v, want first and second", rows)
		}
		for _, r := range rows {
			if r.binaryVersion != "1.4.0" || r.appliedAtMs < before || r.appliedAtMs > time.Now().UnixMilli() {
				t.Errorf("row %+v: want binary_version 1.4.0 and applied_at_ms during this test", r)
			}
		}
		if !tableExists(t, db, "first") || !tableExists(t, db, "second") {
			t.Error("a migration's table is missing after Migrate")
		}
		if names := backupNames(t, backups); len(names) != 0 {
			t.Errorf("an empty database was backed up before migrating: %v", names)
		}
	})

	t.Run("backs_up_before_applying", func(t *testing.T) {
		db, backups := openTemp(t)
		first := []Migration{{Version: 1, Name: "first", Up: createTable("first")}}
		if err := Migrate(ctx, db, first, "dev", backups); err != nil {
			t.Fatalf("migrate to v1: %v", err)
		}
		if _, err := db.Exec("INSERT INTO first (id) VALUES (7)"); err != nil {
			t.Fatalf("store a row at v1: %v", err)
		}
		before := time.Now().UTC().Truncate(time.Second)
		err := Migrate(ctx, db, append(first, Migration{Version: 2, Name: "second", Up: createTable("second")}), "dev", backups)
		if err != nil {
			t.Fatalf("migrate v1 to v2: %v", err)
		}
		if v, _ := SchemaVersion(ctx, db); v != 2 {
			t.Fatalf("schema version after the upgrade = %d, want 2", v)
		}

		names := backupNames(t, backups)
		if len(names) != 1 {
			t.Fatalf("backups after upgrading a database with data = %v, want one wtrain-pre-v2-<ts>.db", names)
		}
		m := regexp.MustCompile(`^wtrain-pre-v2-(\d{8}T\d{6})\.db$`).FindStringSubmatch(names[0])
		if m == nil {
			t.Fatalf("backup name %q, want wtrain-pre-v2-<yyyymmddThhmmss>.db", names[0])
		}
		if ts, err := time.Parse("20060102T150405", m[1]); err != nil || ts.Before(before) || ts.After(time.Now().UTC()) {
			t.Errorf("backup timestamp %s is not the UTC time of this upgrade", m[1])
		}
		path := filepath.Join(backups, names[0])
		if info, err := os.Stat(path); err == nil && runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
			t.Errorf("backup mode = %o, want 600: it holds the whole training history", info.Mode().Perm())
		}

		backup := openCopy(t, path)
		var check string
		if err := backup.QueryRow("PRAGMA integrity_check").Scan(&check); err != nil || check != "ok" {
			t.Errorf("backup integrity_check = %q (err %v), want ok", check, err)
		}
		if v, err := SchemaVersion(ctx, backup); err != nil || v != 1 {
			t.Errorf("backup schema version = %d (err %v), want 1: it must be taken before migration 2", v, err)
		}
		var id int
		if err := backup.QueryRow("SELECT id FROM first").Scan(&id); err != nil || id != 7 {
			t.Errorf("row stored at v1 in the backup = %d (err %v), want 7", id, err)
		}
	})

	t.Run("keeps_five_most_recent_backups", func(t *testing.T) {
		db, backups := openTemp(t)
		first := []Migration{{Version: 1, Name: "first", Up: createTable("first")}}
		if err := Migrate(ctx, db, first, "dev", backups); err != nil {
			t.Fatalf("migrate to v1: %v", err)
		}
		// By name v10 sorts before v9; only the timestamp says which is oldest.
		older := []string{
			"wtrain-pre-v9-20200101T000000.db", "wtrain-pre-v10-20200102T000000.db", "wtrain-pre-v3-20200103T000000.db",
			"wtrain-pre-v4-20200104T000000.db", "wtrain-pre-v5-20200105T000000.db",
		}
		others := []string{"wtrain-before-restore-20190101T000000.db", "owner-copy.db"}
		for _, name := range append(older, others...) {
			if err := os.MkdirAll(backups, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(backups, name), nil, 0o600); err != nil {
				t.Fatalf("seed %s: %v", name, err)
			}
		}
		if err := Migrate(ctx, db, append(first, Migration{Version: 12, Name: "twelfth", Up: createTable("twelfth")}), "dev", backups); err != nil {
			t.Fatalf("migrate v1 to v12: %v", err)
		}
		got := map[string]bool{}
		for _, name := range backupNames(t, backups) {
			got[name] = true
		}
		if got[older[0]] {
			t.Errorf("the oldest pre-migration backup %s was kept; at most five may remain", older[0])
		}
		for _, name := range append(older[1:], others...) {
			if !got[name] {
				t.Errorf("%s was deleted; only the oldest pre-migration backup may go", name)
			}
		}
		if len(got) != 7 {
			t.Errorf("backups directory holds %v, want the new v12 backup, four older ones and the two other files", got)
		}
	})

	t.Run("backup_failure_aborts_with_exit_3", func(t *testing.T) {
		unwritable := map[string]func(t *testing.T, backups string){
			"backups_is_a_file": func(t *testing.T, backups string) {
				if err := os.WriteFile(backups, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			},
		}
		// Windows ignores the read-only bit on directories.
		if runtime.GOOS != "windows" {
			unwritable["backups_is_read_only"] = func(t *testing.T, backups string) {
				if err := os.Mkdir(backups, 0o500); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { os.Chmod(backups, 0o700) })
			}
		}
		for name, setUp := range unwritable {
			t.Run(name, func(t *testing.T) {
				db, backups := openTemp(t)
				first := []Migration{{Version: 1, Name: "first", Up: createTable("first")}}
				if err := Migrate(ctx, db, first, "dev", backups); err != nil {
					t.Fatalf("migrate to v1: %v", err)
				}
				setUp(t, backups)
				err := Migrate(ctx, db, append(first, Migration{Version: 2, Name: "second", Up: createTable("second")}), "dev", backups)
				if !errors.Is(err, ErrBackupFailed) {
					t.Fatalf("Migrate error = %v, want ErrBackupFailed (the CLI exits 3 on it)", err)
				}
				if v, _ := SchemaVersion(ctx, db); v != 1 || tableExists(t, db, "second") {
					t.Errorf("schema version = %d after a failed backup, want 1 and migration 2 not applied", v)
				}
			})
		}
	})

	t.Run("newer_schema_is_refused", func(t *testing.T) {
		db, backups := openTemp(t)
		first := []Migration{{Version: 1, Name: "first", Up: createTable("first")}}
		newer := append(first, Migration{Version: 2, Name: "second", Up: createTable("second")})
		if err := Migrate(ctx, db, newer, "0.2.0", backups); err != nil {
			t.Fatalf("migrate to v2: %v", err)
		}
		err := Migrate(ctx, db, first, "0.1.0", backups)
		var newerErr *NewerSchemaError
		if !errors.As(err, &newerErr) {
			t.Fatalf("Migrate on a v2 database with a v1 binary = %v, want *NewerSchemaError (the CLI exits 4 on it)", err)
		}
		const want = "database schema v2 is newer than this binary (v1); install a newer release or restore a backup"
		if err.Error() != want {
			t.Errorf("message = %q, want %q", err.Error(), want)
		}
		if rows := appliedRows(t, db); len(rows) != 2 || rows[1].binaryVersion != "0.2.0" {
			t.Errorf("schema_migration changed by the refused start: %+v", rows)
		}
		if names := backupNames(t, backups); len(names) != 0 {
			t.Errorf("a refused start wrote backups %v", names)
		}
	})

	t.Run("no_migrations_means_version_0", func(t *testing.T) {
		db, backups := openTemp(t)
		if err := Migrate(ctx, db, nil, "dev", backups); err != nil {
			t.Fatalf("migrate with no migrations: %v", err)
		}
		if !tableExists(t, db, "schema_migration") {
			t.Fatal("schema_migration was not created")
		}
		if v, err := SchemaVersion(ctx, db); err != nil || v != 0 {
			t.Fatalf("schema version = %d (err %v), want 0", v, err)
		}
	})

	t.Run("applies_in_version_order", func(t *testing.T) {
		db, backups := openTemp(t)
		addColumn := func(tx *sql.Tx) error {
			_, err := tx.Exec("ALTER TABLE base ADD COLUMN extra TEXT")
			return err
		}
		err := Migrate(ctx, db, []Migration{
			{Version: 2, Name: "extend_base", Up: addColumn},
			{Version: 1, Name: "create_base", Up: createTable("base")},
		}, "dev", backups)
		if err != nil {
			t.Fatalf("migration 2 ran before migration 1 created its table: %v", err)
		}
	})

	t.Run("each_migration_commits_on_its_own", func(t *testing.T) {
		db, backups := openTemp(t)
		boom := errors.New("boom")
		err := Migrate(ctx, db, []Migration{
			{Version: 1, Name: "good", Up: createTable("good")},
			{Version: 2, Name: "half_done", Up: func(tx *sql.Tx) error {
				if err := createTable("half")(tx); err != nil {
					return err
				}
				return boom
			}},
		}, "dev", backups)
		if !errors.Is(err, boom) {
			t.Fatalf("Migrate error = %v, want the failing migration's error", err)
		}
		if v, _ := SchemaVersion(ctx, db); v != 1 {
			t.Errorf("schema version after migration 2 failed = %d, want 1 (migration 1 kept)", v)
		}
		if !tableExists(t, db, "good") {
			t.Error("migration 1 was rolled back with migration 2")
		}
		if tableExists(t, db, "half") {
			t.Error("the failed migration 2 left its table behind")
		}
	})

	t.Run("applied_migrations_do_not_run_again", func(t *testing.T) {
		db, backups := openTemp(t)
		ms := []Migration{{Version: 1, Name: "once", Up: createTable("once")}}
		if err := Migrate(ctx, db, ms, "dev", backups); err != nil {
			t.Fatalf("first migrate: %v", err)
		}
		ms = append(ms, Migration{Version: 2, Name: "twice", Up: createTable("twice")})
		if err := Migrate(ctx, db, ms, "dev", backups); err != nil {
			t.Fatalf("second migrate re-ran migration 1: %v", err)
		}
		if rows := appliedRows(t, db); len(rows) != 2 {
			t.Errorf("schema_migration has %d rows, want 2", len(rows))
		}
	})
}

func TestVerifyBackup(t *testing.T) {
	t.Run("damaged_copy_is_rejected", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "wtrain-pre-v2-20261214T090000.db")
		if err := os.WriteFile(path, bytes.Repeat([]byte{0xAB}, 8192), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := verifyBackup(context.Background(), path); err == nil || !strings.Contains(err.Error(), "integrity_check") {
			t.Errorf("verifyBackup of a file of garbage = %v, want an integrity_check error", err)
		}
	})
}
