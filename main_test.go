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
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/spushjo/wtrain/internal/database"
	"github.com/spushjo/wtrain/internal/database/migrations"
)

const testBase = "/k3d9x2qv/"

// server is a `wtrain run` started in-process.
type server struct {
	addr   string
	stop   context.CancelFunc
	done   chan int
	stderr *lockedBuffer
}

// lockedBuffer is a bytes.Buffer the server goroutine writes while the test reads.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// startServer runs `wtrain run` and waits for its startup log line, which carries the bound address.
func startServer(t *testing.T, environ []string) *server {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	pr, pw := io.Pipe()
	s := &server{stop: cancel, done: make(chan int, 1), stderr: &lockedBuffer{}}
	go func() {
		s.done <- runCLI(ctx, []string{"run"}, environ, pw, s.stderr)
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
		{"v0.3.1", "1a2b3c4", "wtrain 0.3.1 (commit 1a2b3c4, schema 5)\n"},
		{"dev", "", "wtrain dev (commit unknown, schema 5)\n"},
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

// ownerRow is the owner's stored credentials and sessions, to see what a command changed.
type ownerRow struct {
	hash             string
	passwordChanged  sql.NullInt64
	updatedAt        int64
	sessions, owners int
}

func readOwner(t *testing.T, dataDir string) ownerRow {
	t.Helper()
	db, err := database.Open(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var r ownerRow
	err = db.QueryRow(`SELECT password_hash, password_changed_at_ms, updated_at_ms, (SELECT count(*) FROM auth_session), (SELECT count(*) FROM "user")
		FROM "user" WHERE username = 'owner'`).Scan(&r.hash, &r.passwordChanged, &r.updatedAt, &r.sessions, &r.owners)
	if err != nil {
		t.Fatalf("read the owner: %v", err)
	}
	return r
}

func TestCLI(t *testing.T) {
	t.Run("unknown_command_exits_2", func(t *testing.T) {
		for _, args := range [][]string{{"serve"}, {"admin", "nope"}, {"admin"}} {
			code, _, stderr := runCmd(t, nil, args...)
			if code != 2 || !strings.Contains(stderr, strings.Join(args, " ")) || !strings.Contains(stderr, "admin (init | reset-password | url)") {
				t.Errorf("wtrain %s: exit %d, stderr %q; want 2, the command named and the usage with every admin command", strings.Join(args, " "), code, stderr)
			}
		}
	})

	t.Run("admin_reset_password_deletes_sessions", func(t *testing.T) {
		env, dataDir := installed(t)
		db, err := database.Open(dataDir)
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.Exec(`UPDATE "user" SET password_changed_at_ms = 1797150000000`)
		for i := 1; err == nil && i <= 2; i++ {
			_, err = db.Exec(`INSERT INTO auth_session (id, user_id, token_sha256, csrf_token, created_at_ms, last_seen_at_ms, expires_at_ms, user_agent)
				SELECT ?, id, ?, ?, 1, 1, 9999999999999, '' FROM "user"`,
				fmt.Sprintf("019a0f3d-0000-7000-8000-00000000000%d", i), strings.Repeat(fmt.Sprint(i), 64), strings.Repeat("c", 43))
		}
		db.Close()
		if err != nil {
			t.Fatalf("plant a changed password and two live sessions: %v", err)
		}
		before := readOwner(t, dataDir)

		code, stdout, stderr := runCmd(t, env, "admin", "reset-password")
		if code != 0 {
			t.Fatalf("wtrain admin reset-password exited %d, want 0; stderr: %s", code, stderr)
		}
		m := passwordLine.FindStringSubmatch(stdout)
		if m == nil {
			t.Fatalf("admin reset-password printed %q, want the framed block with a new 20-character password", stdout)
		}
		after := readOwner(t, dataDir)
		if after.sessions != 0 {
			t.Errorf("%d sessions remain after reset-password, want every session deleted so a stolen cookie stops working", after.sessions)
		}
		if after.passwordChanged.Valid {
			t.Errorf("password_changed_at_ms is %d after reset-password, want null so the owner must change the new password", after.passwordChanged.Int64)
		}
		if after.hash == before.hash {
			t.Error("reset-password kept the old password hash")
		}
		s := startServer(t, env)
		if code := login(t, s, m[1]); code != http.StatusOK {
			t.Errorf("logging in with the printed password answered %d, want 200", code)
		}
	})

	t.Run("admin_reset_password_without_an_owner_exits_1", func(t *testing.T) {
		env, _ := serverEnv(t)
		code, stdout, stderr := runCmd(t, env, "admin", "reset-password")
		if code != 1 || !strings.Contains(stderr, "there is no owner yet") || strings.Contains(stdout, "Password:") {
			t.Errorf("reset-password before admin init: exit %d, stdout %q, stderr %q; want 1, no password and that there is no owner", code, stdout, stderr)
		}
	})

	t.Run("admin_init_with_an_owner_exits_1_and_changes_nothing", func(t *testing.T) {
		env, dataDir := installed(t)
		before := readOwner(t, dataDir)
		code, stdout, stderr := runCmd(t, env, "admin", "init")
		if code != 1 || !strings.Contains(stderr, "owner already exists") || strings.Contains(stdout, "Password:") {
			t.Errorf("a second admin init: exit %d, stdout %q, stderr %q; want 1, no credentials and that an owner already exists", code, stdout, stderr)
		}
		if after := readOwner(t, dataDir); after != before {
			t.Errorf("a refused admin init changed the owner: %+v, was %+v", after, before)
		}
	})

	t.Run("admin_url_prints_the_address_to_open", func(t *testing.T) {
		host, err := os.Hostname()
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct{ listen, want string }{
			{":8484", "http://" + host + ":8484/k3d9x2qv/\n"},
			{"0.0.0.0:8484", "http://" + host + ":8484/k3d9x2qv/\n"},
			{"[::]:8484", "http://" + host + ":8484/k3d9x2qv/\n"},
			{"192.168.1.20:8484", "http://192.168.1.20:8484/k3d9x2qv/\n"},
		} {
			dataDir := filepath.Join(t.TempDir(), "data")
			code, stdout, stderr := runCmd(t, []string{"WTRAIN_LISTEN=" + c.listen, "WTRAIN_BASE_PATH=/k3d9x2qv/", "WTRAIN_DATA_DIR=" + dataDir}, "admin", "url")
			if code != 0 || stdout != c.want {
				t.Errorf("admin url with WTRAIN_LISTEN=%s: exit %d, printed %q (stderr %q); want 0 and %q", c.listen, code, stdout, stderr, c.want)
			}
			if _, err := os.Stat(dataDir); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("admin url touched the data directory (stat: %v); it needs only the configuration", err)
			}
		}
	})
}

var passwordLine = regexp.MustCompile(`(?m)^\|  Password: (\S{20}) +\|$`)

// login posts the owner's credentials to the running server.
func login(t *testing.T, s *server, password string) int {
	t.Helper()
	resp, err := http.Post("http://"+s.addr+testBase+"api/v1/auth/login", "application/json",
		strings.NewReader(`{"username":"owner","password":"`+password+`"}`))
	if err != nil {
		t.Fatalf("POST login: %v", err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func TestAdminInit(t *testing.T) {
	t.Run("creates_the_owner_and_prints_the_credentials_once", func(t *testing.T) {
		env, _ := serverEnv(t)
		var stdout, stderr bytes.Buffer
		if code := runCLI(context.Background(), []string{"admin", "init"}, env, &stdout, &stderr); code != 0 {
			t.Fatalf("wtrain admin init exited %d, want 0; stderr: %s", code, stderr.String())
		}
		m := passwordLine.FindStringSubmatch(stdout.String())
		if m == nil || !strings.Contains(stdout.String(), "|  Username: owner ") || !strings.Contains(stdout.String(), "Open http://127.0.0.1:0"+testBase) {
			t.Fatalf("admin init printed %q, want a framed block with username owner, a 20-character password, then the URL", stdout.String())
		}
		s := startServer(t, env)
		if code := login(t, s, m[1]); code != http.StatusOK {
			t.Errorf("logging in with the printed password answered %d, want 200", code)
		}
		if strings.Contains(s.stderr.String(), "Password:") {
			t.Errorf("wtrain run printed new credentials although admin init created the owner:\n%s", s.stderr.String())
		}
	})
}

func TestRunOwnerAndSessions(t *testing.T) {
	t.Run("first_start_prints_the_owner_credentials_to_stderr", func(t *testing.T) {
		env, _ := serverEnv(t)
		s := startServer(t, env)
		m := passwordLine.FindStringSubmatch(s.stderr.String())
		if m == nil {
			t.Fatalf("the first start printed %q to stderr, want the framed owner credentials", s.stderr.String())
		}
		if code := login(t, s, m[1]); code != http.StatusOK {
			t.Errorf("logging in with the printed password answered %d, want 200", code)
		}
		s.stop()
		<-s.done
		again := startServer(t, env)
		if strings.Contains(again.stderr.String(), "Password:") {
			t.Errorf("the second start printed credentials again:\n%s", again.stderr.String())
		}
	})

	t.Run("start_deletes_expired_sessions", func(t *testing.T) {
		env, dataDir := serverEnv(t)
		var stdout bytes.Buffer
		if code := runCLI(context.Background(), []string{"admin", "init"}, env, &stdout, io.Discard); code != 0 {
			t.Fatalf("admin init exited %d", code)
		}
		db, err := database.Open(dataDir)
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.Exec(`INSERT INTO auth_session (id, user_id, token_sha256, csrf_token, created_at_ms, last_seen_at_ms, expires_at_ms, user_agent)
			SELECT '019a0f3d-0000-7000-8000-000000000001', id, ?, ?, 1, 1, 2, '' FROM user`, strings.Repeat("a", 64), strings.Repeat("c", 43))
		db.Close()
		if err != nil {
			t.Fatalf("plant an expired session: %v", err)
		}
		startServer(t, env)
		db, err = database.Open(dataDir)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		var n int
		if err := db.QueryRow("SELECT count(*) FROM auth_session").Scan(&n); err != nil || n != 0 {
			t.Errorf("%d expired sessions remain after start (err %v), want the start-up sweep to delete them", n, err)
		}
	})
}

var tokenLine = regexp.MustCompile(`^wtr_[A-Za-z0-9_-]{43}\n$`)

func runTokenCreate(t *testing.T, env []string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = runCLI(context.Background(), append([]string{"token", "create"}, args...), env, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestTokenCreate(t *testing.T) {
	t.Run("prints_token_once", func(t *testing.T) {
		env, dataDir := serverEnv(t)
		if code := runCLI(context.Background(), []string{"admin", "init"}, env, io.Discard, io.Discard); code != 0 {
			t.Fatalf("admin init exited %d", code)
		}
		code, stdout, stderr := runTokenCreate(t, env, "--name", "ci", "--scopes", "read", "--expires", "2099-01-01")
		if code != 0 || !tokenLine.MatchString(stdout) {
			t.Fatalf("token create exited %d and printed %q (stderr %q), want 0 and only a wtr_ token with a newline", code, stdout, stderr)
		}
		db, err := database.Open(dataDir)
		if err != nil {
			t.Fatal(err)
		}
		var name, scopes string
		var expires int64
		err = db.QueryRow("SELECT name, scopes, expires_at_ms FROM api_token").Scan(&name, &scopes, &expires)
		db.Close()
		if err != nil || name != "ci" || scopes != "read" || expires != time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli() {
			t.Errorf("stored token %q scopes %q expiring %d (err %v), want ci, read, 2099-01-01 00:00 UTC", name, scopes, expires, err)
		}

		s := startServer(t, env)
		req, _ := http.NewRequest(http.MethodGet, "http://"+s.addr+testBase+"api/v1/openapi.json", nil)
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(stdout))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("the printed token got %d from openapi.json, want 200 (scope read)", resp.StatusCode)
		}
		if strings.Contains(s.stderr.String(), strings.TrimSpace(stdout)) {
			t.Errorf("the server logged the token")
		}
	})

	t.Run("refuses_what_it_cannot_create", func(t *testing.T) {
		env, _ := serverEnv(t)
		if code, _, stderr := runTokenCreate(t, env, "--name", "ci", "--scopes", "read"); code != 1 || !strings.Contains(stderr, "no owner") {
			t.Errorf("token create without an owner exited %d with %q, want 1 and that there is no owner", code, stderr)
		}
		if code := runCLI(context.Background(), []string{"admin", "init"}, env, io.Discard, io.Discard); code != 0 {
			t.Fatalf("admin init exited %d", code)
		}
		if code, _, _ := runTokenCreate(t, env, "--name", "ci", "--scopes", "read"); code != 0 {
			t.Fatalf("the first token create exited %d", code)
		}
		for _, tc := range []struct {
			name   string
			args   []string
			code   int
			stderr string
		}{
			{"taken_name", []string{"--name", "ci", "--scopes", "write"}, 1, "name not_unique"},
			{"unknown_scope", []string{"--name", "ci2", "--scopes", "read,root"}, 2, "scopes invalid_format"},
			{"no_name", []string{"--scopes", "read"}, 2, "name required"},
			{"no_scopes", []string{"--name", "ci2"}, 2, "scopes required"},
			{"unknown_flag", []string{"--name", "ci2", "--scopes", "read", "--owner", "x"}, 2, "not defined: -owner"},
			{"unreadable_expiry", []string{"--name", "ci2", "--scopes", "read", "--expires", "next week"}, 2, "YYYY-MM-DD"},
			{"past_expiry", []string{"--name", "ci2", "--scopes", "read", "--expires", "2020-01-01"}, 2, "expires_at too_early"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				code, stdout, stderr := runTokenCreate(t, env, tc.args...)
				if code != tc.code || stdout != "" || !strings.Contains(stderr, tc.stderr) {
					t.Errorf("token create %q exited %d, stdout %q, stderr %q; want %d, nothing on stdout and %q on stderr",
						tc.args, code, stdout, stderr, tc.code, tc.stderr)
				}
			})
		}
	})
}

func runCmd(t *testing.T, env []string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = runCLI(context.Background(), args, env, &out, &errOut)
	return code, out.String(), errOut.String()
}

// installed is a stopped installation with its owner, as `wtrain admin init` leaves it.
func installed(t *testing.T) (env []string, dataDir string) {
	t.Helper()
	env, dataDir = serverEnv(t)
	if code, _, stderr := runCmd(t, env, "admin", "init"); code != 0 {
		t.Fatalf("admin init exited %d: %s", code, stderr)
	}
	return env, dataDir
}

// dbFacts reads a database file's integrity check, schema version and number of users.
func dbFacts(t *testing.T, path string) (integrity string, schema, users int) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	err = db.QueryRow("PRAGMA integrity_check").Scan(&integrity)
	if err == nil {
		err = db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migration").Scan(&schema)
	}
	if err == nil {
		err = db.QueryRow(`SELECT COUNT(*) FROM "user"`).Scan(&users)
	}
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return integrity, schema, users
}

func TestBackupCommand(t *testing.T) {
	t.Run("the_15th_run_with_keep_14_removes_the_oldest", func(t *testing.T) {
		env, dataDir := installed(t)
		dir := filepath.Join(dataDir, "backups")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		// The 14 earlier daily runs, oldest first.
		for day := 1; day <= 14; day++ {
			name := fmt.Sprintf("wtrain-backup-202611%02dT031700.db", day)
			if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if code, _, stderr := runCmd(t, env, "backup", "--dir", dir, "--keep", "14"); code != 0 {
			t.Fatalf("backup --dir --keep 14 exited %d: %s", code, stderr)
		}
		kept, _ := filepath.Glob(filepath.Join(dir, "wtrain-backup-*.db"))
		if len(kept) != 14 || slices.Contains(kept, filepath.Join(dir, "wtrain-backup-20261101T031700.db")) {
			t.Fatalf("after the 15th run %s holds %v, want 14 backups without the oldest (Nov 1)", dir, kept)
		}
		newest := kept[len(kept)-1]
		if integrity, schema, users := dbFacts(t, newest); integrity != "ok" || schema != migrations.Latest() || users != 1 {
			t.Errorf("the new backup %s says %q, schema v%d, %d users; want ok, v%d and the owner", newest, integrity, schema, users, migrations.Latest())
		}
	})

	t.Run("out_writes_one_file", func(t *testing.T) {
		env, _ := installed(t)
		out := filepath.Join(t.TempDir(), "file.db")
		if code, _, stderr := runCmd(t, env, "backup", "--out", out); code != 0 {
			t.Fatalf("backup --out exited %d: %s", code, stderr)
		}
		if integrity, _, users := dbFacts(t, out); integrity != "ok" || users != 1 {
			t.Errorf("the --out backup says %q with %d users, want ok and the owner", integrity, users)
		}
		if code, _, _ := runCmd(t, env, "backup", "--out", out); code != 1 {
			t.Errorf("backup --out over an existing file exited %d, want 1: it must not overwrite", code)
		}
	})

	t.Run("refuses_unclear_arguments_with_2", func(t *testing.T) {
		env, _ := installed(t)
		for _, args := range [][]string{
			{},
			{"--dir", "x"},
			{"--dir", "x", "--keep", "0"},
			{"--out", "x", "--dir", "y", "--keep", "3"},
			{"--out", "x", "--keep", "3"},
			{"--out", "x", "extra"},
		} {
			if code, _, _ := runCmd(t, env, append([]string{"backup"}, args...)...); code != 2 {
				t.Errorf("backup %q exited %d, want 2: the usage is --out FILE or --dir DIR --keep N", args, code)
			}
		}
	})
}

// schemaV1Backup is a backup file of a database at the first migration, older than this binary.
func schemaV1Backup(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	db, err := database.Open(dir)
	if err == nil {
		err = database.Migrate(context.Background(), db, migrations.All()[:1], "0.1.0", filepath.Join(dir, "backups"))
	}
	if err == nil {
		err = db.Close()
	}
	if err != nil {
		t.Fatalf("prepare a v1 backup: %v", err)
	}
	return filepath.Join(dir, "wtrain.db")
}

func TestRestoreCommand(t *testing.T) {
	t.Run("replaces_the_database_and_migrates_it", func(t *testing.T) {
		env, dataDir := installed(t)
		if code, _, stderr := runCmd(t, env, "restore", schemaV1Backup(t)); code != 0 {
			t.Fatalf("restore exited %d: %s", code, stderr)
		}
		if integrity, schema, users := dbFacts(t, filepath.Join(dataDir, "wtrain.db")); integrity != "ok" || schema != migrations.Latest() || users != 0 {
			t.Errorf("the restored database says %q, schema v%d, %d users; want ok, migrated to v%d, and the backup's no users",
				integrity, schema, users, migrations.Latest())
		}
		moved, _ := filepath.Glob(filepath.Join(dataDir, "backups", "wtrain-before-restore-*.db"))
		if len(moved) != 1 {
			t.Fatalf("backups holds %v, want the replaced database as wtrain-before-restore-<ts>.db", moved)
		}
		if _, _, users := dbFacts(t, moved[0]); users != 1 {
			t.Errorf("the kept database %s has %d users, want the replaced installation's owner", moved[0], users)
		}
	})

	t.Run("refuses_while_the_server_runs", func(t *testing.T) {
		env, dataDir := installed(t)
		startServer(t, env)
		code, _, stderr := runCmd(t, env, "restore", schemaV1Backup(t))
		if code != 1 || !strings.Contains(stderr, "stop the service") {
			t.Errorf("restore under a running server exited %d with %q, want 1 and to stop the service first", code, stderr)
		}
		if moved, _ := filepath.Glob(filepath.Join(dataDir, "backups", "wtrain-before-restore-*")); len(moved) != 0 {
			t.Errorf("a refused restore moved the database aside: %v", moved)
		}
	})

	t.Run("newer_schema_exits_4", func(t *testing.T) {
		env, _ := installed(t)
		file := schemaV1Backup(t)
		db, err := sql.Open("sqlite", file)
		if err == nil {
			_, err = db.Exec("INSERT INTO schema_migration (version, name, applied_at_ms, binary_version) VALUES (?, 'future', 1, '9.9.9')",
				migrations.Latest()+1)
			db.Close()
		}
		if err != nil {
			t.Fatal(err)
		}
		if code, _, stderr := runCmd(t, env, "restore", file); code != 4 || !strings.Contains(stderr, "newer than this binary") {
			t.Errorf("restoring a newer schema exited %d with %q, want 4 and the newer-schema message", code, stderr)
		}
	})

	t.Run("needs_one_file", func(t *testing.T) {
		env, _ := installed(t)
		for _, args := range [][]string{{"restore"}, {"restore", "a.db", "b.db"}} {
			if code, _, _ := runCmd(t, env, args...); code != 2 {
				t.Errorf("%q exited %d, want 2", args, code)
			}
		}
	})
}
