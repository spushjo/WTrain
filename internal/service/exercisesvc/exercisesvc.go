// Package exercisesvc owns the owner's exercise catalogue (01-domain-model.md, "exercise").
package exercisesvc

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/textkey"
	"github.com/spushjo/wtrain/internal/uuidv7"
	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
)

// Exercise is a stored exercise.
type Exercise = model.Exercise

// Create is a new exercise as the request shape checked it; nil defaults take the dictionary's.
type Create struct {
	Name, Laterality, Measure, LoadMode string
	DefaultSets, DefaultRestS           *int
}

// Patch holds the fields to change; nil keeps a field.
type Patch struct {
	Name, Laterality, Measure, LoadMode *string
	DefaultSets, DefaultRestS           *int
	Archived                            *bool
}

// The dictionary's defaults (01-domain-model.md, "exercise").
const (
	defaultSets  = 5
	defaultRestS = 120
)

// Service is the exercise service; now is its clock.
type Service struct {
	db  *gorm.DB
	now func() time.Time
}

// New returns the service over db.
func New(db *gorm.DB, now func() time.Time) *Service { return &Service{db: db, now: now} }

// Create stores a new exercise under its trimmed name; a name whose key the user already has is a conflict (I-04).
func (s *Service) Create(ctx context.Context, userID string, c Create) (Exercise, error) {
	now := s.now().UnixMilli()
	name := strings.TrimSpace(c.Name)
	row := Exercise{
		ID: uuidv7.New(), UserID: userID, Name: name, NameKey: textkey.Normalize(name),
		Laterality: c.Laterality, Measure: c.Measure, LoadMode: c.LoadMode,
		DefaultSets: valueOr(c.DefaultSets, defaultSets), DefaultRestS: valueOr(c.DefaultRestS, defaultRestS),
		CreatedAtMs: now, UpdatedAtMs: now,
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := nameFree(tx, userID, row.NameKey, ""); err != nil {
			return err
		}
		if err := tx.Create(&row).Error; err != nil {
			return fmt.Errorf("create exercise: %w", err)
		}
		return nil
	})
	if err != nil {
		return Exercise{}, err
	}
	return row, nil
}

// List is the user's exercises by name_key then id (R5-12), archived ones only when asked.
func (s *Service) List(ctx context.Context, userID string, includeArchived bool) ([]Exercise, error) {
	q := s.db.WithContext(ctx).Where("user_id = ?", userID)
	if !includeArchived {
		q = q.Where("archived_at_ms IS NULL")
	}
	list := []Exercise{}
	return list, q.Order("name_key, id").Find(&list).Error
}

// Get is one exercise of the user; another user's is not found (I-01).
func (s *Service) Get(ctx context.Context, userID, id string) (Exercise, error) {
	return take(s.db.WithContext(ctx), userID, id)
}

// Patch changes the fields sent. Archiving keeps the first instant; unarchiving clears it.
func (s *Service) Patch(ctx context.Context, userID, id string, p Patch) (Exercise, error) {
	var row Exercise
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		if row, err = take(tx, userID, id); err != nil {
			return err
		}
		if p.Name != nil {
			row.Name = strings.TrimSpace(*p.Name)
			row.NameKey = textkey.Normalize(row.Name)
			if err := nameFree(tx, userID, row.NameKey, id); err != nil {
				return err
			}
		}
		row.Laterality = valueOr(p.Laterality, row.Laterality)
		row.Measure = valueOr(p.Measure, row.Measure)
		row.LoadMode = valueOr(p.LoadMode, row.LoadMode)
		row.DefaultSets = valueOr(p.DefaultSets, row.DefaultSets)
		row.DefaultRestS = valueOr(p.DefaultRestS, row.DefaultRestS)
		now := s.now().UnixMilli()
		switch {
		case p.Archived == nil:
		case !*p.Archived:
			row.ArchivedAtMs = nil
		case row.ArchivedAtMs == nil:
			row.ArchivedAtMs = &now
		}
		row.UpdatedAtMs = now
		return tx.Select("*").Updates(&row).Error
	})
	if err != nil {
		return Exercise{}, err
	}
	return row, nil
}

func take(db *gorm.DB, userID, id string) (Exercise, error) {
	var row Exercise
	err := db.Where("user_id = ? AND id = ?", userID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Exercise{}, apierr.NotFound
	}
	return row, err
}

// nameFree is a conflict on name when another exercise of the user than except has the key (R5-11).
func nameFree(tx *gorm.DB, userID, key, except string) error {
	var taken int64
	err := tx.Model(&Exercise{}).Where("user_id = ? AND name_key = ? AND id <> ?", userID, key, except).Count(&taken).Error
	if err != nil {
		return err
	}
	if taken > 0 {
		return apierr.Conflict(apitypes.FieldError{Field: "name", Code: "not_unique", Params: map[string]string{}})
	}
	return nil
}

func valueOr[T any](v *T, fallback T) T {
	if v == nil {
		return fallback
	}
	return *v
}
