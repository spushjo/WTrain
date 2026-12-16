// Package exercisesvc owns the owner's exercise catalogue (01-domain-model.md, "exercise").
package exercisesvc

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/analytics"
	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/textkey"
	"github.com/spushjo/wtrain/internal/uuidv7"
	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
)

// Exercise is a stored exercise with its history (I15-3).
type Exercise struct {
	model.Exercise
	SessionCount         int
	LastTrainedLocalDate *string
}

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
	row := model.Exercise{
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
	return Exercise{Exercise: row}, nil
}

// List is the user's exercises by name_key then id (R5-12), archived ones only when asked.
func (s *Service) List(ctx context.Context, userID string, includeArchived bool) ([]Exercise, error) {
	q := s.db.WithContext(ctx).Where("user_id = ?", userID)
	if !includeArchived {
		q = q.Where("archived_at_ms IS NULL")
	}
	var rows []model.Exercise
	if err := q.Order("name_key, id").Find(&rows).Error; err != nil {
		return nil, err
	}
	return withHistory(s.db.WithContext(ctx), userID, rows...)
}

// Get is one exercise of the user; another user's is not found (I-01).
func (s *Service) Get(ctx context.Context, userID, id string) (Exercise, error) {
	return one(s.db.WithContext(ctx), userID, id)
}

// Patch changes the fields sent. Archiving keeps the first instant; unarchiving clears it. Laterality and
// measure stay as they are once the exercise has sets, as a change would rewrite its history (04-api.md).
func (s *Service) Patch(ctx context.Context, userID, id string, p Patch) (Exercise, error) {
	var row model.Exercise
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
		if valueOr(p.Laterality, row.Laterality) != row.Laterality || valueOr(p.Measure, row.Measure) != row.Measure {
			if err := noSets(tx, id); err != nil {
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
	return one(s.db.WithContext(ctx), userID, id)
}

func take(db *gorm.DB, userID, id string) (model.Exercise, error) {
	var row model.Exercise
	err := db.Where("user_id = ? AND id = ?", userID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Exercise{}, apierr.NotFound
	}
	return row, err
}

func one(db *gorm.DB, userID, id string) (Exercise, error) {
	row, err := take(db, userID, id)
	if err != nil {
		return Exercise{}, err
	}
	list, err := withHistory(db, userID, row)
	if err != nil {
		return Exercise{}, err
	}
	return list[0], nil
}

// noSets is a conflict when a set of the exercise exists.
func noSets(tx *gorm.DB, exerciseID string) error {
	var n int64
	err := tx.Table("set_entry").Joins("JOIN workout_exercise ON workout_exercise.id = set_entry.workout_exercise_id").
		Where("workout_exercise.exercise_id = ?", exerciseID).Count(&n).Error
	if err != nil {
		return err
	}
	if n > 0 {
		return apierr.Conflict()
	}
	return nil
}

// withHistory adds each exercise's sessions: its workout exercises with at least one work set (I15-3).
func withHistory(db *gorm.DB, userID string, rows ...model.Exercise) ([]Exercise, error) {
	var sessions []struct {
		ExerciseID  string
		Count       int
		StartedAtMs int64
		TimeZone    string
	}
	// SQLite takes the bare time_zone from the row that holds MAX(started_at_ms).
	err := db.Raw(`SELECT workout_exercise.exercise_id, COUNT(*) AS count, MAX(workout.started_at_ms) AS started_at_ms, workout.time_zone
		FROM workout_exercise JOIN workout ON workout.id = workout_exercise.workout_id
		WHERE workout_exercise.user_id = ? AND EXISTS (
			SELECT 1 FROM set_entry WHERE set_entry.workout_exercise_id = workout_exercise.id AND set_entry.kind = 'work')
		GROUP BY workout_exercise.exercise_id`, userID).Scan(&sessions).Error
	if err != nil {
		return nil, fmt.Errorf("count sessions: %w", err)
	}
	out := make([]Exercise, len(rows))
	for i, row := range rows {
		out[i] = Exercise{Exercise: row}
	}
	for _, s := range sessions {
		date, err := analytics.LocalDate(s.StartedAtMs, s.TimeZone)
		if err != nil {
			return nil, err
		}
		for i := range out {
			if out[i].ID == s.ExerciseID {
				out[i].SessionCount, out[i].LastTrainedLocalDate = s.Count, new(date.String())
			}
		}
	}
	return out, nil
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
