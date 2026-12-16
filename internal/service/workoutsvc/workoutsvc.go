// Package workoutsvc owns workouts and the exercises done in them, written with client ids (ADR-0008).
package workoutsvc

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/analytics"
	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/web/apierr"
)

// Put is a workout's writable fields as a PUT replaces them.
type Put struct {
	StartedAtMs int64
	TimeZone    string
	EndedAtMs   *int64
	BodyweightG *int64
	Notes       string
}

// ExercisePut is a workout exercise's writable fields as a PUT replaces them.
type ExercisePut struct {
	WorkoutID   string
	ExerciseID  string
	Position    int
	RestTargetS *int
	Notes       string
}

// Entry is a workout exercise with the name of its exercise.
type Entry struct {
	model.WorkoutExercise
	ExerciseName string
}

// Detail is a workout with its local date and its exercises in position order.
type Detail struct {
	model.Workout
	LocalDate string
	Exercises []Entry
}

// activeWindow is how long an unfinished workout stays resumable (04-api.md, GET /workouts/active).
const activeWindow = 12 * time.Hour

// Service is the workout service; now is its clock.
type Service struct {
	db  *gorm.DB
	now func() time.Time
}

// New returns the service over db.
func New(db *gorm.DB, now func() time.Time) *Service { return &Service{db: db, now: now} }

// PutWorkout creates the workout or replaces its writable fields (I-11); created reports a new row.
func (s *Service) PutWorkout(ctx context.Context, userID, id string, p Put) (d Detail, created bool, err error) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		next := model.Workout{
			ID: id, UserID: userID, StartedAtMs: p.StartedAtMs, TimeZone: p.TimeZone,
			EndedAtMs: p.EndedAtMs, BodyweightG: p.BodyweightG, Notes: p.Notes,
		}
		var stored model.Workout
		found, err := take(tx, userID, id, &stored, func() string { return stored.UserID })
		if err != nil {
			return err
		}
		now := s.now().UnixMilli()
		if !found {
			created, next.CreatedAtMs, next.UpdatedAtMs = true, now, now
			return tx.Create(&next).Error
		}
		next.CreatedAtMs, next.UpdatedAtMs = stored.CreatedAtMs, stored.UpdatedAtMs
		if reflect.DeepEqual(next, stored) {
			return nil
		}
		next.UpdatedAtMs = now
		return tx.Select("*").Updates(&next).Error
	})
	if err != nil {
		return Detail{}, false, err
	}
	d, err = s.Get(ctx, userID, id)
	return d, created, err
}

// PutExercise creates the workout exercise or replaces its writable fields (I-11). Its workout and
// exercise must be the user's (I-02).
func (s *Service) PutExercise(ctx context.Context, userID, id string, p ExercisePut) (e Entry, created bool, err error) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := mustOwn(tx, &model.Workout{}, userID, p.WorkoutID); err != nil {
			return err
		}
		if err := mustOwn(tx, &model.Exercise{}, userID, p.ExerciseID); err != nil {
			return err
		}
		next := model.WorkoutExercise{
			ID: id, UserID: userID, WorkoutID: p.WorkoutID, ExerciseID: p.ExerciseID,
			Position: p.Position, RestTargetS: p.RestTargetS, Notes: p.Notes,
		}
		var stored model.WorkoutExercise
		found, err := take(tx, userID, id, &stored, func() string { return stored.UserID })
		if err != nil {
			return err
		}
		now := s.now().UnixMilli()
		if !found {
			created, next.CreatedAtMs, next.UpdatedAtMs = true, now, now
			return tx.Create(&next).Error
		}
		next.CreatedAtMs, next.UpdatedAtMs = stored.CreatedAtMs, stored.UpdatedAtMs
		if reflect.DeepEqual(next, stored) {
			return nil
		}
		next.UpdatedAtMs = now
		return tx.Select("*").Updates(&next).Error
	})
	if err != nil {
		return Entry{}, false, err
	}
	entries, err := s.entries(s.db.WithContext(ctx), "workout_exercise.user_id = ? AND workout_exercise.id = ?", userID, id)
	if err != nil {
		return Entry{}, false, err
	}
	return entries[0], created, nil
}

// take loads the row with a client id into dest. Ids are global, so a row of another user is reported
// as not found (I-01, I-11) rather than as a new row.
func take(tx *gorm.DB, userID, id string, dest any, owner func() string) (found bool, err error) {
	err = tx.Where("id = ?", id).Take(dest).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return false, nil
	case err != nil:
		return false, err
	case owner() != userID:
		return false, apierr.NotFound
	}
	return true, nil
}

// mustOwn is not found unless the user has the row of table with id (I-02).
func mustOwn(tx *gorm.DB, table any, userID, id string) error {
	var n int64
	if err := tx.Model(table).Where("user_id = ? AND id = ?", userID, id).Count(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return apierr.NotFound
	}
	return nil
}

// Get is one workout of the user with its exercises; another user's is not found (I-01).
func (s *Service) Get(ctx context.Context, userID, id string) (Detail, error) {
	var w model.Workout
	err := s.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Take(&w).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Detail{}, apierr.NotFound
	}
	if err != nil {
		return Detail{}, err
	}
	return s.detail(s.db.WithContext(ctx), w)
}

// Active is the user's newest unfinished workout started within the last 12 hours, or nil.
func (s *Service) Active(ctx context.Context, userID string) (*Detail, error) {
	since := s.now().Add(-activeWindow).UnixMilli()
	var list []model.Workout
	err := s.db.WithContext(ctx).Where("user_id = ? AND ended_at_ms IS NULL AND started_at_ms >= ?", userID, since).
		Order("started_at_ms DESC, id DESC").Limit(1).Find(&list).Error
	if err != nil || len(list) == 0 {
		return nil, err
	}
	d, err := s.detail(s.db.WithContext(ctx), list[0])
	return &d, err
}

// DeleteExercise removes a workout exercise of the user; another user's is not found (I-01).
func (s *Service) DeleteExercise(ctx context.Context, userID, id string) error {
	res := s.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&model.WorkoutExercise{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apierr.NotFound
	}
	return nil
}

func (s *Service) detail(db *gorm.DB, w model.Workout) (Detail, error) {
	date, err := analytics.LocalDate(w.StartedAtMs, w.TimeZone)
	if err != nil {
		return Detail{}, err
	}
	entries, err := s.entries(db, "workout_exercise.user_id = ? AND workout_exercise.workout_id = ?", w.UserID, w.ID)
	if err != nil {
		return Detail{}, err
	}
	return Detail{Workout: w, LocalDate: date.String(), Exercises: entries}, nil
}

// entries are the workout exercises matching where, by position then id (01-domain-model.md).
func (s *Service) entries(db *gorm.DB, where string, args ...any) ([]Entry, error) {
	entries := []Entry{}
	err := db.Model(&model.WorkoutExercise{}).
		Select("workout_exercise.*, exercise.name AS exercise_name").
		Joins("JOIN exercise ON exercise.id = workout_exercise.exercise_id").
		Where(where, args...).Order("workout_exercise.position, workout_exercise.id").Scan(&entries).Error
	if err != nil {
		return nil, fmt.Errorf("list workout exercises: %w", err)
	}
	return entries, nil
}
