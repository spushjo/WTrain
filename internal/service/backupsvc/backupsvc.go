// Package backupsvc writes and restores whole-database backups (06-architecture.md, "Backup and restore").
package backupsvc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/database"
	"github.com/spushjo/wtrain/internal/database/migrations"
)

// Service writes backups of the open database into dir; now is its clock.
type Service struct {
	db  *gorm.DB
	dir string
	now func() time.Time
}

// New returns the service over db, writing into dir.
func New(db *gorm.DB, dir string, now func() time.Time) *Service {
	return &Service{db: db, dir: dir, now: now}
}

var namedBackup = regexp.MustCompile(`^wtrain-backup-(\d{8}T\d{6})\.db$`)

// name is a backup's file name at the service's clock.
func (s *Service) name() string {
	return "wtrain-backup-" + s.now().UTC().Format(database.BackupTimeFormat) + ".db"
}

// Snapshot is one download's verified copy, open for reading; Close removes it.
type Snapshot struct {
	*os.File
	Name string
	Size int64
	tmp  string
}

// Close closes the copy and removes it with its directory.
func (s *Snapshot) Close() error {
	return errors.Join(s.File.Close(), os.RemoveAll(s.tmp))
}

// Download writes a verified copy for GET /api/v1/backup. It is the whole installation, every
// user's rows included, so it takes no userID; the admin scope guards it (I50-1).
func (s *Service) Download(ctx context.Context) (*Snapshot, error) {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp(s.dir, "download-")
	if err != nil {
		return nil, err
	}
	name := s.name()
	snap, err := s.openCopy(ctx, tmp, name)
	if err != nil {
		os.RemoveAll(tmp)
		return nil, err
	}
	return snap, nil
}

func (s *Service) openCopy(ctx context.Context, tmp, name string) (*Snapshot, error) {
	path := filepath.Join(tmp, name)
	if err := s.WriteFile(ctx, path); err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	return &Snapshot{File: f, Name: name, Size: info.Size(), tmp: tmp}, nil
}

// WriteFile writes a verified backup to path, which must not exist (`wtrain backup --out`).
func (s *Service) WriteFile(ctx context.Context, path string) error {
	db, err := s.db.DB()
	if err != nil {
		return err
	}
	return database.Backup(ctx, db, path)
}

// Rotate writes wtrain-backup-<UTC ts>.db into the service's directory and keeps the keep newest
// such backups (`wtrain backup --dir --keep`).
func (s *Service) Rotate(ctx context.Context, keep int) (string, error) {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(s.dir, s.name())
	if err := s.WriteFile(ctx, path); err != nil {
		return "", err
	}
	return path, database.PruneBackups(s.dir, namedBackup, keep)
}

// Restore puts the backup file in place of <dataDir>/wtrain.db and returns where the replaced
// database went, or "" when there was none. The caller runs the pending migrations next.
func Restore(ctx context.Context, dataDir, file string, now time.Time) (string, error) {
	version, err := database.CheckBackup(ctx, file)
	if err != nil {
		return "", fmt.Errorf("check %s: %w", file, err)
	}
	if latest := migrations.Latest(); version > latest {
		return "", &database.NewerSchemaError{Database: version, Binary: latest}
	}
	// The copy is complete on disk before the current database is touched.
	staged, err := stage(dataDir, file)
	if err != nil {
		return "", err
	}
	defer os.Remove(staged)
	current := filepath.Join(dataDir, "wtrain.db")
	moved := ""
	if _, err := os.Stat(current); err == nil {
		if err := database.Release(ctx, dataDir); err != nil {
			return "", err
		}
		backups := filepath.Join(dataDir, "backups")
		if err := os.MkdirAll(backups, 0o700); err != nil {
			return "", err
		}
		moved = filepath.Join(backups, "wtrain-before-restore-"+now.UTC().Format(database.BackupTimeFormat)+".db")
		if err := os.Rename(current, moved); err != nil {
			return "", fmt.Errorf("move the current database aside: %w", err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if err := os.Rename(staged, current); err != nil {
		if moved != "" {
			err = errors.Join(err, os.Rename(moved, current))
		}
		return "", fmt.Errorf("put the backup in place: %w", err)
	}
	return moved, nil
}

// stage copies file into dataDir under a temporary name with mode 0600, synced to disk.
func stage(dataDir, file string) (string, error) {
	src, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer src.Close()
	dst, err := os.CreateTemp(dataDir, "wtrain-restore-*.db")
	if err != nil {
		return "", err
	}
	_, err = io.Copy(dst, src)
	if err == nil {
		err = dst.Sync()
	}
	if cerr := dst.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(dst.Name())
		return "", fmt.Errorf("copy %s: %w", file, err)
	}
	return dst.Name(), nil
}
