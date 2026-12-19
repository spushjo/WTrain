package migrations_test

import (
	"context"
	"database/sql"
	"fmt"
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

const (
	insertUser = `INSERT INTO user (id, username, password_hash, time_zone, unit_system, locale, theme, created_at_ms, updated_at_ms)
		VALUES (?, ?, '$argon2id$x', 'UTC', 'metric', 'en-US', 'system', 1, 1)`
	insertSession = `INSERT INTO auth_session (id, user_id, token_sha256, csrf_token, created_at_ms, last_seen_at_ms, expires_at_ms, user_agent)
		VALUES (?, ?, ?, 'kq3aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', 1, 1, 2, 'test')`
	ownerID = "019a0f3c-8f2e-7b1a-9c3d-5e6f7a8b9c0d"
	hashA   = "9f2c000000000000000000000000000000000000000000000000000000000000"
)

func mustExec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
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

// TestUpgrade runs the binary's migrations over an empty database and over every released
// schema in tests/testdata/migrations (07-testing-strategy.md, "Fixtures").
func TestUpgrade(t *testing.T) {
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

	// Until v1.0.0 commits a fixture, each earlier version is built here (09-implementation-plan.md, M1).
	for v := 1; v < migrations.Latest(); v++ {
		t.Run(fmt.Sprintf("from_v%d_with_an_owner", v), func(t *testing.T) {
			dir := t.TempDir()
			db := openDataDir(t, dir)
			backups := filepath.Join(dir, "backups")
			if err := database.Migrate(ctx, db, migrations.All()[:v], "dev", backups); err != nil {
				t.Fatalf("migrate to v%d: %v", v, err)
			}
			mustExec(t, db, insertUser, ownerID, "owner")
			mustExec(t, db, insertSession, "019a0f3d-0000-7000-8000-000000000001", ownerID, hashA)
			if err := database.Migrate(ctx, db, migrations.All(), "dev", backups); err != nil {
				t.Fatalf("upgrade from v%d: %v", v, err)
			}
			if got, _ := database.SchemaVersion(ctx, db); got != migrations.Latest() {
				t.Errorf("schema version after upgrading from v%d = %d, want %d", v, got, migrations.Latest())
			}
			if counts := rowCounts(t, db); counts["user"] != 1 || counts["auth_session"] != 1 {
				t.Errorf("upgrading from v%d left %v, want the owner and its session kept", v, counts)
			}
			if entries, _ := os.ReadDir(backups); len(entries) != 1 {
				t.Errorf("backups after upgrading from v%d: %d files, want the one pre-migration backup", v, len(entries))
			}
		})
	}

	fixtures, err := filepath.Glob(filepath.Join("..", "testdata", "migrations", "v*.db"))
	if err != nil {
		t.Fatalf("list released schemas: %v", err)
	}
	for _, fixture := range fixtures {
		t.Run(filepath.Base(fixture), func(t *testing.T) {
			released, err := os.ReadFile(fixture)
			if err != nil {
				t.Fatalf("read %s: %v", fixture, err)
			}
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "wtrain.db"), released, 0o600); err != nil {
				t.Fatalf("copy %s: %v", fixture, err)
			}
			db := openDataDir(t, dir)
			from, err := database.SchemaVersion(ctx, db)
			if err != nil {
				t.Fatalf("read the released schema version: %v", err)
			}
			before := rowCounts(t, db)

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
		})
	}
}
