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
	"github.com/spushjo/wtrain/internal/web/apitypes"
)

// Put is a workout's writable fields as a PUT replaces them.
type Put struct {
	StartedAtMs int64
	TimeZone    string
	EndedAtMs   *int64
	BodyweightG *int64
	Notes       string
}

// Patch is the workout fields a PATCH changes; nil keeps the stored value.
type Patch struct {
	StartedAtMs *int64
	EndedAtMs   *int64
	BodyweightG *int64
	Notes       *string
}

// PatchWorkout changes the fields p sends on a workout of the user, as a PUT of the merged fields would.
// The end must not precede the start (I-03), whichever of the two was sent.
func (s *Service) PatchWorkout(ctx context.Context, userID, id string, p Patch) (Detail, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var stored model.Workout
		err := tx.Where("user_id = ? AND id = ?", userID, id).Take(&stored).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apierr.NotFound
		}
		if err != nil {
			return err
		}
		next := Put{
			StartedAtMs: stored.StartedAtMs, TimeZone: stored.TimeZone, EndedAtMs: stored.EndedAtMs,
			BodyweightG: stored.BodyweightG, Notes: stored.Notes,
		}
		if p.StartedAtMs != nil {
			next.StartedAtMs = *p.StartedAtMs
		}
		if p.EndedAtMs != nil {
			next.EndedAtMs = p.EndedAtMs
		}
		if p.BodyweightG != nil {
			next.BodyweightG = p.BodyweightG
		}
		if p.Notes != nil {
			next.Notes = *p.Notes
		}
		if field := endsBeforeStart(next, p); field != nil {
			return apierr.Validation(*field)
		}
		_, err = s.putWorkout(tx, userID, id, next)
		return err
	})
	if err != nil {
		return Detail{}, err
	}
	return s.Get(ctx, userID, id)
}

// endsBeforeStart is the I-03 field error of the merged workout, on the end when the PATCH sent one and
// otherwise on the start it moved past the stored end.
func endsBeforeStart(next Put, p Patch) *apitypes.FieldError {
	if next.EndedAtMs == nil || *next.EndedAtMs >= next.StartedAtMs {
		return nil
	}
	if p.EndedAtMs != nil {
		return &apitypes.FieldError{Field: "ended_at", Code: "too_early", Params: map[string]string{"min": apitypes.Instant(next.StartedAtMs)}}
	}
	return &apitypes.FieldError{Field: "started_at", Code: "too_late", Params: map[string]string{"max": apitypes.Instant(*next.EndedAtMs)}}
}

// ExercisePut is a workout exercise's writable fields as a PUT replaces them.
type ExercisePut struct {
	WorkoutID   string
	ExerciseID  string
	Position    int
	RestTargetS *int
	Notes       string
}

// Set is a stored set.
type Set = model.SetEntry

// SetPut is a set's writable fields as a PUT replaces them.
type SetPut struct {
	WorkoutExerciseID string
	Position          int
	Kind              string
	Reps              *int
	DurationMs        *int64
	LoadG             *int64
	Side              string
	Rir               *int
	CompletedAtMs     *int64
}

// Entry is a workout exercise with the name of its exercise, its sets and their M-01 value.
type Entry struct {
	model.WorkoutExercise
	ExerciseName string
	Laterality   string
	Measure      string
	Sets         []Set  `gorm:"-"`
	SessionValue *int64 `gorm:"-"`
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
		created, err = s.putWorkout(tx, userID, id, p)
		return err
	})
	if err != nil {
		return Detail{}, false, err
	}
	d, err = s.Get(ctx, userID, id)
	return d, created, err
}

// putWorkout writes p in tx; a repeat that changes nothing keeps updated_at (I-11).
func (s *Service) putWorkout(tx *gorm.DB, userID, id string, p Put) (created bool, err error) {
	next := model.Workout{
		ID: id, UserID: userID, StartedAtMs: p.StartedAtMs, TimeZone: p.TimeZone,
		EndedAtMs: p.EndedAtMs, BodyweightG: p.BodyweightG, Notes: p.Notes,
	}
	var stored model.Workout
	found, err := take(tx, userID, id, &stored, func() string { return stored.UserID })
	if err != nil {
		return false, err
	}
	now := s.now().UnixMilli()
	if !found {
		next.CreatedAtMs, next.UpdatedAtMs = now, now
		return true, tx.Create(&next).Error
	}
	next.CreatedAtMs, next.UpdatedAtMs = stored.CreatedAtMs, stored.UpdatedAtMs
	if reflect.DeepEqual(next, stored) {
		return false, nil
	}
	next.UpdatedAtMs = now
	return false, tx.Select("*").Updates(&next).Error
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

// DeleteWorkout removes a workout of the user with its exercises and sets; another user's is not found (I-01).
func (s *Service) DeleteWorkout(ctx context.Context, userID, id string) error {
	return deleteOwned(s.db.WithContext(ctx), &model.Workout{}, userID, id)
}

// DeleteExercise removes a workout exercise of the user with its sets; another user's is not found (I-01).
func (s *Service) DeleteExercise(ctx context.Context, userID, id string) error {
	return deleteOwned(s.db.WithContext(ctx), &model.WorkoutExercise{}, userID, id)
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

// entries are the workout exercises matching where, by position then id (01-domain-model.md), each with
// its sets by position then id.
func (s *Service) entries(db *gorm.DB, where string, args ...any) ([]Entry, error) {
	entries := []Entry{}
	err := db.Model(&model.WorkoutExercise{}).
		Select("workout_exercise.*, exercise.name AS exercise_name, exercise.laterality, exercise.measure").
		Joins("JOIN exercise ON exercise.id = workout_exercise.exercise_id").
		Where(where, args...).Order("workout_exercise.position, workout_exercise.id").Scan(&entries).Error
	if err != nil {
		return nil, fmt.Errorf("list workout exercises: %w", err)
	}
	ids := make([]string, len(entries))
	for i, e := range entries {
		ids[i] = e.ID
	}
	var sets []model.SetEntry
	if err := db.Where("workout_exercise_id IN ?", ids).Order("position, id").Find(&sets).Error; err != nil {
		return nil, fmt.Errorf("list sets: %w", err)
	}
	bySet := map[string][]model.SetEntry{}
	for _, set := range sets {
		bySet[set.WorkoutExerciseID] = append(bySet[set.WorkoutExerciseID], set)
	}
	for i := range entries {
		e := &entries[i]
		e.Sets = append([]model.SetEntry{}, bySet[e.ID]...)
		if v, ok := sessionValue(*e); ok {
			e.SessionValue = &v
		}
	}
	return entries, nil
}

// sessionValue is M-01 of the entry's sets (03-analytics.md).
func sessionValue(e Entry) (int64, bool) {
	return analytics.SessionValue(analytics.Exercise{Laterality: analytics.Laterality(e.Laterality), Measure: analytics.Measure(e.Measure)}, analyticsSets(e.Sets))
}

func analyticsSets(stored []Set) []analytics.Set {
	sets := make([]analytics.Set, len(stored))
	for i, s := range stored {
		sets[i] = analytics.Set{Kind: analytics.SetKind(s.Kind), Side: analytics.Side(s.Side), DurationMS: s.DurationMs, LoadG: s.LoadG}
		if s.Reps != nil {
			sets[i].Reps = new(int64(*s.Reps))
		}
	}
	return sets
}

// PutSet creates the set or replaces its writable fields (I-11). Its workout exercise must be the
// user's (I-02), and its values must fit how that exercise is done (I-05 to I-08).
func (s *Service) PutSet(ctx context.Context, userID, id string, p SetPut) (row model.SetEntry, created bool, err error) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ex model.Exercise
		err := tx.Model(&model.Exercise{}).Select("exercise.*").
			Joins("JOIN workout_exercise ON workout_exercise.exercise_id = exercise.id").
			Where("workout_exercise.user_id = ? AND workout_exercise.id = ?", userID, p.WorkoutExerciseID).Take(&ex).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apierr.NotFound
		}
		if err != nil {
			return err
		}
		if fields := fitsExercise(ex, p); len(fields) > 0 {
			return apierr.Validation(fields...)
		}
		row = model.SetEntry{
			ID: id, UserID: userID, WorkoutExerciseID: p.WorkoutExerciseID, Position: p.Position, Kind: p.Kind,
			Reps: p.Reps, DurationMs: p.DurationMs, LoadG: p.LoadG, Side: p.Side, Rir: p.Rir, CompletedAtMs: p.CompletedAtMs,
		}
		var stored model.SetEntry
		found, err := take(tx, userID, id, &stored, func() string { return stored.UserID })
		if err != nil {
			return err
		}
		now := s.now().UnixMilli()
		if !found {
			created, row.CreatedAtMs, row.UpdatedAtMs = true, now, now
			return tx.Create(&row).Error
		}
		row.CreatedAtMs, row.UpdatedAtMs = stored.CreatedAtMs, stored.UpdatedAtMs
		if reflect.DeepEqual(row, stored) {
			return nil
		}
		row.UpdatedAtMs = now
		return tx.Select("*").Updates(&row).Error
	})
	if err != nil {
		return model.SetEntry{}, false, err
	}
	return row, created, nil
}

// fitsExercise gives the field errors of I-05 to I-08 in field name order (04-api.md, "Error envelope").
func fitsExercise(ex model.Exercise, p SetPut) []apitypes.FieldError {
	var fields []apitypes.FieldError
	add := func(field, code string, params map[string]string) {
		fields = append(fields, apitypes.FieldError{Field: field, Code: code, Params: params})
	}
	timed := ex.Measure == string(analytics.MeasureTime)
	switch {
	case timed && p.DurationMs == nil:
		add("duration_ms", "required", map[string]string{})
	case !timed && p.DurationMs != nil:
		add("duration_ms", "must_be_null", map[string]string{})
	}
	if ex.LoadMode == "external" && p.LoadG == nil {
		add("load_g", "required", map[string]string{})
	}
	switch {
	case !timed && p.Reps == nil:
		add("reps", "required", map[string]string{})
	case timed && p.Reps != nil:
		add("reps", "must_be_null", map[string]string{})
	}
	if (p.Side == string(analytics.SideNone)) != (ex.Laterality == string(analytics.Bilateral)) {
		add("side", "side_mismatch", map[string]string{"laterality": ex.Laterality})
	}
	return fields
}

// DeleteSet removes a set of the user; another user's is not found (I-01).
func (s *Service) DeleteSet(ctx context.Context, userID, id string) error {
	return deleteOwned(s.db.WithContext(ctx), &model.SetEntry{}, userID, id)
}

func deleteOwned(db *gorm.DB, table any, userID, id string) error {
	res := db.Where("user_id = ? AND id = ?", userID, id).Delete(table)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apierr.NotFound
	}
	return nil
}
