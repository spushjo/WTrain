package migrations_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/spushjo/wtrain/internal/database"
	"github.com/spushjo/wtrain/internal/database/migrations"
)

func openDataDir(t *testing.T, dir string) *sql.DB {
	t.Helper()
	db, err := database.Open(dir)
	if err != nil {
		t.Fatalf("open %s: %v", dir, err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func rowCounts(t *testing.T, db *sql.DB) map[string]int {
	t.Helper()
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'")
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan table name: %v", err)
		}
		tables = append(tables, name)
	}
	rows.Close()
	counts := map[string]int{}
	for _, table := range tables {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM "` + table + `"`).Scan(&n); err != nil {
			t.Fatalf("count rows of %s: %v", table, err)
		}
		counts[table] = n
	}
	return counts
}

// released holds what each fixture of tests/testdata/migrations was made with: the owner and the
// history fixture of its release (07-testing-strategy.md, "Fixtures").
var released = map[string]map[string]int{
	"v1.db": {"user": 1, "exercise": 4, "workout": 27, "workout_exercise": 53, "set_entry": 254},
}

// TestMigrate runs the binary's migrations over an empty database and over every released
// schema in tests/testdata/migrations (07-testing-strategy.md, "Fixtures").
func TestMigrate(t *testing.T) {
	ctx := context.Background()

	t.Run("empty_database_reaches_latest", func(t *testing.T) {
		dir := t.TempDir()
		db := openDataDir(t, dir)
		if err := database.Migrate(ctx, db, migrations.All(), "dev", filepath.Join(dir, "backups")); err != nil {
			t.Fatalf("migrate an empty database: %v", err)
		}
		if v, err := database.SchemaVersion(ctx, db); err != nil || v != migrations.Latest() {
			t.Errorf("schema version = %d (err %v), want the latest migration %d", v, err, migrations.Latest())
		}
	})

	t.Run("upgrades_every_fixture", func(t *testing.T) {
		for name := range released {
			if _, err := os.Stat(filepath.Join("..", "testdata", "migrations", name)); err != nil {
				t.Fatalf("the released schema %s is missing (make fixture-db VERSION=N writes it): %v", name, err)
			}
		}
		fixtures, err := filepath.Glob(filepath.Join("..", "testdata", "migrations", "v*.db"))
		if err != nil {
			t.Fatalf("list released schemas: %v", err)
		}
		for _, fixture := range fixtures {
			t.Run(filepath.Base(fixture), func(t *testing.T) {
				upgradesFixture(t, fixture)
			})
		}
	})
}

func upgradesFixture(t *testing.T, fixture string) {
	t.Helper()
	ctx := context.Background()
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatalf("read %s: %v", fixture, err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "wtrain.db"), data, 0o600); err != nil {
		t.Fatalf("copy %s: %v", fixture, err)
	}
	db := openDataDir(t, dir)
	from, err := database.SchemaVersion(ctx, db)
	if err != nil {
		t.Fatalf("read the released schema version: %v", err)
	}
	before := rowCounts(t, db)
	for table, want := range released[filepath.Base(fixture)] {
		if before[table] != want {
			t.Errorf("%s holds %d rows of %s, want %d: it is not the owner and history of its release", filepath.Base(fixture), before[table], table, want)
		}
	}

	backups := filepath.Join(dir, "backups")
	if err := database.Migrate(ctx, db, migrations.All(), "dev", backups); err != nil {
		t.Fatalf("upgrade from v%d: %v", from, err)
	}
	if v, _ := database.SchemaVersion(ctx, db); v != migrations.Latest() {
		t.Errorf("schema version after upgrading from v%d = %d, want %d", from, v, migrations.Latest())
	}
	var check string
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&check); err != nil || check != "ok" {
		t.Errorf("integrity_check after upgrading from v%d = %q (err %v), want ok", from, check, err)
	}
	after := rowCounts(t, db)
	for table, n := range before {
		if after[table] < n {
			t.Errorf("upgrading from v%d lost rows of %s: %d before, %d after", from, table, n, after[table])
		}
	}
	if entries, _ := os.ReadDir(backups); from < migrations.Latest() && len(entries) != 1 {
		t.Errorf("backups after upgrading from v%d: %d files, want the one pre-migration backup", from, len(entries))
	}
}
