package backupsvc_test

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/spushjo/wtrain/internal/database"
	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/database/migrations"
	"github.com/spushjo/wtrain/internal/service/backupsvc"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/servicetest"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
)

// 2026-12-13 08:20:00 UTC, the fixture's clock.
var now = time.UnixMilli(1797150000000).UTC()

// fixtureWorkouts is reference.json's fixture.counts.workouts.
func fixtureWorkouts(t *testing.T) int {
	t.Helper()
	var ref struct {
		Fixture struct {
			Counts struct {
				Workouts int `json:"workouts"`
			} `json:"counts"`
		} `json:"fixture"`
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "tools", "reference", "expected", "reference.json"))
	if err == nil {
		err = json.Unmarshal(raw, &ref)
	}
	if err != nil {
		t.Fatalf("read reference.json: %v", err)
	}
	return ref.Fixture.Counts.Workouts
}

// inspect opens a backup file on its own and reports its integrity check and its number of workouts.
func inspect(t *testing.T, path string) (integrity string, workouts int) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		t.Fatalf("open the backup %s: %v", path, err)
	}
	defer db.Close()
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil {
		t.Fatalf("integrity_check of %s: %v", path, err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM workout").Scan(&workouts); err != nil {
		t.Fatalf("count the workouts of %s: %v", path, err)
	}
	return integrity, workouts
}

func TestBackup(t *testing.T) {
	t.Run("vacuum_into_is_consistent", func(t *testing.T) {
		db := dbtest.InitDB(t)
		clock := func() time.Time { return now }
		owner := dbtest.CreateUser(t, db, "owner")
		servicetest.SeedHistory(t, servicetest.Services{Exercises: exercisesvc.New(db, clock), Workouts: workoutsvc.New(db, clock)}, owner)
		dir := t.TempDir()

		snap, err := backupsvc.New(db, dir, clock).Download(t.Context())
		if err != nil {
			t.Fatalf("the download's snapshot failed: %v", err)
		}
		if want := "wtrain-backup-20261213T082000.db"; snap.Name != want {
			t.Errorf("the backup is named %q, want %q (the UTC instant, 04-api.md)", snap.Name, want)
		}
		copied := filepath.Join(t.TempDir(), "downloaded.db")
		body, err := io.ReadAll(snap)
		if err == nil {
			err = os.WriteFile(copied, body, 0o600)
		}
		if err != nil {
			t.Fatalf("read the snapshot: %v", err)
		}
		if int64(len(body)) != snap.Size {
			t.Errorf("the snapshot announces %d bytes but holds %d: Content-Length would cut the download", snap.Size, len(body))
		}
		integrity, workouts := inspect(t, copied)
		if integrity != "ok" || workouts != fixtureWorkouts(t) {
			t.Errorf("the backup's integrity_check says %q and it holds %d workouts, want ok and every workout (%d)",
				integrity, workouts, fixtureWorkouts(t))
		}
		if err := snap.Close(); err != nil {
			t.Fatalf("close the snapshot: %v", err)
		}
		if left, _ := os.ReadDir(dir); len(left) != 0 {
			t.Errorf("after the download %s still holds %v; each download's copy must be removed", dir, left)
		}
	})

	t.Run("the_15th_daily_backup_removes_the_oldest", func(t *testing.T) {
		db := dbtest.InitDB(t)
		day := now
		svc := backupsvc.New(db, t.TempDir(), func() time.Time { return day })
		var written []string
		for range 15 {
			path, err := svc.Rotate(t.Context(), 14)
			if err != nil {
				t.Fatalf("backup on %s: %v", day.Format(time.DateOnly), err)
			}
			written = append(written, path)
			day = day.AddDate(0, 0, 1)
		}
		if _, err := os.Stat(written[0]); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the first backup %s is still there after the 15th (stat: %v); --keep 14 must remove the oldest", written[0], err)
		}
		for _, path := range written[1:] {
			if integrity, _ := inspect(t, path); integrity != "ok" {
				t.Errorf("kept backup %s fails integrity_check: %s", path, integrity)
			}
		}
	})

	t.Run("prunes_only_its_own_backups", func(t *testing.T) {
		db := dbtest.InitDB(t)
		dir := t.TempDir()
		others := []string{"wtrain-pre-v1-20200101T000000.db", "wtrain-before-restore-20200101T000000.db", "notes.txt"}
		for _, name := range others {
			if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := backupsvc.New(db, dir, func() time.Time { return now }).Rotate(t.Context(), 1); err != nil {
			t.Fatalf("backup: %v", err)
		}
		for _, name := range others {
			if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
				t.Errorf("--keep removed %s, which is not a scheduled backup: %v", name, err)
			}
		}
	})
}

// dataDir is a stopped installation: a migrated wtrain.db with one workout-free owner, closed.
func dataDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "data")
	db, err := database.Open(dir)
	if err == nil {
		err = database.Migrate(t.Context(), db, migrations.All(), "test", filepath.Join(dir, "backups"))
	}
	if err == nil {
		err = db.Close()
	}
	if err != nil {
		t.Fatalf("prepare the data directory: %v", err)
	}
	return dir
}

// seededBackup is a backup file of an installation holding the fixture history; change edits it before the copy.
func seededBackup(t *testing.T, change string) string {
	t.Helper()
	db := dbtest.InitDB(t)
	clock := func() time.Time { return now }
	owner := dbtest.CreateUser(t, db, "owner")
	servicetest.SeedHistory(t, servicetest.Services{Exercises: exercisesvc.New(db, clock), Workouts: workoutsvc.New(db, clock)}, owner)
	if change != "" {
		if err := db.Exec(change).Error; err != nil {
			t.Fatalf("%s: %v", change, err)
		}
	}
	path := filepath.Join(t.TempDir(), "wtrain-backup.db")
	if err := backupsvc.New(db, t.TempDir(), clock).WriteFile(t.Context(), path); err != nil {
		t.Fatalf("write the backup: %v", err)
	}
	return path
}

// wantUntouched checks that a refused restore left the installation as it was.
func wantUntouched(t *testing.T, dir string) {
	t.Helper()
	if integrity, workouts := inspect(t, filepath.Join(dir, "wtrain.db")); integrity != "ok" || workouts != 0 {
		t.Errorf("after a refused restore wtrain.db says %q with %d workouts, want the untouched empty database", integrity, workouts)
	}
	if moved, _ := filepath.Glob(filepath.Join(dir, "backups", "wtrain-before-restore-*")); len(moved) != 0 {
		t.Errorf("a refused restore moved the database aside: %v", moved)
	}
}

func TestRestore(t *testing.T) {
	t.Run("refuses_newer_schema", func(t *testing.T) {
		dir := dataDir(t)
		newer := migrations.Latest() + 1
		file := seededBackup(t, fmt.Sprintf(
			"INSERT INTO schema_migration (version, name, applied_at_ms, binary_version) VALUES (%d, 'future', 1, '9.9.9')", newer))
		_, err := backupsvc.Restore(t.Context(), dir, file, now)
		var e *database.NewerSchemaError
		if !errors.As(err, &e) || e.Database != newer || e.Binary != migrations.Latest() {
			t.Errorf("restoring a v%d backup into a v%d binary gave %v, want NewerSchemaError (exit 4)", newer, migrations.Latest(), err)
		}
		wantUntouched(t, dir)
	})

	t.Run("refuses_a_damaged_file", func(t *testing.T) {
		dir := dataDir(t)
		file := seededBackup(t, "")
		db, err := sql.Open("sqlite", file)
		if err != nil {
			t.Fatal(err)
		}
		var root, pageSize int
		err = db.QueryRow("SELECT rootpage FROM sqlite_schema WHERE type = 'index' AND tbl_name = 'workout' LIMIT 1").Scan(&root)
		if err == nil {
			err = db.QueryRow("PRAGMA page_size").Scan(&pageSize)
		}
		db.Close()
		if err != nil {
			t.Fatalf("find an index of workout: %v", err)
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		// A zeroed index page is what a failing disk leaves: the file opens and the tables still read.
		clear(raw[(root-1)*pageSize : root*pageSize])
		if err := os.WriteFile(file, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := backupsvc.Restore(t.Context(), dir, file, now); err == nil {
			t.Errorf("a backup with a damaged page was restored; integrity_check must refuse it")
		}
		wantUntouched(t, dir)
	})

	t.Run("refuses_while_the_database_is_open", func(t *testing.T) {
		dir := dataDir(t)
		server, err := database.Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		if _, err := database.SchemaVersion(t.Context(), server); err != nil {
			t.Fatal(err)
		}
		_, err = backupsvc.Restore(t.Context(), dir, seededBackup(t, ""), now)
		if !errors.Is(err, database.ErrInUse) {
			t.Errorf("restoring under an open database gave %v, want ErrInUse: the server must be stopped first", err)
		}
		server.Close()
		wantUntouched(t, dir)
	})

	t.Run("replaces_the_database_and_keeps_the_old_one", func(t *testing.T) {
		dir := dataDir(t)
		moved, err := backupsvc.Restore(t.Context(), dir, seededBackup(t, ""), now)
		if err != nil {
			t.Fatalf("restore: %v", err)
		}
		if want := filepath.Join(dir, "backups", "wtrain-before-restore-20261213T082000.db"); moved != want {
			t.Errorf("the replaced database went to %s, want %s", moved, want)
		}
		if integrity, workouts := inspect(t, moved); integrity != "ok" || workouts != 0 {
			t.Errorf("the kept database says %q with %d workouts, want the replaced empty one", integrity, workouts)
		}
		restored := filepath.Join(dir, "wtrain.db")
		if integrity, workouts := inspect(t, restored); integrity != "ok" || workouts != fixtureWorkouts(t) {
			t.Errorf("the restored database says %q with %d workouts, want ok and the backup's %d", integrity, workouts, fixtureWorkouts(t))
		}
		info, err := os.Stat(restored)
		// Windows has no Unix permission bits; there Stat always reports 0666.
		if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
			t.Errorf("the restored database has mode %v (err %v), want 0600: it holds password hashes", info.Mode().Perm(), err)
		}
	})
}
