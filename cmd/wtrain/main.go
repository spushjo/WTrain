// Command wtrain is the WTrain server and its management CLI (06-architecture.md, "Management CLI").
package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // IANA zones on hosts without a zone database (06-architecture.md, "Build")

	"github.com/spushjo/wtrain/internal/config"
	"github.com/spushjo/wtrain/internal/database"
	"github.com/spushjo/wtrain/internal/database/migrations"
	"github.com/spushjo/wtrain/internal/service/analyticssvc"
	"github.com/spushjo/wtrain/internal/service/authsvc"
	"github.com/spushjo/wtrain/internal/service/backupsvc"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/exportsvc"
	"github.com/spushjo/wtrain/internal/service/profilesvc"
	"github.com/spushjo/wtrain/internal/service/tokensvc"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
	"github.com/spushjo/wtrain/internal/web"
	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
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

const usage = "usage: wtrain [run | migrate | admin (init | reset-password | url) | token create --name N --scopes read,write [--expires YYYY-MM-DD] | " +
	"backup (--out FILE | --dir DIR --keep N) | restore FILE | version | healthcheck]"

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
	if cmd == "admin" && len(args) > 1 {
		cmd, args = "admin "+args[1], args[1:]
	}
	var token tokenRequest
	if cmd == "token" && len(args) > 1 && args[1] == "create" {
		var err error
		if token, err = parseTokenCreate(args[2:]); err != nil {
			fmt.Fprintf(stderr, "wtrain token create: %v\n%s\n", err, usage)
			return exitInvalid
		}
		cmd, args = "token create", args[:1]
	}
	var backup backupRequest
	if cmd == "backup" {
		var err error
		if backup, err = parseBackup(args[1:]); err != nil {
			fmt.Fprintf(stderr, "wtrain backup: %v\n%s\n", err, usage)
			return exitInvalid
		}
		args = args[:1]
	}
	restoreFile := ""
	if cmd == "restore" {
		if len(args) != 2 {
			fmt.Fprintf(stderr, "wtrain restore: name one backup file\n%s\n", usage)
			return exitInvalid
		}
		restoreFile, args = args[1], args[:1]
	}
	if len(args) > 1 {
		fmt.Fprintf(stderr, "wtrain %s: unexpected arguments %q\n%s\n", cmd, args[1:], usage)
		return exitInvalid
	}
	if cmd == "version" {
		fmt.Fprintf(stdout, "wtrain %s (commit %s, schema %d)\n", buildVersion(), buildCommit(), migrations.Latest())
		return exitOK
	}
	if !slices.Contains([]string{"run", "migrate", "admin init", "admin reset-password", "admin url", "token create", "backup", "restore", "healthcheck"}, cmd) {
		fmt.Fprintf(stderr, "wtrain: unknown command %q\n%s\n", cmd, usage)
		return exitInvalid
	}

	cfg, err := config.Load(environ)
	if err != nil {
		fmt.Fprintf(stderr, "wtrain: invalid configuration: %v\n", err)
		return exitInvalid
	}
	switch cmd {
	case "healthcheck":
		return healthcheck(ctx, cfg, stderr)
	case "admin url":
		return adminURL(cfg, stdout, stderr)
	}

	logOut := stdout
	if cmd == "token create" {
		logOut = stderr // stdout carries only the token
	}
	log := newLogger(cfg, logOut)
	slog.SetDefault(log)
	for _, name := range config.UnknownVars(environ) {
		log.Warn("unknown environment variable, ignored", "name", name)
	}
	switch cmd {
	case "backup":
		return backupCommand(ctx, cfg, backup, log, stderr)
	case "restore":
		return restoreCommand(ctx, cfg, restoreFile, log, stderr)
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
	switch cmd {
	case "admin init":
		return adminInit(ctx, cfg, auth, stdout, stderr)
	case "admin reset-password":
		return adminResetPassword(ctx, cfg, auth, stdout, stderr)
	}
	if cmd == "token create" {
		return tokenCreate(ctx, auth, tokensvc.New(gdb, time.Now), token, stdout, stderr)
	}
	if err := createOwnerIfMissing(ctx, cfg, auth, stderr); err != nil {
		log.Error("create the owner", "err", err)
		return exitFailed
	}
	if err := serve(ctx, cfg, db, auth, profilesvc.New(gdb, time.Now), tokensvc.New(gdb, time.Now), exercisesvc.New(gdb, time.Now), workoutsvc.New(gdb, time.Now),
		analyticssvc.New(gdb, time.Now), exportsvc.New(gdb, time.Now), backupsvc.New(gdb, filepath.Join(cfg.DataDir, "backups"), time.Now), log); err != nil {
		log.Error("server", "err", err)
		return exitFailed
	}
	return exitOK
}

// backupRequest is backup's flags: Out alone, or Dir with Keep.
type backupRequest struct {
	Out, Dir string
	Keep     int
}

func parseBackup(args []string) (backupRequest, error) {
	flags := flag.NewFlagSet("backup", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var r backupRequest
	flags.StringVar(&r.Out, "out", "", "backup file")
	flags.StringVar(&r.Dir, "dir", "", "backup directory")
	flags.IntVar(&r.Keep, "keep", 0, "backups to keep in --dir")
	if err := flags.Parse(args); err != nil {
		return backupRequest{}, err
	}
	switch {
	case flags.NArg() > 0:
		return backupRequest{}, fmt.Errorf("unexpected arguments %q", flags.Args())
	case (r.Out == "") == (r.Dir == ""):
		return backupRequest{}, errors.New("give either --out FILE or --dir DIR --keep N")
	case r.Out != "" && r.Keep != 0:
		return backupRequest{}, errors.New("--keep goes with --dir")
	case r.Dir != "" && r.Keep < 1:
		return backupRequest{}, errors.New("--dir needs --keep N, at least 1")
	}
	return r, nil
}

// backupCommand copies the database as it is, without migrating it: the server may be running.
func backupCommand(ctx context.Context, cfg config.Config, r backupRequest, log *slog.Logger, stderr io.Writer) int {
	path := filepath.Join(cfg.DataDir, "wtrain.db")
	if _, err := os.Stat(path); err != nil {
		fmt.Fprintf(stderr, "wtrain backup: no database to back up: %v\n", err)
		return exitFailed
	}
	db, err := database.Open(cfg.DataDir)
	if err != nil {
		fmt.Fprintf(stderr, "wtrain backup: %v\n", err)
		return exitFailed
	}
	defer db.Close()
	gdb, err := database.Gorm(db)
	if err != nil {
		fmt.Fprintf(stderr, "wtrain backup: %v\n", err)
		return exitFailed
	}
	start := time.Now()
	if r.Out != "" {
		err = backupsvc.New(gdb, filepath.Dir(r.Out), time.Now).WriteFile(ctx, r.Out)
		path = r.Out
	} else {
		path, err = backupsvc.New(gdb, r.Dir, time.Now).Rotate(ctx, r.Keep)
	}
	if err != nil {
		fmt.Fprintf(stderr, "wtrain backup: %v\n", err)
		return exitFailed
	}
	log.Info("backup written", "file", path, "duration_ms", time.Since(start).Milliseconds())
	return exitOK
}

// restoreCommand puts a backup in place of the stopped installation's database and migrates it.
func restoreCommand(ctx context.Context, cfg config.Config, file string, log *slog.Logger, stderr io.Writer) int {
	moved, err := backupsvc.Restore(ctx, cfg.DataDir, file, time.Now())
	if err != nil {
		fmt.Fprintf(stderr, "wtrain restore: %v\n", err)
		return migrateExitCode(err)
	}
	db, err := openAndMigrate(ctx, cfg, log)
	if err != nil {
		fmt.Fprintf(stderr, "wtrain restore: the backup is in place, but migrating it failed: %v\n", err)
		return migrateExitCode(err)
	}
	db.Close()
	log.Info("database restored", "file", file, "previous", moved)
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

// adminResetPassword recovers a forgotten password: a new generated one, printed only to the terminal, and no live sessions.
func adminResetPassword(ctx context.Context, cfg config.Config, auth *authsvc.Service, stdout, stderr io.Writer) int {
	ownerID, err := auth.OwnerID(ctx)
	if err == nil {
		var password string
		if password, err = auth.ResetPassword(ctx, ownerID); err == nil {
			printCredentials(stdout, password, baseURL(cfg.Listen, cfg.BasePath, cfg.TLS()))
			return exitOK
		}
	}
	fmt.Fprintf(stderr, "wtrain admin reset-password: %v\n", err)
	return exitFailed
}

func adminURL(cfg config.Config, stdout, stderr io.Writer) int {
	url, err := publicURL(cfg.Listen, cfg.BasePath, cfg.TLS())
	if err != nil {
		fmt.Fprintf(stderr, "wtrain admin url: %v\n", err)
		return exitFailed
	}
	fmt.Fprintln(stdout, url)
	return exitOK
}

// tokenRequest is what token create's flags ask for; Expires is midnight UTC of --expires (R5-7).
type tokenRequest struct {
	apitypes.CreateTokenRequest
	expiresAtMs *int64
}

// parseTokenCreate reads the flags and checks them with the API's own rules, before the database is opened.
func parseTokenCreate(args []string) (tokenRequest, error) {
	flags := flag.NewFlagSet("token create", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	name := flags.String("name", "", "token name")
	scopes := flags.String("scopes", "", "comma-separated scopes")
	expires := flags.String("expires", "", "expiry date YYYY-MM-DD")
	if err := flags.Parse(args); err != nil {
		return tokenRequest{}, err
	}
	if flags.NArg() > 0 {
		return tokenRequest{}, fmt.Errorf("unexpected arguments %q", flags.Args())
	}
	r := tokenRequest{CreateTokenRequest: apitypes.CreateTokenRequest{Name: *name}}
	if *scopes != "" {
		r.Scopes = strings.Split(*scopes, ",")
	}
	if *expires != "" {
		day, err := time.Parse(time.DateOnly, *expires)
		if err != nil {
			return tokenRequest{}, fmt.Errorf("--expires %q is not a date YYYY-MM-DD", *expires)
		}
		ms := day.UnixMilli()
		r.expiresAtMs = &ms
	}
	if fields := r.Validate(); len(fields) > 0 {
		return tokenRequest{}, fieldsError(fields)
	}
	return r, nil
}

// tokenCreate creates an API token for the owner and prints it, and only it, once.
func tokenCreate(ctx context.Context, auth *authsvc.Service, tokens *tokensvc.Service, r tokenRequest, stdout, stderr io.Writer) int {
	ownerID, err := auth.OwnerID(ctx)
	if err != nil {
		fmt.Fprintf(stderr, "wtrain token create: %v\n", err)
		return exitFailed
	}
	_, token, err := tokens.Create(ctx, ownerID, tokensvc.Create{Name: r.Name, Scopes: r.Scopes, ExpiresAtMs: r.expiresAtMs})
	var e *apierr.Error
	switch {
	case errors.As(err, &e) && e.Code == "validation_failed":
		fmt.Fprintf(stderr, "wtrain token create: %v\n", fieldsError(e.Fields))
		return exitInvalid
	case errors.As(err, &e):
		fmt.Fprintf(stderr, "wtrain token create: %s: %v\n", e.Message, fieldsError(e.Fields))
		return exitFailed
	case err != nil:
		fmt.Fprintf(stderr, "wtrain token create: %v\n", err)
		return exitFailed
	}
	fmt.Fprintln(stdout, token)
	return exitOK
}

// fieldsError names each refused field and its code, as the API's envelope does.
func fieldsError(fields []apitypes.FieldError) error {
	parts := make([]string, 0, len(fields))
	for _, f := range fields {
		parts = append(parts, f.Field+" "+f.Code)
	}
	return errors.New(strings.Join(parts, ", "))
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
	tokens *tokensvc.Service, exercises *exercisesvc.Service, workouts *workoutsvc.Service, analytics *analyticssvc.Service, exports *exportsvc.Service,
	backups *backupsvc.Service, log *slog.Logger,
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
		Exercises:      exercises,
		Workouts:       workouts,
		Analytics:      analytics,
		Exports:        exports,
		Backups:        backups,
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
	return appURL(host, port, basePath, useTLS)
}

// publicURL is the app's address as other devices open it: a wildcard listener is named by this host's name, as install.sh does.
func publicURL(listen, basePath string, useTLS bool) (string, error) {
	host, port, _ := net.SplitHostPort(listen) // config.Load validated it
	if host == "" || host == "0.0.0.0" || host == "::" {
		var err error
		if host, err = os.Hostname(); err != nil {
			return "", err
		}
	}
	return appURL(host, port, basePath, useTLS), nil
}

func appURL(host, port, basePath string, useTLS bool) string {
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
