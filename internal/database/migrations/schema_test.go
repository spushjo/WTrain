package migrations

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spushjo/wtrain/internal/database"
)

func migratedDB(t *testing.T) *sql.DB {
	t.Helper()
	dir := t.TempDir()
	db := openDataDir(t, dir)
	if err := database.Migrate(context.Background(), db, All(), "dev", filepath.Join(dir, "backups")); err != nil {
		t.Fatalf("migrate: %v", err)
	}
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

// TestSchema checks the constraints 01-domain-model.md gives the database itself.
func TestSchema(t *testing.T) {
	t.Run("user_and_session_constraints_reject_bad_rows", func(t *testing.T) {
		for _, tc := range []struct {
			name, sql string
			args      []any
			want      string
		}{
			{"duplicate_username", insertUser, []any{"019a0f3c-0000-7000-8000-000000000002", "owner"}, "UNIQUE"},
			{"upper_case_username", insertUser, []any{"019a0f3c-0000-7000-8000-000000000003", "Owner"}, "CHECK"},
			{"short_username", insertUser, []any{"019a0f3c-0000-7000-8000-000000000004", "ow"}, "CHECK"},
			{"session_of_unknown_user", insertSession, []any{"019a0f3d-0000-7000-8000-000000000002", "019a0f3c-0000-7000-8000-00000000ffff", strings.Repeat("b", 64)}, "FOREIGN KEY"},
			{"duplicate_token_hash", insertSession, []any{"019a0f3d-0000-7000-8000-000000000003", ownerID, hashA}, "UNIQUE"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				db := migratedDB(t)
				mustExec(t, db, insertUser, ownerID, "owner")
				mustExec(t, db, insertSession, "019a0f3d-0000-7000-8000-000000000001", ownerID, hashA)
				_, err := db.Exec(tc.sql, tc.args...)
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("the schema accepted a bad row (err %v), want a %s constraint failure", err, tc.want)
				}
			})
		}
	})

	t.Run("deleting_a_user_deletes_its_sessions", func(t *testing.T) {
		db := migratedDB(t)
		mustExec(t, db, insertUser, ownerID, "owner")
		mustExec(t, db, insertSession, "019a0f3d-0000-7000-8000-000000000001", ownerID, hashA)
		mustExec(t, db, "DELETE FROM user WHERE id = ?", ownerID)
		var n int
		if err := db.QueryRow("SELECT count(*) FROM auth_session").Scan(&n); err != nil || n != 0 {
			t.Errorf("%d sessions outlived their user (err %v), want ON DELETE CASCADE to remove them", n, err)
		}
	})
}

func mustExec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}
