// Command wtrain is the WTrain server and its management CLI (06-architecture.md, "Management CLI").
package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // IANA zones on hosts without a zone database (06-architecture.md, "Build")

	"github.com/spushjo/wtrain/internal/config"
	"github.com/spushjo/wtrain/internal/database"
	"github.com/spushjo/wtrain/internal/database/migrations"
	"github.com/spushjo/wtrain/internal/service/authsvc"
	"github.com/spushjo/wtrain/internal/service/profilesvc"
	"github.com/spushjo/wtrain/internal/service/tokensvc"
	"github.com/spushjo/wtrain/internal/web"
	"github.com/spushjo/wtrain/internal/web/middleware"
)

// Set with -ldflags "-X main.version=… -X main.commit=…".
var (
	version = "dev"
	commit  = ""
)

const (
	exitOK           = 0
	exitFailed       = 1
	exitInvalid      = 2
	exitBackupFailed = 3
	exitSchemaNewer  = 4
)

const usage = "usage: wtrain [run | migrate | admin init | version | healthcheck]"

func main() {
	os.Exit(cli(os.Args[1:]))
}

// cli turns SIGINT and SIGTERM into a graceful stop of runCLI.
func cli(args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runCLI(ctx, args, os.Environ(), os.Stdout, os.Stderr)
}

func runCLI(ctx context.Context, args, environ []string, stdout, stderr io.Writer) int {
	cmd := "run"
	if len(args) > 0 {
		cmd = args[0]
	}
	if cmd == "admin" && len(args) > 1 && args[1] == "init" {
		cmd, args = "admin init", args[1:]
	}
	if len(args) > 1 {
		fmt.Fprintf(stderr, "wtrain %s: unexpected arguments %q\n%s\n", cmd, args[1:], usage)
		return exitInvalid
	}
	if cmd == "version" {
		fmt.Fprintf(stdout, "wtrain %s (commit %s, schema %d)\n", buildVersion(), buildCommit(), migrations.Latest())
		return exitOK
	}
	if cmd != "run" && cmd != "migrate" && cmd != "admin init" && cmd != "healthcheck" {
		fmt.Fprintf(stderr, "wtrain: unknown command %q\n%s\n", cmd, usage)
		return exitInvalid
	}

	cfg, err := config.Load(environ)
	if err != nil {
		fmt.Fprintf(stderr, "wtrain: invalid configuration: %v\n", err)
		return exitInvalid
	}
	if cmd == "healthcheck" {
		return healthcheck(ctx, cfg, stderr)
	}

	log := newLogger(cfg, stdout)
	slog.SetDefault(log)
	for _, name := range config.UnknownVars(environ) {
		log.Warn("unknown environment variable, ignored", "name", name)
	}
	db, err := openAndMigrate(ctx, cfg, log)
	if err != nil {
		log.Error("database", "err", err)
		return migrateExitCode(err)
	}
	defer db.Close()
	if cmd == "migrate" {
		return exitOK
	}
	gdb, err := database.Gorm(db)
	if err != nil {
		log.Error("database", "err", err)
		return exitFailed
	}
	auth := authsvc.New(gdb, time.Now)
	if cmd == "admin init" {
		return adminInit(ctx, cfg, auth, stdout, stderr)
	}
	if err := createOwnerIfMissing(ctx, cfg, auth, stderr); err != nil {
		log.Error("create the owner", "err", err)
		return exitFailed
	}
	if err := serve(ctx, cfg, db, auth, profilesvc.New(gdb, time.Now), tokensvc.New(gdb, time.Now), log); err != nil {
		log.Error("server", "err", err)
		return exitFailed
	}
	return exitOK
}

// adminInit creates the owner and prints the credentials to the terminal, never to a log (06, "Authentication and security").
func adminInit(ctx context.Context, cfg config.Config, auth *authsvc.Service, stdout, stderr io.Writer) int {
	password, err := auth.CreateOwner(ctx)
	if err != nil {
		fmt.Fprintf(stderr, "wtrain admin init: %v\n", err)
		return exitFailed
	}
	printCredentials(stdout, password, baseURL(cfg.Listen, cfg.BasePath, cfg.TLS()))
	return exitOK
}

// createOwnerIfMissing creates the owner on a first start and prints the credentials once to stderr.
func createOwnerIfMissing(ctx context.Context, cfg config.Config, auth *authsvc.Service, stderr io.Writer) error {
	password, err := auth.CreateOwner(ctx)
	if errors.Is(err, authsvc.ErrOwnerExists) {
		return nil
	}
	if err != nil {
		return err
	}
	printCredentials(stderr, password, baseURL(cfg.Listen, cfg.BasePath, cfg.TLS()))
	return nil
}

func printCredentials(w io.Writer, password, url string) {
	const width = 46
	line := func(text string) { fmt.Fprintf(w, "|  %-*s|\n", width-2, text) }
	rule := "+" + strings.Repeat("-", width) + "+"
	fmt.Fprintln(w, rule)
	line("WTrain owner account")
	line("")
	line("Username: " + authsvc.OwnerUsername)
	line("Password: " + password)
	line("")
	line("Change the password when you first log in.")
	fmt.Fprintln(w, rule)
	fmt.Fprintf(w, "Open %s to log in.\n", url)
}

// migrateExitCode maps a failure to open and migrate the database to its exit code.
func migrateExitCode(err error) int {
	var newer *database.NewerSchemaError
	switch {
	case errors.Is(err, database.ErrBackupFailed):
		return exitBackupFailed
	case errors.As(err, &newer):
		return exitSchemaNewer
	}
	return exitFailed
}

func buildVersion() string { return strings.TrimPrefix(version, "v") }

func buildCommit() string {
	if commit == "" {
		return "unknown"
	}
	return commit
}

func newLogger(cfg config.Config, w io.Writer) *slog.Logger {
	var level slog.Level
	_ = level.UnmarshalText([]byte(cfg.LogLevel)) // config.Load accepts only valid levels
	opts := &slog.HandlerOptions{Level: level}
	if cfg.LogFormat == "text" {
		return slog.New(slog.NewTextHandler(w, opts))
	}
	return slog.New(slog.NewJSONHandler(w, opts))
}

func openAndMigrate(ctx context.Context, cfg config.Config, log *slog.Logger) (*sql.DB, error) {
	db, err := database.Open(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	if err := database.Migrate(ctx, db, migrations.All(), buildVersion(), filepath.Join(cfg.DataDir, "backups")); err != nil {
		db.Close()
		return nil, err
	}
	log.Info("migrations applied", "data_dir", cfg.DataDir, "duration_ms", time.Since(start).Milliseconds())
	return db, nil
}

func serve(ctx context.Context, cfg config.Config, db *sql.DB, auth *authsvc.Service, profiles *profilesvc.Service,
	tokens *tokensvc.Service, log *slog.Logger,
) error {
	schema, err := database.SchemaVersion(ctx, db)
	if err != nil {
		return err
	}
	if err := auth.DeleteExpiredSessions(ctx); err != nil {
		return fmt.Errorf("delete expired sessions: %w", err)
	}
	go sweepSessionsHourly(ctx, auth, log)
	handler, err := web.New(web.Options{
		BasePath:       cfg.BasePath,
		Version:        buildVersion(),
		Dist:           web.Dist(),
		SchemaVersion:  func(ctx context.Context) (int, error) { return database.Probe(ctx, cfg.DataDir) },
		Auth:           auth,
		Profiles:       profiles,
		Tokens:         tokens,
		Throttle:       middleware.NewLoginThrottle(time.Now),
		CookieSecure:   cfg.CookieSecure,
		TrustedProxies: cfg.TrustedProxies,
	})
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return err
	}
	log.Info("wtrain started", "version", buildVersion(), "commit", buildCommit(), "schema_version", schema,
		"listen", ln.Addr().String(), "base_path", cfg.BasePath, "tls", cfg.TLS())
	err = web.Serve(ctx, ln, handler, cfg.TLSCertFile, cfg.TLSKeyFile)
	log.Info("wtrain stopped")
	return err
}

func sweepSessionsHourly(ctx context.Context, auth *authsvc.Service, log *slog.Logger) {
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if err := auth.DeleteExpiredSessions(ctx); err != nil {
				log.Error("delete expired sessions", "err", err)
			}
		}
	}
}

// healthcheckURL reaches the configured listener from the same host.
func healthcheckURL(listen, basePath string, useTLS bool) string {
	return baseURL(listen, basePath, useTLS) + "healthz"
}

// baseURL is the app's address on the configured listener, as seen from the same host.
func baseURL(listen, basePath string, useTLS bool) string {
	host, port, _ := net.SplitHostPort(listen) // config.Load validated it
	switch host {
	case "", "0.0.0.0":
		host = "127.0.0.1"
	case "::":
		host = "::1"
	}
	scheme := "http"
	if useTLS {
		scheme = "https"
	}
	return scheme + "://" + net.JoinHostPort(host, port) + basePath
}

func healthcheck(ctx context.Context, cfg config.Config, stderr io.Writer) int {
	client := &http.Client{Timeout: 5 * time.Second}
	if cfg.TLS() {
		// The certificate names the public host, not the loopback address this probe dials.
		client.Transport = &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	}
	url := healthcheckURL(cfg.Listen, cfg.BasePath, cfg.TLS())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		fmt.Fprintf(stderr, "wtrain healthcheck: %v\n", err)
		return exitFailed
	}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(stderr, "wtrain healthcheck: %v\n", err)
		return exitFailed
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(stderr, "wtrain healthcheck: GET %s returned %s\n", url, resp.Status)
		return exitFailed
	}
	return exitOK
}
