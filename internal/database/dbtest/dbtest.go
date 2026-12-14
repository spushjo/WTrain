// Package dbtest gives each test its own migrated SQLite database (07-testing-strategy.md, "Fixtures").
package dbtest

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/database"
	"github.com/spushjo/wtrain/internal/database/migrations"
	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/uuidv7"
)

var template = sync.OnceValues(func() ([]byte, error) {
	dir, err := os.MkdirTemp("", "wtrain-template-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	db, err := database.Open(dir)
	if err != nil {
		return nil, err
	}
	err = database.Migrate(context.Background(), db, migrations.All(), "test", filepath.Join(dir, "backups"))
	// Closing the last connection checkpoints the WAL into wtrain.db, so the copy is complete.
	if cerr := db.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(dir, "wtrain.db"))
})

// InitDB copies the once-migrated template into t.TempDir() and opens it.
func InitDB(t *testing.T) *gorm.DB {
	t.Helper()
	data, err := template()
	if err != nil {
		t.Fatalf("migrate the template database: %v", err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "wtrain.db"), data, 0o600); err != nil {
		t.Fatalf("copy the template database: %v", err)
	}
	sqlDB, err := database.Open(dir)
	if err != nil {
		t.Fatalf("open the test database: %v", err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	gdb, err := database.Gorm(sqlDB)
	if err != nil {
		t.Fatalf("wrap the test database in GORM: %v", err)
	}
	return gdb
}

// CreateUser adds a user with an unusable password, for tests that need another owner's rows (I-01).
func CreateUser(t *testing.T, db *gorm.DB, username string) string {
	t.Helper()
	id := uuidv7.New()
	err := db.Create(&model.User{
		ID: id, Username: username, PasswordHash: "$argon2id$unused", TimeZone: "UTC", UnitSystem: "metric",
		Locale: "en-US", Theme: "system", CreatedAtMs: 1, UpdatedAtMs: 1,
	}).Error
	if err != nil {
		t.Fatalf("create user %s: %v", username, err)
	}
	return id
}
