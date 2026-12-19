// Command fixturedb writes a released schema's fixture: the current migrations, an owner and the
// history fixture written through the services (08-git-and-ci.md, "fixture-db").
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spushjo/wtrain/internal/database"
	"github.com/spushjo/wtrain/internal/database/migrations"
	"github.com/spushjo/wtrain/internal/service/authsvc"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
	"github.com/spushjo/wtrain/tests/support/servicetest"
)

func main() {
	out := flag.String("out", "", "the fixture to write, tests/testdata/migrations/v<N>.db")
	flag.Parse()
	if err := write(context.Background(), *out); err != nil {
		fmt.Fprintln(os.Stderr, "fixture-db:", err)
		os.Exit(1)
	}
}

func write(ctx context.Context, out string) error {
	if out == "" {
		return errors.New("-out is required")
	}
	// A released fixture is what owners' databases look like; rewriting it would hide an upgrade bug.
	if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s already exists; a released schema's fixture is never rewritten", out)
	}
	dir, err := os.MkdirTemp("", "wtrain-fixture-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := seed(ctx, dir); err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(dir, "wtrain.db"))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	return os.WriteFile(out, data, 0o644)
}

func seed(ctx context.Context, dir string) (err error) {
	db, err := database.Open(dir)
	if err != nil {
		return err
	}
	// Closing the last connection checkpoints the WAL into wtrain.db, so the file is complete.
	defer func() { err = errors.Join(err, db.Close()) }()
	if err := database.Migrate(ctx, db, migrations.All(), "fixture", filepath.Join(dir, "backups")); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	gdb, err := database.Gorm(db)
	if err != nil {
		return err
	}
	auth := authsvc.New(gdb, time.Now)
	if _, err := auth.CreateOwner(ctx); err != nil {
		return fmt.Errorf("create the owner: %w", err)
	}
	ownerID, err := auth.OwnerID(ctx)
	if err != nil {
		return err
	}
	services := servicetest.Services{Exercises: exercisesvc.New(gdb, time.Now), Workouts: workoutsvc.New(gdb, time.Now)}
	_, err = servicetest.Seed(ctx, services, ownerID)
	return err
}
