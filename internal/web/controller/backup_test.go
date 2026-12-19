package controller_test

import (
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/spushjo/wtrain/internal/web/webtest"
)

func TestBackup(t *testing.T) {
	t.Run("session_downloads_a_consistent_copy", func(t *testing.T) {
		f := seededOwner(t)
		rec := f.s.As(f.cookie, f.csrf, webtest.Request(http.MethodGet, "api/v1/backup", ""))
		// The test clock reads 2026-12-13 08:20:00 UTC.
		wantAttachment(t, rec, "application/vnd.sqlite3", "wtrain-backup-20261213T082000.db")
		path := filepath.Join(t.TempDir(), "backup.db")
		if err := os.WriteFile(path, rec.Body.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		var integrity string
		var workouts int
		if err := db.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil {
			t.Fatalf("the downloaded file is not a SQLite database: %v", err)
		}
		if err := db.QueryRow("SELECT COUNT(*) FROM workout").Scan(&workouts); err != nil {
			t.Fatalf("count the downloaded workouts: %v", err)
		}
		if want := fixtureCounts(t)[1]; integrity != "ok" || workouts != want {
			t.Errorf("the download's integrity_check says %q and it holds %d workouts, want ok and every workout (%d)", integrity, workouts, want)
		}
	})

	t.Run("requires_admin_scope", func(t *testing.T) {
		o := newOwner(t)
		for _, scope := range []string{"read", "write"} {
			token := o.s.Token(t, o.cookie, o.csrf, scope+"-token", scope)
			if rec := o.s.Bearer(token, webtest.Request(http.MethodGet, "api/v1/backup", "")); rec.Code != http.StatusForbidden || webtest.ErrorCode(rec) != "forbidden" {
				t.Errorf("GET backup with a %s token answered %d %s, want 403 forbidden: a backup holds password hashes", scope, rec.Code, webtest.ErrorCode(rec))
			}
		}
		admin := o.s.Token(t, o.cookie, o.csrf, "admin-token", "admin")
		if rec := o.s.Bearer(admin, webtest.Request(http.MethodGet, "api/v1/backup", "")); rec.Code != http.StatusOK {
			t.Errorf("GET backup with an admin token answered %d %s, want 200", rec.Code, webtest.ErrorCode(rec))
		}
	})
}
