package database

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

func openTemp(t *testing.T) *sql.DB {
	t.Helper()
	db, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("open temp database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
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

func TestMigrate(t *testing.T) {
	ctx := context.Background()

	t.Run("empty_database_reaches_latest", func(t *testing.T) {
		db := openTemp(t)
		before := time.Now().UnixMilli()
		err := Migrate(ctx, db, []Migration{
			{Version: 1, Name: "first", Up: createTable("first")},
			{Version: 2, Name: "second", Up: createTable("second")},
		}, "1.4.0")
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
	})

	t.Run("no_migrations_means_version_0", func(t *testing.T) {
		db := openTemp(t)
		if err := Migrate(ctx, db, nil, "dev"); err != nil {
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
		db := openTemp(t)
		addColumn := func(tx *sql.Tx) error {
			_, err := tx.Exec("ALTER TABLE base ADD COLUMN extra TEXT")
			return err
		}
		err := Migrate(ctx, db, []Migration{
			{Version: 2, Name: "extend_base", Up: addColumn},
			{Version: 1, Name: "create_base", Up: createTable("base")},
		}, "dev")
		if err != nil {
			t.Fatalf("migration 2 ran before migration 1 created its table: %v", err)
		}
	})

	t.Run("each_migration_commits_on_its_own", func(t *testing.T) {
		db := openTemp(t)
		boom := errors.New("boom")
		err := Migrate(ctx, db, []Migration{
			{Version: 1, Name: "good", Up: createTable("good")},
			{Version: 2, Name: "half_done", Up: func(tx *sql.Tx) error {
				if err := createTable("half")(tx); err != nil {
					return err
				}
				return boom
			}},
		}, "dev")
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
		db := openTemp(t)
		ms := []Migration{{Version: 1, Name: "once", Up: createTable("once")}}
		if err := Migrate(ctx, db, ms, "dev"); err != nil {
			t.Fatalf("first migrate: %v", err)
		}
		ms = append(ms, Migration{Version: 2, Name: "twice", Up: createTable("twice")})
		if err := Migrate(ctx, db, ms, "dev"); err != nil {
			t.Fatalf("second migrate re-ran migration 1: %v", err)
		}
		if rows := appliedRows(t, db); len(rows) != 2 {
			t.Errorf("schema_migration has %d rows, want 2", len(rows))
		}
	})
}
