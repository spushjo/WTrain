// Package analyticssvc reads the owner's training and computes the dashboard, an exercise's
// progress and the next-session suggestion with internal/analytics (03-analytics.md).
package analyticssvc

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/analytics"
	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
)

// Service is the analytics service; now is its clock.
type Service struct {
	db        *gorm.DB
	now       func() time.Time
	exercises *exercisesvc.Service
}

// New returns the service over db.
func New(db *gorm.DB, now func() time.Time) *Service {
	return &Service{db: db, now: now, exercises: exercisesvc.New(db, now)}
}

// Names are exercise names by id; internal/analytics reads none.
type Names map[string]string

// Dashboard is the dashboard as of an instant.
type Dashboard struct {
	AsOfMs    int64
	LocalDate analytics.Date
	analytics.DashboardResult
	Names        Names
	HasExercises bool
	HasWorkouts  bool
}

// Suggestion is NS-1 and NS-2 as of an instant; HasNext is false while nothing is trained.
type Suggestion struct {
	analytics.Suggestion
	HasNext bool
	Names   Names
}

// ExerciseProgress is one exercise with its metrics as of an instant.
type ExerciseProgress struct {
	Exercise exercisesvc.Exercise
	analytics.Progress
}

// history is the user's training started at or before asOfMs, so that every metric reads the same
// sessions (I40-1), with the as-of date in the user's time zone.
type history struct {
	analytics.History
	asOfMs int64
	asOf   analytics.Date
	names  Names
	byID   map[string]analytics.Exercise
}

// Dashboard is the user's dashboard as of the instant asOf, or now when nil.
func (s *Service) Dashboard(ctx context.Context, userID string, asOf *int64) (Dashboard, error) {
	h, err := s.load(ctx, userID, asOf)
	if err != nil {
		return Dashboard{}, err
	}
	return Dashboard{
		AsOfMs: h.asOfMs, LocalDate: h.asOf, DashboardResult: analytics.Dashboard(h.History, h.asOf),
		Names: h.names, HasExercises: len(h.Exercises) > 0, HasWorkouts: len(h.Workouts) > 0,
	}, nil
}

// Suggestion is the user's next session as of the instant asOf, or now when nil.
func (s *Service) Suggestion(ctx context.Context, userID string, asOf *int64) (Suggestion, error) {
	h, err := s.load(ctx, userID, asOf)
	if err != nil {
		return Suggestion{}, err
	}
	next, ok := analytics.NextSession(h.History, h.asOf)
	return Suggestion{Suggestion: next, HasNext: ok, Names: h.names}, nil
}

// Exercise is one exercise of the user with its metrics as of the instant asOf, or now when nil;
// another user's exercise is not found (I-01).
func (s *Service) Exercise(ctx context.Context, userID, exerciseID string, asOf *int64) (ExerciseProgress, error) {
	ex, err := s.exercises.Get(ctx, userID, exerciseID)
	if err != nil {
		return ExerciseProgress{}, err
	}
	h, err := s.load(ctx, userID, asOf)
	if err != nil {
		return ExerciseProgress{}, err
	}
	return ExerciseProgress{Exercise: ex, Progress: analytics.ExerciseProgress(h.History, h.byID[ex.ID], h.asOf)}, nil
}

func (s *Service) load(ctx context.Context, userID string, asOf *int64) (history, error) {
	h := history{asOfMs: s.now().UnixMilli(), names: Names{}, byID: map[string]analytics.Exercise{}}
	if asOf != nil {
		h.asOfMs = *asOf
	}
	db := s.db.WithContext(ctx)
	var zone string
	if err := db.Model(&model.User{}).Select("time_zone").Where("id = ?", userID).Scan(&zone).Error; err != nil {
		return history{}, fmt.Errorf("read the owner's time zone: %w", err)
	}
	var err error
	if h.asOf, err = analytics.LocalDate(h.asOfMs, zone); err != nil {
		return history{}, err
	}
	var exercises []model.Exercise
	if err := db.Where("user_id = ?", userID).Order("name_key").Find(&exercises).Error; err != nil {
		return history{}, fmt.Errorf("list exercises: %w", err)
	}
	for _, e := range exercises {
		ae := analytics.Exercise{
			ID: e.ID, NameKey: e.NameKey, Laterality: analytics.Laterality(e.Laterality), Measure: analytics.Measure(e.Measure),
			DefaultSets: e.DefaultSets, Archived: e.ArchivedAtMs != nil,
		}
		h.Exercises = append(h.Exercises, ae)
		h.names[e.ID], h.byID[e.ID] = e.Name, ae
	}
	workouts, err := s.workouts(db, userID, h.asOfMs)
	if err != nil {
		return history{}, err
	}
	if h.History, err = analytics.BuildHistory(h.Exercises, workouts); err != nil {
		return history{}, err
	}
	return h, nil
}

// workouts are the user's workouts started at or before asOfMs with their exercises and sets.
func (s *Service) workouts(db *gorm.DB, userID string, asOfMs int64) ([]analytics.Workout, error) {
	var workouts []struct {
		ID          string
		StartedAtMs int64
		TimeZone    string
	}
	err := db.Model(&model.Workout{}).Select("id, started_at_ms, time_zone").
		Where("user_id = ? AND started_at_ms <= ?", userID, asOfMs).Scan(&workouts).Error
	if err != nil {
		return nil, fmt.Errorf("list workouts: %w", err)
	}
	var entries []struct {
		ID         string
		WorkoutID  string
		ExerciseID string
		Position   int
	}
	err = db.Model(&model.WorkoutExercise{}).
		Select("workout_exercise.id, workout_exercise.workout_id, workout_exercise.exercise_id, workout_exercise.position").
		Joins("JOIN workout ON workout.id = workout_exercise.workout_id").
		Where("workout_exercise.user_id = ? AND workout.started_at_ms <= ?", userID, asOfMs).Scan(&entries).Error
	if err != nil {
		return nil, fmt.Errorf("list workout exercises: %w", err)
	}
	setsOf, err := setsByEntry(db, userID, asOfMs)
	if err != nil {
		return nil, err
	}
	entriesOf := make(map[string][]analytics.WorkoutExercise, len(workouts))
	for _, e := range entries {
		entriesOf[e.WorkoutID] = append(entriesOf[e.WorkoutID], analytics.WorkoutExercise{
			ID: e.ID, ExerciseID: e.ExerciseID, Position: e.Position, Sets: setsOf[e.ID],
		})
	}
	out := make([]analytics.Workout, len(workouts))
	for i, w := range workouts {
		out[i] = analytics.Workout{ID: w.ID, StartedAtMS: w.StartedAtMs, TimeZone: w.TimeZone, Exercises: entriesOf[w.ID]}
	}
	return out, nil
}

// setsByEntry are the sets of the workouts started at or before asOfMs by workout exercise. Rows are
// scanned by hand: GORM's reflection took half the dashboard's 200 ms budget at 5 000 workouts.
func setsByEntry(db *gorm.DB, userID string, asOfMs int64) (map[string][]analytics.Set, error) {
	rows, err := db.Model(&model.SetEntry{}).
		Select("set_entry.workout_exercise_id, set_entry.kind, set_entry.side, set_entry.reps, set_entry.duration_ms, set_entry.load_g").
		Joins("JOIN workout_exercise ON workout_exercise.id = set_entry.workout_exercise_id").
		Joins("JOIN workout ON workout.id = workout_exercise.workout_id").
		Where("set_entry.user_id = ? AND workout.started_at_ms <= ?", userID, asOfMs).Rows()
	if err != nil {
		return nil, fmt.Errorf("list sets: %w", err)
	}
	defer rows.Close()
	setsOf := map[string][]analytics.Set{}
	for rows.Next() {
		var entryID, kind, side string
		var set analytics.Set
		if err := rows.Scan(&entryID, &kind, &side, &set.Reps, &set.DurationMS, &set.LoadG); err != nil {
			return nil, fmt.Errorf("read a set: %w", err)
		}
		set.Kind, set.Side = analytics.SetKind(kind), analytics.Side(side)
		setsOf[entryID] = append(setsOf[entryID], set)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sets: %w", err)
	}
	return setsOf, nil
}
