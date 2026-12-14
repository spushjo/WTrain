package database

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestOpen(t *testing.T) {
	t.Run("creates_private_file_with_dsn_pragmas", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "data")
		db, err := Open(dir)
		if err != nil {
			t.Fatalf("open in an empty data directory: %v", err)
		}
		defer db.Close()

		info, err := os.Stat(filepath.Join(dir, "wtrain.db"))
		if err != nil {
			t.Fatalf("wtrain.db was not created: %v", err)
		}
		// Windows has no Unix permission bits; CI runs this assertion on Linux.
		if runtime.GOOS != "windows" {
			if mode := info.Mode().Perm(); mode != 0o600 {
				t.Errorf("wtrain.db mode = %o, want 600", mode)
			}
			if d, _ := os.Stat(dir); d.Mode().Perm() != 0o700 {
				t.Errorf("data directory mode = %o, want 700", d.Mode().Perm())
			}
		}

		pragmas := []struct {
			name string
			want string
		}{
			{"journal_mode", "wal"},
			{"foreign_keys", "1"},
			{"busy_timeout", "5000"},
			{"synchronous", "1"}, // NORMAL
		}
		for _, p := range pragmas {
			var got string
			if err := db.QueryRow("PRAGMA " + p.name).Scan(&got); err != nil {
				t.Fatalf("read PRAGMA %s: %v", p.name, err)
			}
			if got != p.want {
				t.Errorf("PRAGMA %s = %q, want %q", p.name, got, p.want)
			}
		}
	})
}
