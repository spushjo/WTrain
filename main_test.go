package main

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/spushjo/wtrain/internal/database"
	"github.com/spushjo/wtrain/internal/database/migrations"
)

const testBase = "/k3d9x2qv/"

// server is a `wtrain run` started in-process.
type server struct {
	addr string
	stop context.CancelFunc
	done chan int
}

// startServer runs `wtrain run` and waits for its startup log line, which carries the bound address.
func startServer(t *testing.T, environ []string) *server {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	pr, pw := io.Pipe()
	s := &server{stop: cancel, done: make(chan int, 1)}
	go func() {
		s.done <- runCLI(ctx, []string{"run"}, environ, pw, io.Discard)
		pw.Close()
	}()
	started := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(pr)
		for sc.Scan() {
			var line struct{ Msg, Listen string }
			if json.Unmarshal(sc.Bytes(), &line) == nil && line.Msg == "wtrain started" {
				started <- line.Listen
			}
		}
	}()
	select {
	case s.addr = <-started:
	case code := <-s.done:
		t.Fatalf("wtrain run exited with %d before it started serving", code)
	case <-time.After(10 * time.Second):
		t.Fatal("wtrain run did not log its start within 10 s")
	}
	t.Cleanup(cancel)
	return s
}

func serverEnv(t *testing.T) (env []string, dataDir string) {
	dataDir = filepath.Join(t.TempDir(), "data")
	return []string{"WTRAIN_DATA_DIR=" + dataDir, "WTRAIN_BASE_PATH=" + testBase, "WTRAIN_LISTEN=127.0.0.1:0"}, dataDir
}

func TestRunCommand(t *testing.T) {
	t.Run("first_start_creates_database_and_serves_under_base_path", func(t *testing.T) {
		env, dataDir := serverEnv(t)
		s := startServer(t, env)

		dbPath := filepath.Join(dataDir, "wtrain.db")
		info, err := os.Stat(dbPath)
		if err != nil {
			t.Fatalf("wtrain run did not create wtrain.db: %v", err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
			t.Errorf("wtrain.db mode = %o, want 600", info.Mode().Perm())
		}
		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			t.Fatalf("reopen wtrain.db: %v", err)
		}
		defer db.Close()
		var mode string
		if err := db.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil || mode != "wal" {
			t.Errorf("journal_mode = %q (err %v), want wal: the run did not open with the DSN pragmas", mode, err)
		}
		var n int
		if err := db.QueryRow("SELECT count(*) FROM schema_migration").Scan(&n); err != nil {
			t.Errorf("schema_migration missing after start: %v", err)
		}

		resp, err := http.Get("http://" + s.addr + testBase + "healthz")
		if err != nil {
			t.Fatalf("GET healthz: %v", err)
		}
		var health struct {
			Status        string
			Version       string
			SchemaVersion *int `json:"schema_version"`
		}
		err = json.NewDecoder(resp.Body).Decode(&health)
		resp.Body.Close()
		if err != nil {
			t.Fatalf("healthz body is not JSON: %v", err)
		}
		if resp.StatusCode != http.StatusOK || health.Status != "ok" || health.Version != "dev" || health.SchemaVersion == nil || *health.SchemaVersion != migrations.Latest() {
			t.Errorf("healthz = %d %+v, want 200 ok, version dev, schema_version %d", resp.StatusCode, health, migrations.Latest())
		}

		resp, err = http.Get("http://" + s.addr + testBase + "anything/deep")
		if err != nil {
			t.Fatalf("GET deep SPA path: %v", err)
		}
		page, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		// The stub writes <base href="/">, a Vite build <base href="/" />; either may be embedded.
		if resp.StatusCode != http.StatusOK || !bytes.Contains(page, []byte(`<base href="`+testBase+`"`)) {
			t.Errorf("deep SPA path = %d, want the embedded index.html with base href %s:\n%s", resp.StatusCode, testBase, page)
		}
	})

	t.Run("stops_within_10s_when_cancelled", func(t *testing.T) {
		env, _ := serverEnv(t)
		s := startServer(t, env)
		s.stop()
		select {
		case code := <-s.done:
			if code != 0 {
				t.Errorf("wtrain run exited %d after a stop signal, want 0", code)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("wtrain run still running 10 s after a stop signal")
		}
		if conn, err := net.DialTimeout("tcp", s.addr, time.Second); err == nil {
			conn.Close()
			t.Error("the listener still accepts connections after shutdown")
		}
	})

	t.Run("invalid_base_path_exits_2", func(t *testing.T) {
		var stderr bytes.Buffer
		code := runCLI(context.Background(), []string{"run"}, []string{"WTRAIN_BASE_PATH=k3d9x2qv", "WTRAIN_DATA_DIR=" + t.TempDir()}, io.Discard, &stderr)
		if code != 2 {
			t.Errorf("exit code = %d, want 2", code)
		}
		if msg := stderr.String(); !strings.Contains(msg, "WTRAIN_BASE_PATH") || !strings.Contains(msg, `must start and end with "/"`) {
			t.Errorf("stderr %q does not say which variable is invalid and why", msg)
		}
	})

	t.Run("healthz_is_503_when_the_database_file_is_unreadable", func(t *testing.T) {
		env, dataDir := serverEnv(t)
		s := startServer(t, env)
		garbage := bytes.Repeat([]byte{0xAB}, 8192)
		for _, name := range []string{"wtrain.db", "wtrain.db-wal"} {
			if err := os.WriteFile(filepath.Join(dataDir, name), garbage, 0o600); err != nil {
				t.Fatalf("damage %s under the running server: %v", name, err)
			}
		}
		resp, err := http.Get("http://" + s.addr + testBase + "healthz")
		if err != nil {
			t.Fatalf("GET healthz: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("healthz with an unreadable database file = %d, want 503", resp.StatusCode)
		}
		s.stop()
		<-s.done
	})

	t.Run("newer_schema_exits_4", func(t *testing.T) {
		env, dataDir := serverEnv(t)
		db, err := database.Open(dataDir)
		if err != nil {
			t.Fatalf("open data directory: %v", err)
		}
		future := []database.Migration{{Version: 7, Name: "future", Up: func(*sql.Tx) error { return nil }}}
		err = database.Migrate(context.Background(), db, future, "9.0.0", filepath.Join(dataDir, "backups"))
		db.Close()
		if err != nil {
			t.Fatalf("bring the database to v7: %v", err)
		}
		var stdout bytes.Buffer
		code := runCLI(context.Background(), []string{"run"}, env, &stdout, io.Discard)
		if code != 4 {
			t.Errorf("wtrain run on a v7 database with a v%d binary exited %d, want 4", migrations.Latest(), code)
		}
		if want := fmt.Sprintf("database schema v7 is newer than this binary (v%d)", migrations.Latest()); !strings.Contains(stdout.String(), want) {
			t.Errorf("log %q does not say %q", stdout.String(), want)
		}
	})
}

func TestMigrateFailureExitCodes(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"backup_failed_is_3", fmt.Errorf("%w: read-only file system", database.ErrBackupFailed), 3},
		{"newer_schema_is_4", &database.NewerSchemaError{Database: 7, Binary: 3}, 4},
		{"failed_migration_is_1", errors.New("migration 0002_add_rir: no such table"), 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := migrateExitCode(fmt.Errorf("open and migrate: %w", c.err)); got != c.want {
				t.Errorf("exit code for %v = %d, want %d (06-architecture.md, \"Management CLI\")", c.err, got, c.want)
			}
		})
	}
}

func TestHealthcheckCommand(t *testing.T) {
	t.Run("exit_code_follows_server", func(t *testing.T) {
		env, _ := serverEnv(t)
		s := startServer(t, env)
		clientEnv := append(env, "WTRAIN_LISTEN="+s.addr)

		if code := runCLI(context.Background(), []string{"healthcheck"}, clientEnv, io.Discard, io.Discard); code != 0 {
			t.Errorf("healthcheck against a running server exited %d, want 0", code)
		}
		wrongBase := append(clientEnv, "WTRAIN_BASE_PATH=/other/")
		if code := runCLI(context.Background(), []string{"healthcheck"}, wrongBase, io.Discard, io.Discard); code != 1 {
			t.Errorf("healthcheck under the wrong base path exited %d, want 1", code)
		}
		s.stop()
		<-s.done
		if code := runCLI(context.Background(), []string{"healthcheck"}, clientEnv, io.Discard, io.Discard); code != 1 {
			t.Errorf("healthcheck with the server stopped exited %d, want 1", code)
		}
	})
}

func TestHealthcheckURL(t *testing.T) {
	cases := []struct {
		listen, base string
		tls          bool
		want         string
	}{
		{":8484", "/", false, "http://127.0.0.1:8484/healthz"},
		{"0.0.0.0:8484", testBase, false, "http://127.0.0.1:8484/k3d9x2qv/healthz"},
		{"[::]:8484", "/", true, "https://[::1]:8484/healthz"},
		{"192.0.2.7:443", "/", true, "https://192.0.2.7:443/healthz"},
	}
	for _, c := range cases {
		if got := healthcheckURL(c.listen, c.base, c.tls); got != c.want {
			t.Errorf("healthcheckURL(%q, %q, tls %v) = %q, want %q", c.listen, c.base, c.tls, got, c.want)
		}
	}
}

func TestVersionCommand(t *testing.T) {
	saved := [2]string{version, commit}
	t.Cleanup(func() { version, commit = saved[0], saved[1] })

	for _, c := range []struct{ version, commit, want string }{
		{"v0.3.1", "1a2b3c4", "wtrain 0.3.1 (commit 1a2b3c4, schema 1)\n"},
		{"dev", "", "wtrain dev (commit unknown, schema 1)\n"},
	} {
		version, commit = c.version, c.commit
		var out bytes.Buffer
		if code := runCLI(context.Background(), []string{"version"}, nil, &out, io.Discard); code != 0 {
			t.Errorf("wtrain version exited %d, want 0", code)
		}
		if out.String() != c.want {
			t.Errorf("version %q commit %q printed %q, want %q", c.version, c.commit, out.String(), c.want)
		}
	}
}

func TestUnknownCommandExits2(t *testing.T) {
	var stderr bytes.Buffer
	if code := runCLI(context.Background(), []string{"serve"}, nil, io.Discard, &stderr); code != 2 || !strings.Contains(stderr.String(), "serve") {
		t.Errorf("unknown command: exit %d, stderr %q; want 2 and the command named", code, stderr.String())
	}
}
